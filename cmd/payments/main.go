package main

import (
	"database/sql"
	"log"
	"net/http"

	"github.com/lib/pq"

	"vyshmarket/internal/market"
)

const schema = `
	CREATE TABLE IF NOT EXISTS accounts (
		user_id TEXT PRIMARY KEY,
		balance BIGINT NOT NULL DEFAULT 0 CHECK (balance >= 0)
	);
	CREATE TABLE IF NOT EXISTS inbox (
		order_id BIGINT PRIMARY KEY,
		user_id TEXT NOT NULL,
		amount BIGINT NOT NULL CHECK (amount > 0)
	);
`

type payments struct {
	db *sql.DB
}

type account struct {
	UserID  string `json:"user_id"`
	Balance int64  `json:"balance"`
}

func main() {
	s := payments{db: market.OpenDB(schema)}
	market.StartQueues(s.db, market.Results, market.Requests, s.pay)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /accounts", s.create)
	mux.HandleFunc("POST /accounts/top-up", s.topUp)
	mux.HandleFunc("GET /accounts/balance", s.balance)
	log.Fatal(http.ListenAndServe(":8082", mux))
}

func (s payments) create(w http.ResponseWriter, r *http.Request) {
	user := market.UserID(w, r)
	if user == "" {
		return
	}
	a := account{UserID: user}
	err := s.db.QueryRowContext(r.Context(), `
		INSERT INTO accounts(user_id) VALUES ($1)
		ON CONFLICT DO NOTHING RETURNING balance`, user).Scan(&a.Balance)
	if err == sql.ErrNoRows {
		market.Error(w, 409, "Счёт уже есть")
		return
	}
	if err != nil {
		market.DBError(w, err)
		return
	}
	market.JSON(w, 201, a)
}

func (s payments) topUp(w http.ResponseWriter, r *http.Request) {
	user := market.UserID(w, r)
	var input struct {
		Amount int64 `json:"amount"`
	}
	if user == "" || !market.ReadJSON(w, r, &input) {
		return
	}
	if input.Amount <= 0 {
		market.Error(w, 400, "Укажите положительную сумму в копейках")
		return
	}
	a := account{UserID: user}
	err := s.db.QueryRowContext(r.Context(), `
		UPDATE accounts SET balance = balance + $1
		WHERE user_id = $2 RETURNING balance`, input.Amount, user).Scan(&a.Balance)
	if dbErr, ok := err.(*pq.Error); ok && dbErr.Code.Name() == "numeric_value_out_of_range" {
		market.Error(w, 400, "Слишком большая сумма пополнения")
		return
	}
	sendAccount(w, a, err)
}

func (s payments) balance(w http.ResponseWriter, r *http.Request) {
	user := market.UserID(w, r)
	if user == "" {
		return
	}
	a := account{UserID: user}
	err := s.db.QueryRowContext(r.Context(),
		"SELECT balance FROM accounts WHERE user_id = $1", user).Scan(&a.Balance)
	sendAccount(w, a, err)
}

func sendAccount(w http.ResponseWriter, a account, err error) {
	if err == sql.ErrNoRows {
		market.Error(w, 404, "Счёт не найден")
		return
	}
	if err != nil {
		market.DBError(w, err)
		return
	}
	market.JSON(w, 200, a)
}
