package config

import "testing"

func TestKeyRoundTrip(t *testing.T) {
	dir := t.TempDir()
	c, _ := Load(dir)
	if err := c.SetKey("sk-ant-secret", "motdepasse"); err != nil {
		t.Fatal(err)
	}
	c2, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if k, err := c2.Key("motdepasse"); err != nil || k != "sk-ant-secret" {
		t.Fatalf("%q %v", k, err)
	}
	if _, err := c2.Key("mauvais"); err != ErrBadPassword {
		t.Fatalf("attendu ErrBadPassword, %v", err)
	}
	if c2.Model == "" || c2.MaxTokens != 4096 {
		t.Fatal("valeurs par défaut perdues")
	}
}
