package auth

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var secret = []byte("0123456789abcdef0123456789abcdef")

func TestTokens(t *testing.T) {
	tk, err := NewTokens(secret, 15*time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	tk.now = func() time.Time { return now }

	s, exp, err := tk.Issue("user-1")
	if err != nil || !exp.Equal(now.Add(15*time.Minute)) {
		t.Fatal(err, exp)
	}
	if uid, err := tk.Parse(s); err != nil || uid != "user-1" {
		t.Fatalf("Parse = %q, %v", uid, err)
	}

	// scaduto
	tk.now = func() time.Time { return now.Add(16 * time.Minute) }
	if _, err := tk.Parse(s); err == nil {
		t.Fatal("token scaduto accettato")
	}
	tk.now = func() time.Time { return now }

	// firmato con un altro segreto
	other, _ := NewTokens([]byte("ffffffffffffffffffffffffffffffff"), time.Minute)
	s2, _, _ := other.Issue("user-1")
	if _, err := tk.Parse(s2); err == nil {
		t.Fatal("token con firma estranea accettato")
	}

	// algoritmo "none"
	none, _ := jwt.NewWithClaims(jwt.SigningMethodNone, jwt.RegisteredClaims{
		Issuer: issuer, Subject: "user-1", ExpiresAt: jwt.NewNumericDate(now.Add(time.Hour)),
	}).SignedString(jwt.UnsafeAllowNoneSignatureType)
	if _, err := tk.Parse(none); err == nil {
		t.Fatal("token senza firma accettato")
	}

	if _, err := NewTokens([]byte("corto"), time.Minute); err == nil {
		t.Fatal("segreto corto accettato")
	}
}

func TestMiddleware(t *testing.T) {
	tk, _ := NewTokens(secret, time.Minute)
	h := tk.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(UserID(r.Context())))
	}))
	s, _, _ := tk.Issue("user-7")
	for _, c := range []struct {
		header string
		status int
		body   string
	}{
		{"Bearer " + s, 200, "user-7"},
		{"", 401, ""},
		{"Bearer ", 401, ""},
		{"Basic " + s, 401, ""},
		{"Bearer x.y.z", 401, ""},
	} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		if c.header != "" {
			req.Header.Set("Authorization", c.header)
		}
		h.ServeHTTP(rec, req)
		if rec.Code != c.status || (c.body != "" && rec.Body.String() != c.body) {
			t.Errorf("%q: %d %q", c.header, rec.Code, rec.Body.String())
		}
	}
}
