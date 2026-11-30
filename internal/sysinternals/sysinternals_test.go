package sysinternals

import (
	"archive/zip"
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const autorunsCSV = "Sysinternals Autoruns v14.11\r\n\r\n" +
	`"Time","Entry Location","Entry","Enabled","Category","Profile","Description","Signer","Company","Image Path","Version","Launch String"` + "\r\n" +
	`"20240101-101010","HKCU\SOFTWARE\Microsoft\Windows\CurrentVersion\Run","OneDrive","enabled","Logon","PC\ando","Microsoft OneDrive","(Verified) Microsoft Corporation","Microsoft Corporation","c:\users\ando\appdata\local\microsoft\onedrive\onedrive.exe","24.1","""C:\Users\ando\AppData\Local\Microsoft\OneDrive\OneDrive.exe"" /background"` + "\r\n" +
	`"20240505-090000","HKCU\SOFTWARE\Microsoft\Windows\CurrentVersion\Run","Updater","enabled","Logon","PC\ando","","(Not verified) ","","c:\users\ando\appdata\local\temp\upd.exe","","C:\Users\ando\AppData\Local\Temp\upd.exe -silent"` + "\r\n" +
	`"","HKLM\System\CurrentControlSet\Services","OldDrv","disabled","Drivers","System-wide","","","","File not found: C:\Windows\System32\drivers\olddrv.sys","",""` + "\r\n"

func TestParseAutoruns(t *testing.T) {
	l, err := ParseAutoruns(autorunsCSV)
	if err != nil {
		t.Fatal(err)
	}
	if len(l) != 3 || !l[0].Verified || l[0].Signer != "Microsoft Corporation" || len(l[0].Suspicious) != 0 {
		t.Fatalf("%+v", l[0])
	}
	if l[1].Verified || len(l[1].Suspicious) != 2 || !l[1].Enabled {
		t.Fatalf("%+v", l[1])
	}
	if l[2].Enabled || !strings.Contains(strings.Join(l[2].Suspicious, ","), "introuvable") {
		t.Fatalf("%+v", l[2])
	}
}

func TestParseSigcheck(t *testing.T) {
	out := "\r\nSigcheck v2.90\r\n" + `Path,Verified,Date,Publisher,Company,Description,Product,Product Version,File version,Machine Type` + "\r\n" +
		`c:\windows\system32\drivers\weird.sys,Unsigned,10:00 01/02/2023,n/a,,,,,1.0,64-bit` + "\r\n"
	l, err := ParseSigcheck(out)
	if err != nil || len(l) != 1 || l[0].Verified != "Unsigned" || l[0].Version != "1.0" {
		t.Fatalf("%v %+v", err, l)
	}
}

func TestParseHandle(t *testing.T) {
	out := "Nthandle v5.0\r\n\r\nWINWORD.EXE        pid: 7724   type: File          1A4: C:\\Users\\ando\\Documents\\rapport.docx\r\n" +
		"explorer.exe       pid: 4512   type: File           C38: C:\\Users\\ando\\Documents\r\n" +
		"No matching handles found.\r\n"
	l := ParseHandle(out)
	if len(l) != 2 || l[0].Process != "WINWORD.EXE" || l[0].PID != 7724 || l[0].Path != `C:\Users\ando\Documents\rapport.docx` {
		t.Fatalf("%+v", l)
	}
}

func TestInstall(t *testing.T) {
	// Faux site de téléchargement servant une archive minimale.
	dir := t.TempDir()
	zp := filepath.Join(dir, "suite.zip")
	f, _ := os.Create(zp)
	w := zip.NewWriter(f)
	for _, n := range []string{"autorunsc64.exe", "procexp64.exe", "Eula.txt"} {
		x, _ := w.Create(n)
		x.Write([]byte("MZ fake"))
	}
	x, _ := w.Create("../evil.exe") // doit être neutralisé
	x.Write([]byte("x"))
	w.Close()
	f.Close()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { http.ServeFile(w, r, zp) }))
	defer srv.Close()
	base := t.TempDir()
	st, err := Install(context.Background(), base, srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	if !st.Installed || st.Files != 4 || Exe(base, "procexp") == "" {
		t.Fatalf("%+v", st)
	}
	if _, err := os.Stat(filepath.Join(base, "tools", "evil.exe")); err == nil {
		t.Fatal("chemin hors dossier extrait")
	}
}
