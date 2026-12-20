package main

import (
	"net/http/httptest"
	"strings"
	"testing"

	"vyshmarket/internal/market"
)

func TestBadTopUp(t *testing.T) {
	s := payments{}
	for _, body := range []string{
		`{}`,
		`{"amount":0}`,
		`{"amount":-5}`,
		`{"amount":0.5}`,
		`{"amount":9223372036854775808}`,
	} {
		r := httptest.NewRequest("POST", "/accounts/top-up?user_id=1", strings.NewReader(body))
		w := httptest.NewRecorder()
		s.topUp(w, r)
		if w.Code != 400 {
			t.Errorf("%s: got %d", body, w.Code)
		}
	}
}

func TestBadPaymentRequest(t *testing.T) {
	s := payments{}
	for _, body := range []string{
		`{"order_id":1, "amount":20}`,
		`{"order_id":1, "user_id":" 1", "amount":20}`,
		`{"order_id":0, "user_id":"1", "amount":20}`,
		`{"order_id":1, "user_id":"1", "amount":-20}`,
		`{"order_id":1, "user_id":"1", "amount":0}`,
	} {
		if err := s.pay([]byte(body)); err != market.ErrBadEvent {
			t.Errorf("%s: got %v", body, err)
		}
	}
}
