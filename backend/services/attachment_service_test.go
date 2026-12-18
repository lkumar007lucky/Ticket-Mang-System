package services

import "testing"

func TestSanitizeFileName(t *testing.T) {
	cases := map[string]string{
		"report.pdf":          "report.pdf",
		"../../etc/passwd":    "passwd",
		`C:\Users\x\evil.txt`: "evil.txt",
		"na\x00me\n.png":      "name.png",
	}
	for in, want := range cases {
		if got := SanitizeFileName(in); got != want {
			t.Errorf("%q => %q, want %q", in, got, want)
		}
	}
}

func TestExtAllowed(t *testing.T) {
	for _, n := range []string{"a.PNG", "b.pdf", "c.docx", "d.txt"} {
		if !ExtAllowed(n) {
			t.Errorf("%s should be allowed", n)
		}
	}
	for _, n := range []string{"a.exe", "b.html", "c.js", "d", "e.php", "f.svg", "g.bat"} {
		if ExtAllowed(n) {
			t.Errorf("%s must be rejected", n)
		}
	}
}
