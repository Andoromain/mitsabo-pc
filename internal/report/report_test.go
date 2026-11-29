package report

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Andoromain/mitsabo-pc/internal/session"
)

var fake = map[string]string{
	"get_system_info":      `{"computer":"PC-TEST","os":"Microsoft Windows 11 Pro","build":"22631","manufacturer":"HP","model":"ProBook","cpu":"Intel i5","ram_total_gb":3.8,"ram_used_pct":91,"uptime_hours":400,"is_admin":true,"gpu":["Intel UHD"]}`,
	"get_disk_info":        `{"volumes":[{"drive":"C:","free_gb":8.2,"free_pct":3,"size_gb":237}],"physical":[{"name":"ST1000","media":"HDD","health":"Warning","read_errors":12}],"smart_predict":[{"instance":"x","predict_failure":false}]}`,
	"get_startup_items":    `{"items":[{"name":"Spotify","command":"x","location":"HKU","user":"a","enabled":true}],"enabled_count":14,"logon_tasks":[]}`,
	"get_event_errors":     `{"total_errors":120,"top":[],"critical_30d":{"bsod_bugcheck_1001":2,"unexpected_shutdown_kernel_power_41":4,"disk_bad_block_7":1,"ntfs_corruption_55":0}}`,
	"get_updates_security": `{"reboot_pending":true,"days_since_update":60,"defender":{"realtime_protection":true},"antivirus_products":["Windows Defender","Avast","McAfee"]}`,
	"get_top_processes":    `{"by_cpu":[{"name":"chrome#2","pid":12,"cpu_pct":63.5,"ram_mb":800}],"by_ram":[],"by_io":[]}`,
	"get_power_plan":       `{"active":[{"guid":"a1841308-3541-4fab-bc81-f71556f20b4a","name":"Économie d'énergie"}],"laptop":false}`,
	"get_cleanup_estimate": `{"user_temp_mb":1500,"windows_temp_mb":300,"wu_cache_mb":900}`,
	"get_boot_performance": `{"recent_boots":[{"boot_time_s":134.2}],"slow_boot_causes":[]}`,
}

func TestAnalyze(t *testing.T) {
	alerts, met := Analyze(fake)
	text := ""
	for _, a := range alerts {
		text += a.Level.String() + ":" + a.Text + "\n"
	}
	for _, want := range []string{"RAM utilisée à 91", "3.8 Go", "jours", "C: : 8.2 Go", "HDD", "Santé du disque", "14 programmes",
		"2 écran", "4 arrêts", "erreurs disque", "redémarrage est en attente", "60 jours", "Avast, McAfee", "chrome#2", "Économie", "134 s", "2.6 Go"} {
		if !strings.Contains(text, want) {
			t.Errorf("alerte manquante %q dans :\n%s", want, text)
		}
	}
	if alerts[0].Level != Crit {
		t.Error("les critiques doivent être en premier")
	}
	if met.SysFreeGB == nil || *met.SysFreeGB != 8.2 || *met.BootTimeS != 134.2 {
		t.Errorf("métriques : %+v", met)
	}
}

func TestSaveAndHistory(t *testing.T) {
	dir := t.TempDir()
	old := &session.Session{Machine: "PC-TEST", Start: time.Now().Add(-48 * time.Hour), BaseDir: dir,
		Latest: map[string]string{"get_disk_info": `{"volumes":[{"drive":"C:","free_gb":20,"free_pct":9}]}`}}
	if _, err := Save(old, "Diagnostic rapide"); err != nil {
		t.Fatal(err)
	}
	s := session.New(dir, true)
	s.Machine = "PC-TEST"
	s.Latest = fake
	s.Summary = "## Constats\n- **Disque** presque plein\n• HDD lent\n1) Remplacer le disque"
	p, err := Save(s, "Intervention avec agent IA")
	if err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(p)
	h := string(b)
	for _, want := range []string{"Rapport de maintenance — PC-TEST", "<li><b>Disque</b> presque plein</li>", "<li>HDD lent</li>", "Comparaison avec",
		"Espace libre C: (Go)", "RAM utilisée %", "Programmes au démarrage", "<th>Nom</th>", "Spotify", "MODE SIMULATION"} {
		if !strings.Contains(h, want) {
			t.Errorf("HTML : %q manquant", want)
		}
	}
	files, _ := filepath.Glob(filepath.Join(dir, "rapports", "PC-TEST", "*.json"))
	if len(files) != 2 {
		t.Fatalf("2 snapshots attendus, %d", len(files))
	}
	ht := HistoryText(dir, "PC-TEST")
	if !strings.Contains(ht, "Diagnostic rapide") || !strings.Contains(ht, "system_free_gb") {
		t.Fatalf("historique : %s", ht)
	}
	os.WriteFile("/tmp/mitsabo_rapport_test.html", b, 0o644)
}

func TestRenderJSONOrderAndEscape(t *testing.T) {
	h := string(RenderJSON(`{"z":1,"a":"<script>","list":[{"b":1,"a":2},{"a":3,"c":true}]}`))
	if strings.Index(h, "z") > strings.Index(h, ">a<") {
		t.Error("ordre des clés non conservé")
	}
	if strings.Contains(h, "<script>") {
		t.Error("HTML non échappé")
	}
	if !strings.Contains(h, "<td>oui</td>") {
		t.Error("booléen non traduit")
	}
}

func TestAnalyzeExtra(t *testing.T) {
	latest := map[string]string{
		"get_smart_details":  `{"disks":[{"model":"WDC WD10","health":"Prudence","reasons":["8 secteurs réalloués"]},{"model":"Samsung 980","health":"Bon","life_remaining_pct":12}]}`,
		"get_license_status": `{"windows_activated":false,"windows":{"status":"Notification (non activé)"},"oem_key_in_bios":true}`,
		"get_drivers":        `{"problem_devices":[{"name":"Contrôleur audio"}]}`,
		"get_bsod_analysis":  `{"crashes_90d":4,"by_code":[{"code":"0x0000001a","name":"MEMORY_MANAGEMENT (RAM ?)","count":4}]}`,
		"get_battery":        `{"present":true,"health_pct":52}`,
		"get_security_audit": `{"suspicious_tasks":[{"name":"x"}],"hosts_entries":["1.2.3.4 site"]}`,
		"get_memory_info":    `{"memory_test_results":[{"errors":true}]}`,
	}
	alerts, _ := Analyze(latest)
	text := ""
	for _, a := range alerts {
		text += a.Text + "\n"
	}
	for _, w := range []string{"8 secteurs réalloués", "12 % de vie", "pas activé (Notification", "Contrôleur audio", "MEMORY_MANAGEMENT", "52 %", "tâche(s) planifiée(s)", "hosts", "test mémoire"} {
		if !strings.Contains(text, w) {
			t.Errorf("manque %q :\n%s", w, text)
		}
	}
}

func TestAnalyzeCrashDumps(t *testing.T) {
	alerts, _ := Analyze(map[string]string{"get_crash_dumps_quick": `{"count":3,"top_culprits":{"ntoskrnl.exe":1,"rtwlane.sys":2}}`})
	if len(alerts) != 1 || !strings.Contains(alerts[0].Text, "rtwlane.sys (2") {
		t.Fatalf("%+v", alerts)
	}
}
