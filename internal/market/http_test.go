package market

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestUserID(t *testing.T) {
	for _, tc := range []struct {
		query string
		want  string
		code  int
	}{
		{"?user_id=maxim", "maxim", 200},
		{"?user_id=42", "42", 200},
		{"?user_id=" + strings.Repeat("я", 100), strings.Repeat("я", 100), 200},
		{"?user_id=" + strings.Repeat("я", 101), "", 400},
		{"", "", 400},
		{"?user_id=++", "", 400},
		{"?user_id=42+", "", 400},
		{"?user_id=%00", "", 400},
		{"?user_id=1&user_id=2", "", 400},
	} {
		r := httptest.NewRequest("GET", "/orders"+tc.query, nil)
		w := httptest.NewRecorder()
		got := UserID(w, r)
		if got != tc.want || w.Code != tc.code {
			t.Errorf("%s: got %q, %d", tc.query, got, w.Code)
		}
	}
}

func TestReadJSON(t *testing.T) {
	var input struct {
		Amount int64 `json:"amount"`
	}
	r := httptest.NewRequest("POST", "/accounts/top-up", strings.NewReader(`{"amount":350}`))
	w := httptest.NewRecorder()
	if !ReadJSON(w, r, &input) || input.Amount != 350 {
		t.Errorf("got %d, amount %d", w.Code, input.Amount)
	}
}
