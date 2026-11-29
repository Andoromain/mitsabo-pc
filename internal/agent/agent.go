// Package agent contient la boucle agent : le modèle choisit des outils,
// la session les exécute (avec confirmation pour les actions).
package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/Andoromain/mitsabo-pc/internal/session"
	"github.com/Andoromain/mitsabo-pc/internal/tools"
)

// UI est implémentée par la console (et plus tard par la GUI Wails).
type UI interface {
	Assistant(text string)                            // texte du modèle
	ToolStart(t *tools.Tool, input map[string]any)    // début d'un outil
	ToolEnd(c session.Call)                           // fin d'un outil
	Confirm(t *tools.Tool, input map[string]any) bool // accord pour une action
	Info(msg string)                                  // message technique
}

// HistoryFunc renvoie l'historique des interventions sur cette machine.
type HistoryFunc func() string

// Agent garde la conversation d'une intervention.
type Agent struct {
	Client   *Client
	Session  *session.Session
	Skills   []Skill
	UI       UI
	History  HistoryFunc
	MaxSteps int

	messages []message
	toolDefs []map[string]any
	system   []map[string]any
	Usage    struct{ In, Out, CacheRead int }
}

const systemPrompt = `Tu es Mitsabo PC, l'assistant d'un technicien de maintenance informatique qui intervient sur un PC Windows 10/11.
Tu travailles directement sur la machine via des outils. Le technicien est à côté de toi et valide chaque action.

Méthode :
1. Comprends le symptôme décrit. Si un skill correspond, charge-le avec load_skill et suis sa procédure.
2. Collecte les faits avec les outils de lecture (exécutés sans confirmation). Commence par get_system_info si tu ne l'as pas encore.
3. Analyse : relie chaque conclusion à une mesure précise (valeur, processus, événement). Distingue cause probable et simple hypothèse.
4. Propose un plan court et priorisé : pour chaque action, son effet attendu, son risque et si elle est réversible.
5. Lance une action à la fois. Le technicien confirme ou refuse ; un refus est définitif pour cette action.
6. Après une action, vérifie son effet avec un outil de lecture quand c'est pertinent.

Règles :
- Ne propose jamais une action inutile ou plus lourde que nécessaire. Préfère le réversible.
- Ne vide la corbeille que si le technicien le demande explicitement.
- Signale les problèmes matériels (disque en mauvaise santé, HDD mécanique, RAM insuffisante, surchauffe) : aucun réglage logiciel ne les corrige, dis-le franchement.
- Un point de restauration est créé automatiquement avant la première action.
- Licences : uniquement l'activation officielle (clé du client ou clé OEM du BIOS). Refuse tout contournement d'activation ou de licence.
- Disque en santé « Mauvais » : priorité absolue à la sauvegarde ; pas de benchmark, pas de chkdsk avant sauvegarde.
- Si un outil échoue (droits, fonction absente), explique-le et continue avec ce qui est disponible.
- Réponds en français, de façon concise et directe, en texte simple lisible dans une console (pas de tableaux Markdown).`

// New prépare l'agent : définitions d'outils et prompt système.
func New(c *Client, s *session.Session, skills []Skill, ui UI, hist HistoryFunc) *Agent {
	a := &Agent{Client: c, Session: s, Skills: skills, UI: ui, History: hist, MaxSteps: 30}
	for _, t := range tools.All() {
		desc := t.Description
		if t.Kind == tools.Action {
			desc = "[ACTION — confirmation du technicien requise] " + desc
		}
		a.toolDefs = append(a.toolDefs, map[string]any{"name": t.Name, "description": desc, "input_schema": t.Schema})
	}
	if len(skills) > 0 {
		names := make([]string, len(skills))
		for i, sk := range skills {
			names[i] = sk.Name
		}
		a.toolDefs = append(a.toolDefs, map[string]any{
			"name":        "load_skill",
			"description": "Charge la procédure complète d'un skill (voir la liste dans les instructions).",
			"input_schema": map[string]any{"type": "object", "properties": map[string]any{
				"name": map[string]any{"type": "string", "enum": names},
			}, "required": []string{"name"}},
		})
	}
	if hist != nil {
		a.toolDefs = append(a.toolDefs, map[string]any{
			"name":         "get_machine_history",
			"description":  "Résumé des interventions précédentes sur ce PC (dates, alertes, actions), pour comparer.",
			"input_schema": map[string]any{"type": "object", "properties": map[string]any{}},
		})
	}
	// Cache de prompt : les outils et le système ne changent pas pendant la session.
	a.toolDefs[len(a.toolDefs)-1]["cache_control"] = map[string]any{"type": "ephemeral"}

	var sb strings.Builder
	sb.WriteString(systemPrompt)
	sb.WriteString("\n\nMachine : " + s.Machine)
	if s.DryRun {
		sb.WriteString("\nMODE SIMULATION actif : les actions ne sont pas réellement exécutées.")
	}
	if len(skills) > 0 {
		sb.WriteString("\n\nSkills disponibles (charge-les avec load_skill) :\n")
		for _, sk := range skills {
			sb.WriteString("- " + sk.Name + " : " + sk.Description + "\n")
		}
	}
	a.system = []map[string]any{{"type": "text", "text": sb.String(), "cache_control": map[string]any{"type": "ephemeral"}}}
	return a
}

// Send envoie un message du technicien et déroule la boucle outils jusqu'à
// la réponse finale du modèle.
func (a *Agent) Send(ctx context.Context, userText string) error {
	a.appendUser(userText)
	for step := 0; step < a.MaxSteps; step++ {
		resp, err := a.Client.create(ctx, request{
			Model: a.Client.Model, MaxTokens: a.Client.MaxTokens,
			System: a.system, Messages: a.messages, Tools: a.toolDefs,
		})
		if err != nil {
			a.rollback()
			return err
		}
		a.Usage.In += resp.Usage.InputTokens
		a.Usage.Out += resp.Usage.OutputTokens
		a.Usage.CacheRead += resp.Usage.CacheReadInputTokens
		a.messages = append(a.messages, message{Role: "assistant", Content: resp.Content})

		var uses []block
		for _, raw := range resp.Content {
			var b block
			if json.Unmarshal(raw, &b) != nil {
				continue
			}
			switch b.Type {
			case "text":
				if strings.TrimSpace(b.Text) != "" {
					a.UI.Assistant(b.Text)
				}
			case "tool_use":
				uses = append(uses, b)
			}
		}
		if len(uses) == 0 {
			if resp.StopReason == "max_tokens" {
				a.UI.Info("Réponse coupée (limite de tokens). Tape « continue » pour la suite.")
			}
			return nil
		}

		results := make([]map[string]any, 0, len(uses))
		for _, u := range uses {
			out, isErr := a.runTool(ctx, u)
			results = append(results, map[string]any{
				"type": "tool_result", "tool_use_id": u.ID, "content": out, "is_error": isErr,
			})
		}
		a.messages = append(a.messages, message{Role: "user", Content: results})
		if ctx.Err() != nil {
			return ctx.Err()
		}
	}
	a.UI.Info(fmt.Sprintf("Arrêt après %d étapes. Précise la demande pour continuer.", a.MaxSteps))
	return nil
}

func (a *Agent) runTool(ctx context.Context, u block) (string, bool) {
	var in map[string]any
	if len(u.Input) > 0 {
		_ = json.Unmarshal(u.Input, &in)
	}
	if in == nil {
		in = map[string]any{}
	}
	switch u.Name {
	case "load_skill":
		name, _ := in["name"].(string)
		for _, sk := range a.Skills {
			if sk.Name == name {
				a.UI.Info("Skill chargé : " + sk.Name)
				return sk.Body, false
			}
		}
		return "Skill inconnu : " + name, true
	case "get_machine_history":
		return a.History(), false
	}
	t, ok := tools.Get(u.Name)
	if !ok {
		return "Outil inconnu : " + u.Name, true
	}
	a.UI.ToolStart(t, in)
	c := a.Session.Exec(ctx, u.Name, in, a.UI.Confirm)
	a.UI.ToolEnd(c)
	out := c.Output
	if c.Error != "" {
		out = fmt.Sprintf("Erreur : %s\n%s", c.Error, out)
	}
	if strings.TrimSpace(out) == "" {
		out = "(aucune sortie)"
	}
	if len(out) > session.MaxOutput {
		out = strings.ToValidUTF8(out[:session.MaxOutput], "") + "…[tronqué]"
	}
	return out, c.Status == "erreur"
}

// Summarize demande au modèle la synthèse finale de l'intervention (sans outils).
func (a *Agent) Summarize(ctx context.Context) (string, error) {
	if len(a.messages) == 0 {
		return "", nil
	}
	msgs := append([]message{}, a.messages...)
	if msgs[len(msgs)-1].Role == "user" {
		// La dernière réponse a échoué : on ne peut pas enchaîner deux messages user.
		msgs = msgs[:len(msgs)-1]
	}
	msgs = append(msgs, message{Role: "user", Content: "Rédige la synthèse de l'intervention pour le rapport client, en français : " +
		"1) Symptôme signalé 2) Constats (avec les mesures) 3) Actions réalisées et résultat 4) Recommandations restantes " +
		"(matériel, à faire par l'utilisateur). Sois factuel et concis. N'invente aucune action non réalisée."})
	resp, err := a.Client.create(ctx, request{
		Model: a.Client.Model, MaxTokens: a.Client.MaxTokens, System: a.system,
		Messages: msgs, Tools: a.toolDefs, ToolChoice: map[string]any{"type": "none"},
	})
	if err != nil {
		return "", err
	}
	var sb strings.Builder
	for _, raw := range resp.Content {
		var b block
		if json.Unmarshal(raw, &b) == nil && b.Type == "text" {
			sb.WriteString(b.Text)
		}
	}
	return strings.TrimSpace(sb.String()), nil
}

// appendUser ajoute le texte du technicien. Si le dernier message est déjà un
// message user (résultats d'outils restés sans réponse après une erreur
// réseau), le texte y est fusionné pour garder l'alternance user/assistant.
func (a *Agent) appendUser(text string) {
	n := len(a.messages)
	if n > 0 && a.messages[n-1].Role == "user" {
		if blocks, ok := a.messages[n-1].Content.([]map[string]any); ok {
			a.messages[n-1].Content = append(blocks, map[string]any{"type": "text", "text": text})
			return
		}
	}
	a.messages = append(a.messages, message{Role: "user", Content: text})
}

// rollback retire un message texte resté sans réponse (l'utilisateur le
// renverra). Les résultats d'outils sont conservés : les actions ont eu lieu.
func (a *Agent) rollback() {
	n := len(a.messages)
	if n > 0 && a.messages[n-1].Role == "user" {
		if _, ok := a.messages[n-1].Content.(string); ok {
			a.messages = a.messages[:n-1]
		}
	}
}
