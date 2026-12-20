package market

import (
	"database/sql"
	"errors"
	"log"
	"os"
	"strconv"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

var ErrBadEvent = errors.New("некорректное сообщение")

func StartQueues(db *sql.DB, outgoing, incoming string, handle func([]byte) error) {
	go run(outgoing, func(ch *amqp.Channel) error {
		return publish(db, ch, outgoing)
	})
	go run(incoming, func(ch *amqp.Channel) error {
		return consume(ch, incoming, handle)
	})
}

func run(queue string, work func(*amqp.Channel) error) {
	for {
		err := connect(queue, work)
		log.Println(queue, err)
		time.Sleep(2 * time.Second)
	}
}

func connect(queue string, work func(*amqp.Channel) error) error {
	conn, err := amqp.Dial(os.Getenv("RABBIT_URL"))
	if err != nil {
		return err
	}
	defer conn.Close()
	ch, err := conn.Channel()
	if err != nil {
		return err
	}
	_, err = ch.QueueDeclare(queue, true, false, false, false, nil)
	if err != nil {
		return err
	}
	return work(ch)
}

func publish(db *sql.DB, ch *amqp.Channel, queue string) error {
	if err := ch.Confirm(false); err != nil {
		return err
	}
	confirms := ch.NotifyPublish(make(chan amqp.Confirmation, 1))
	returns := ch.NotifyReturn(make(chan amqp.Return, 1))

	for {
		var id int64
		var body []byte
		err := db.QueryRow("SELECT order_id, body FROM outbox ORDER BY order_id LIMIT 1").Scan(&id, &body)
		if err == sql.ErrNoRows {
			time.Sleep(200 * time.Millisecond)
			continue
		}
		if err != nil {
			return err
		}
		msg := amqp.Publishing{
			MessageId:    strconv.FormatInt(id, 10),
			DeliveryMode: amqp.Persistent,
			ContentType:  "application/json",
			Body:         body,
		}
		if err := ch.Publish("", queue, true, false, msg); err != nil {
			return err
		}

		// В каждый момент ждём подтверждение только для одного сообщения
		select {
		case confirm := <-confirms:
			if !confirm.Ack {
				return errors.New("нет подтверждения от RabbitMQ")
			}
		case <-time.After(10 * time.Second):
			return errors.New("истекло время ожидания подтверждения")
		}
		// Если очередь удалили, RabbitMQ возвращает сообщение до подтверждения
		select {
		case <-returns:
			return errors.New("сообщение не попало в очередь")
		default:
		}
		if _, err := db.Exec("DELETE FROM outbox WHERE order_id = $1", id); err != nil {
			return err
		}
	}
}

func consume(ch *amqp.Channel, queue string, handle func([]byte) error) error {
	if err := ch.Qos(1, 0, false); err != nil {
		return err
	}
	messages, err := ch.Consume(queue, "", false, false, false, false, nil)
	if err != nil {
		return err
	}
	for msg := range messages {
		err := handle(msg.Body)
		if err == ErrBadEvent {
			log.Println(queue, err)
			if err := msg.Reject(false); err != nil {
				return err
			}
			continue
		}
		if err != nil {
			// При закрытии соединения RabbitMQ вернёт сообщение в очередь
			return err
		}
		if err := msg.Ack(false); err != nil {
			return err
		}
	}
	return errors.New("очередь закрыта")
}
