package auth

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestOturumJWTSozlesmesi(t *testing.T) {
	secret := []byte("yerel-test-anahtari")
	now := time.Now()
	for _, tc := range []struct {
		name   string
		method jwt.SigningMethod
		issuer string
		expiry *jwt.NumericDate
		valid  bool
	}{
		{"geçerli", jwt.SigningMethodHS256, "sanalcp", jwt.NewNumericDate(now.Add(time.Hour)), true},
		{"süresi dolmuş", jwt.SigningMethodHS256, "sanalcp", jwt.NewNumericDate(now.Add(-time.Hour)), false},
		{"süre eksik", jwt.SigningMethodHS256, "sanalcp", nil, false},
		{"farklı yayıncı", jwt.SigningMethodHS256, "test", jwt.NewNumericDate(now.Add(time.Hour)), false},
		{"farklı algoritma", jwt.SigningMethodHS384, "sanalcp", jwt.NewNumericDate(now.Add(time.Hour)), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			raw, err := jwt.NewWithClaims(tc.method, Claims{
				UserID: 7,
				Role:   "user",
				RegisteredClaims: jwt.RegisteredClaims{
					Issuer: tc.issuer, ExpiresAt: tc.expiry,
				},
			}).SignedString(secret)
			if err != nil {
				t.Fatal(err)
			}
			claims, err := Parse(secret, raw)
			if (err == nil) != tc.valid {
				t.Fatalf("geçerli=%v, hata=%v", tc.valid, err)
			}
			if tc.valid && claims.UserID != 7 {
				t.Fatalf("hesap kimliği = %d, beklenen 7", claims.UserID)
			}
		})
	}
}
