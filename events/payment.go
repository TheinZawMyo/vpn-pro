package events

type PaymentPaid struct {
	PaymentID      int64
	CustomerID     int64
	SubscriptionID int64
}
