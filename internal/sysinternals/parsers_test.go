package sysinternals

import "testing"

func TestParseVT(t *testing.T) {
	if v := ParseVT("3|72", "https://vt/x"); v.Positives != 3 || v.Total != 72 {
		t.Fatalf("%+v", v)
	}
	if v := ParseVT("Unknown", ""); v.Positives != 0 || v.Status != "Unknown" {
		t.Fatalf("%+v", v)
	}
	if ParseVT("", "") != nil {
		t.Fatal("vide")
	}
}

func TestParseSigcheckVT(t *testing.T) {
	out := "Sigcheck v2.90\r\n" + `"Path","Verified","Date","Publisher","Company","Description","Product","Product Version","File version","Machine Type","VT detection","VT link"` + "\r\n" +
		`"c:\users\a\downloads\x.exe","Unsigned","10:00","n/a","","","","","1.0","64-bit","5|72","https://www.virustotal.com/x"` + "\r\n"
	l, err := ParseSigcheckVT(out)
	if err != nil || len(l) != 1 || l[0].VT == nil || l[0].VT.Positives != 5 {
		t.Fatalf("%v %+v", err, l)
	}
}

func TestParseTcpvcon(t *testing.T) {
	out := "TCPView v4.19\r\n\r\nTCP,svchost.exe,1048,LISTENING,0.0.0.0:135,0.0.0.0:0\r\nTCP,chrome.exe,4196,ESTABLISHED,192.168.1.10:51234,142.250.1.1:443\r\nUDP,svchost.exe,2000,,0.0.0.0:5353,*:*\r\n"
	l := ParseTcpvcon(out)
	if len(l) != 3 || l[1].Process != "chrome.exe" || l[1].Remote != "142.250.1.1:443" || l[1].PID != 4196 {
		t.Fatalf("%+v", l)
	}
}

func TestParseListDlls(t *testing.T) {
	out := "Listdlls v3.2\r\n------------------------------------------------------------------------------\r\nexplorer.exe pid: 4512\r\nCommand line: C:\\Windows\\Explorer.EXE\r\n\r\nBase                Size      Path\r\n0x00000000a1b20000  0x9000    C:\\Users\\a\\AppData\\Roaming\\x\\hook.dll\r\n"
	l := ParseListDlls(out)
	if len(l) != 1 || l[0].PID != 4512 || l[0].Path != `C:\Users\a\AppData\Roaming\x\hook.dll` {
		t.Fatalf("%+v", l)
	}
}

func TestParseCoreinfo(t *testing.T) {
	out := "Coreinfo v3.6 - Dump information on system CPU and memory topology\r\nSysinternals - www.sysinternals.com\r\n\r\nIntel(R) Core(TM) i5-8250U CPU @ 1.60GHz\r\nIntel64 Family 6 Model 142\r\nHYPERVISOR\t-\tHypervisor is present\r\nVMX\t*\tSupports Intel hardware-assisted virtualization\r\nEPT\t*\tSupports Intel extended page tables (SLAT)\r\n"
	cpu, f := ParseCoreinfo(out)
	if cpu == "" || len(f) != 3 || f[0].Present || !f[1].Present || f[1].Name != "VMX" {
		t.Fatalf("%q %+v", cpu, f)
	}
}

func TestParseStreams(t *testing.T) {
	out := "streams v1.60\r\n\r\nC:\\Users\\a\\Downloads\\setup.exe:\r\n         :Zone.Identifier:$DATA\t26\r\nC:\\Users\\a\\doc.txt:\r\n   :cache:$DATA\t512\r\n"
	l := ParseStreams(out)
	if len(l) != 2 || l[0].Stream != "Zone.Identifier" || l[1].Size != 512 || l[0].File != `C:\Users\a\Downloads\setup.exe` {
		t.Fatalf("%+v", l)
	}
}

func TestParsePendMoves(t *testing.T) {
	out := "PendMove v1.4\r\n\r\nSource: C:\\Windows\\Temp\\a.tmp\r\nTarget: DELETE\r\n\r\nSource: C:\\x\\new.dll\r\nTarget: C:\\Windows\\System32\\x.dll\r\n\r\nTime of last update to pending moves key: 30/11/2026 10:00\r\n"
	l := ParsePendMoves(out)
	if len(l) != 2 || l[0].Target != "DELETE" || l[1].Target != `C:\Windows\System32\x.dll` {
		t.Fatalf("%+v", l)
	}
}

func TestParsePsping(t *testing.T) {
	out := "TCP connect statistics for 1.1.1.1:443:\r\n  Sent = 10, Received = 9, Lost = 1 (10% loss),\r\n  Minimum = 1.23ms, Maximum = 4,56ms, Average = 2.34ms\r\n"
	s, ok := ParsePsping(out)
	if !ok || s.Received != 9 || s.LossPct != 10 || s.MaxMs != 4.56 || s.AvgMs != 2.34 {
		t.Fatalf("%+v", s)
	}
}
