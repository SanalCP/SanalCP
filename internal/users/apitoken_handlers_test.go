package users

import (
	"database/sql/driver"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"sanalcp/internal/auth"

	"github.com/DATA-DOG/go-sqlmock"
)

type tokenExpiry struct {
	min, max time.Time
}

func (e tokenExpiry) Match(value driver.Value) bool {
	raw, ok := value.(string)
	if !ok {
		return false
	}
	expiry, err := time.ParseInLocation("2006-01-02 15:04:05", raw, time.Local)
	return err == nil && expiry.After(e.min) && expiry.Before(e.max)
}

func TestAPITokenOlusturSureSozlesmesi(t *testing.T) {
	for _, tc := range []struct {
		name string
		body string
		days int
	}{
		{"varsayılan", `{"ad":"test"}`, 90},
		{"seçilen süre", `{"ad":"test","gun_sonra":30}`, 30},
		{"açıkça süresiz", `{"ad":"test","gun_sonra":0}`, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db, mock, err := sqlmock.New()
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			mock.ExpectQuery(`SELECT COUNT`).WithArgs(int64(7)).
				WillReturnRows(sqlmock.NewRows([]string{"n"}).AddRow(0))
			var expiry any
			if tc.days > 0 {
				expiry = tokenExpiry{min: time.Now().AddDate(0, 0, tc.days).Add(-time.Minute), max: time.Now().AddDate(0, 0, tc.days).Add(time.Minute)}
			}
			mock.ExpectExec(`INSERT INTO api_tokenlari`).
				WithArgs("test", sqlmock.AnyArg(), sqlmock.AnyArg(), int64(7), expiry).
				WillReturnResult(sqlmock.NewResult(13, 1))
			mock.ExpectExec(`INSERT INTO audit_log`).WillReturnResult(sqlmock.NewResult(1, 1))
			req := httptest.NewRequest(http.MethodPost, "/me/api-tokenlari", strings.NewReader(tc.body))
			req = req.WithContext(auth.ClaimsContext(req.Context(), &auth.Claims{UserID: 7, Role: "reseller"}))
			rec := httptest.NewRecorder()
			(&Handlers{DB: db}).APITokenOlustur(rec, req)
			if rec.Code != http.StatusCreated || rec.Header().Get("Cache-Control") != "no-store" {
				t.Fatalf("durum=%d, Cache-Control=%q", rec.Code, rec.Header().Get("Cache-Control"))
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Fatal(err)
			}
		})
	}
}
