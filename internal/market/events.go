package market

const (
	Requests = "payment_requests"
	Results  = "payment_results"

	Finished  = "FINISHED"
	Cancelled = "CANCELLED"
)

type PaymentRequest struct {
	OrderID int64  `json:"order_id"`
	UserID  string `json:"user_id"`
	Amount  int64  `json:"amount"`
}

type PaymentResult struct {
	OrderID int64  `json:"order_id"`
	Status  string `json:"status"`
}
