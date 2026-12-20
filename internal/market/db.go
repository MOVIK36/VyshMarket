package market

import (
	"database/sql"
	"encoding/json"
	"log"
	"os"

	_ "github.com/lib/pq"
)

func OpenDB(schema string) *sql.DB {
	db, err := sql.Open("postgres", os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}
	db.SetMaxOpenConns(15)
	_, err = db.Exec(schema + `
		CREATE TABLE IF NOT EXISTS outbox (
			order_id BIGINT PRIMARY KEY,
			body JSONB NOT NULL
		);`)
	if err != nil {
		log.Fatal(err)
	}
	return db
}

func SaveEvent(tx *sql.Tx, orderID int64, event any) error {
	body, err := json.Marshal(event)
	if err != nil {
		return err
	}
	_, err = tx.Exec("INSERT INTO outbox(order_id, body) VALUES ($1, $2)", orderID, string(body))
	return err
}
