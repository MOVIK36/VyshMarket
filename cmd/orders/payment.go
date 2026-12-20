package main

import (
	"encoding/json"

	"vyshmarket/internal/market"
)

func (s orders) save(o *order) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	err = tx.QueryRow(`
		INSERT INTO orders(user_id, amount, description)
		VALUES ($1, $2, $3) RETURNING id, status`,
		o.UserID, o.Amount, o.Description).Scan(&o.ID, &o.Status)
	if err != nil {
		return err
	}
	request := market.PaymentRequest{OrderID: o.ID, UserID: o.UserID, Amount: o.Amount}
	if err := market.SaveEvent(tx, o.ID, request); err != nil {
		return err
	}
	return tx.Commit()
}

func (s orders) finish(body []byte) error {
	var result market.PaymentResult
	if json.Unmarshal(body, &result) != nil || result.OrderID <= 0 {
		return market.ErrBadEvent
	}
	if result.Status != market.Finished && result.Status != market.Cancelled {
		return market.ErrBadEvent
	}

	// Повторное сообщение уже не изменит итоговый статус
	_, err := s.db.Exec("UPDATE orders SET status = $1 WHERE id = $2 AND status = 'NEW'",
		result.Status, result.OrderID)
	return err
}
