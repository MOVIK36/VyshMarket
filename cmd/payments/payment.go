package main

import (
	"encoding/json"

	"vyshmarket/internal/market"
)

func (s payments) pay(body []byte) error {
	var request market.PaymentRequest
	if err := json.Unmarshal(body, &request); err != nil {
		return market.ErrBadEvent
	}
	if request.OrderID <= 0 || request.Amount <= 0 || !market.ValidUserID(request.UserID) {
		return market.ErrBadEvent
	}

	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	insert, err := tx.Exec(`
		INSERT INTO inbox(order_id, user_id, amount) VALUES ($1, $2, $3)
		ON CONFLICT (order_id) DO NOTHING`, request.OrderID, request.UserID, request.Amount)
	if err != nil {
		return err
	}
	added, err := insert.RowsAffected()
	if err != nil {
		return err
	}
	if added == 0 {
		// Заказ уже обработан, в том числе при отказе в оплате
		return nil
	}

	update, err := tx.Exec(`
		UPDATE accounts SET balance = balance - $1
		WHERE user_id = $2 AND balance >= $1`, request.Amount, request.UserID)
	if err != nil {
		return err
	}
	charged, err := update.RowsAffected()
	if err != nil {
		return err
	}
	result := market.PaymentResult{OrderID: request.OrderID, Status: market.Cancelled}
	if charged == 1 {
		result.Status = market.Finished
	}
	if err := market.SaveEvent(tx, request.OrderID, result); err != nil {
		return err
	}
	return tx.Commit()
}
