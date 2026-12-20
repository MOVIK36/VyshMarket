package main

import (
	"database/sql"
	"log"
	"net/http"
	"strconv"
	"strings"

	"vyshmarket/internal/market"
)

const schema = `
	CREATE TABLE IF NOT EXISTS orders (
		id BIGSERIAL PRIMARY KEY,
		user_id TEXT NOT NULL,
		amount BIGINT NOT NULL CHECK (amount > 0),
		description TEXT NOT NULL,
		status TEXT NOT NULL DEFAULT 'NEW' CHECK (status IN ('NEW', 'FINISHED', 'CANCELLED'))
	);
	CREATE INDEX IF NOT EXISTS orders_user ON orders(user_id, id);
`

type orders struct {
	db *sql.DB
}

type order struct {
	ID          int64  `json:"id"`
	UserID      string `json:"user_id"`
	Amount      int64  `json:"amount"`
	Description string `json:"description"`
	Status      string `json:"status"`
}

func main() {
	s := orders{db: market.OpenDB(schema)}
	market.StartQueues(s.db, market.Requests, market.Results, s.finish)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /orders", s.create)
	mux.HandleFunc("GET /orders", s.list)
	mux.HandleFunc("GET /orders/{id}", s.get)
	log.Fatal(http.ListenAndServe(":8081", mux))
}

func (s orders) create(w http.ResponseWriter, r *http.Request) {
	user := market.UserID(w, r)
	var input struct {
		Amount      int64  `json:"amount"`
		Description string `json:"description"`
	}
	if user == "" || !market.ReadJSON(w, r, &input) {
		return
	}
	input.Description = strings.TrimSpace(input.Description)
	if input.Amount <= 0 {
		market.Error(w, 400, "Укажите положительную сумму в копейках")
		return
	}
	if input.Description == "" || strings.ContainsRune(input.Description, 0) {
		market.Error(w, 400, "Укажите описание заказа")
		return
	}
	o := order{UserID: user, Amount: input.Amount, Description: input.Description}
	if err := s.save(&o); err != nil {
		market.DBError(w, err)
		return
	}
	market.JSON(w, 201, o)
}

func (s orders) list(w http.ResponseWriter, r *http.Request) {
	user := market.UserID(w, r)
	if user == "" {
		return
	}
	rows, err := s.db.QueryContext(r.Context(), `
		SELECT id, amount, description, status FROM orders
		WHERE user_id = $1 ORDER BY id`, user)
	if err != nil {
		market.DBError(w, err)
		return
	}
	defer rows.Close()

	result := []order{}
	for rows.Next() {
		o := order{UserID: user}
		if err := rows.Scan(&o.ID, &o.Amount, &o.Description, &o.Status); err != nil {
			market.DBError(w, err)
			return
		}
		result = append(result, o)
	}
	if err := rows.Err(); err != nil {
		market.DBError(w, err)
		return
	}
	market.JSON(w, 200, result)
}

func (s orders) get(w http.ResponseWriter, r *http.Request) {
	user := market.UserID(w, r)
	if user == "" {
		return
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		market.Error(w, 400, "Некорректный ID заказа")
		return
	}
	o := order{ID: id, UserID: user}
	err = s.db.QueryRowContext(r.Context(), `
		SELECT amount, description, status FROM orders
		WHERE id = $1 AND user_id = $2`, id, user).Scan(&o.Amount, &o.Description, &o.Status)
	if err == sql.ErrNoRows {
		market.Error(w, 404, "Заказ не найден")
		return
	}
	if err != nil {
		market.DBError(w, err)
		return
	}
	market.JSON(w, 200, o)
}
