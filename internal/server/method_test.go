package server

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestOnlyMethod(t *testing.T) {
	ok := func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusNoContent) }

	tests := []struct {
		name      string
		allowed   string
		method    string
		wantCode  int
		wantAllow string
	}{
		{"post accepted", http.MethodPost, http.MethodPost, http.StatusNoContent, ""},
		{"get rejected on a post route", http.MethodPost, http.MethodGet, http.StatusMethodNotAllowed, "POST"},
		{"get accepted", http.MethodGet, http.MethodGet, http.StatusNoContent, ""},
		{"head accepted on a get route", http.MethodGet, http.MethodHead, http.StatusNoContent, ""},
		{"post rejected on a get route", http.MethodGet, http.MethodPost, http.StatusMethodNotAllowed, "GET, HEAD"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			onlyMethod(test.allowed, ok)(rec, httptest.NewRequest(test.method, "/x", nil))

			if rec.Code != test.wantCode {
				t.Errorf("status = %d, want %d", rec.Code, test.wantCode)
			}
			if got := rec.Header().Get("Allow"); got != test.wantAllow {
				t.Errorf("Allow = %q, want %q", got, test.wantAllow)
			}
		})
	}
}
