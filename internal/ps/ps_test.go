package ps

import (
	"testing"
	"unicode/utf16"
)

func TestDecodeUTF16(t *testing.T) {
	u := utf16.Encode([]rune("Vérification 100 % terminée.\r\n"))
	b := make([]byte, 0, len(u)*2)
	for _, x := range u {
		b = append(b, byte(x), byte(x>>8))
	}
	if got := decode(b); got != "Vérification 100 % terminée.\r\n" {
		t.Fatalf("%q", got)
	}
}

func TestTail(t *testing.T) {
	got := Tail("a\r\n\r[==  10%]\r[== 100%]\nfin\n\n", 2)
	if got != "[== 100%]\nfin" {
		t.Fatalf("%q", got)
	}
}
