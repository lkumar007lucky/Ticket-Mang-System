package utils

import (
	"testing"
	"time"
)

func TestPasswordPolicy(t *testing.T) {
	bad := []string{"", "short1A", "alllowercase1", "ALLUPPERCASE1", "NoDigitsHere"}
	for _, p := range bad {
		if PasswordProblem(p) == "" {
			t.Errorf("%q should be rejected", p)
		}
	}
	for _, p := range []string{"Good@1234", "abcDEF12"} {
		if m := PasswordProblem(p); m != "" {
			t.Errorf("%q rejected: %s", p, m)
		}
	}
}

func TestPasswordHashing(t *testing.T) {
	h, err := HashPassword("Secret@123")
	if err != nil || h == "Secret@123" {
		t.Fatal("hash failed")
	}
	if !CheckPassword(h, "Secret@123") || CheckPassword(h, "secret@123") {
		t.Error("check mismatch")
	}
}

func TestJWT(t *testing.T) {
	secret := "0123456789abcdef0123456789abcdef"
	tok, _, err := SignToken(secret, 42, "ADMIN", time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	c, err := ParseToken(secret, tok)
	if err != nil || c.UserID != 42 || c.Role != "ADMIN" {
		t.Fatalf("claims=%+v err=%v", c, err)
	}
	if _, err := ParseToken("another-secret-another-secret-123456", tok); err == nil {
		t.Error("wrong secret must fail")
	}
	expired, _, _ := SignToken(secret, 1, "EMPLOYEE", -time.Minute)
	if _, err := ParseToken(secret, expired); err == nil {
		t.Error("expired token must fail")
	}
	if _, err := ParseToken(secret, tok+"x"); err == nil {
		t.Error("tampered token must fail")
	}
	if _, err := ParseToken(secret, "garbage"); err == nil {
		t.Error("garbage must fail")
	}
}

func TestMeta(t *testing.T) {
	m := NewMeta(2, 20, 41)
	if m.TotalPages != 3 || m.Page != 2 {
		t.Errorf("%+v", m)
	}
	if NewMeta(1, 20, 0).TotalPages != 0 {
		t.Error("zero total => zero pages")
	}
}

func TestParsePaging(t *testing.T) {
	cases := []struct {
		p, l   string
		wp, wl int
	}{
		{"", "", 1, 20}, {"0", "-5", 1, 20}, {"3", "50", 3, 50}, {"x", "1000", 1, 100},
	}
	for _, c := range cases {
		p, l := ParsePaging(c.p, c.l)
		if p != c.wp || l != c.wl {
			t.Errorf("%v => %d,%d", c, p, l)
		}
	}
}
