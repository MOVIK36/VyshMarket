package main

import (
	"net/http/httptest"
	"strings"
	"testing"

	"vyshmarket/internal/market"
)

func TestBadOrder(t *testing.T) {
	s := orders{}
	for _, body := range []string{
		`{"amount":0, "description":"Ручка"}`,
		`{"amount":-1, "description":"Ручка"}`,
		`{"amount":2.5, "description":"Ручка"}`,
		`{"amount":100, "description":"  "}`,
		`{"amount":100}`,
		`{"amount":100, "description":"Ручка", "status":"FINISHED"}`,
		`{"amount":100, "description":"Ручка"} {}`,
	} {
		r := httptest.NewRequest("POST", "/orders?user_id=1", strings.NewReader(body))
		w := httptest.NewRecorder()
		s.create(w, r)
		if w.Code != 400 {
			t.Errorf("%s: got %d", body, w.Code)
		}
	}
}

func TestBadPaymentResult(t *testing.T) {
	s := orders{}
	for _, body := range []string{
		`{"order_id":1, "status":"NEW"}`,
		`{"order_id":1, "status":"OK"}`,
		`{"status":"FINISHED"}`,
	} {
		if err := s.finish([]byte(body)); err != market.ErrBadEvent {
			t.Errorf("%s: got %v", body, err)
		}
	}
}
