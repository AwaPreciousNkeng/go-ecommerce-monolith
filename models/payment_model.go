package models

import (
	"time"

	"github.com/shopspring/decimal"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type Payment struct {
	ID            bson.ObjectID 	`bson:"_id,omitempty" json:"id"`
	OrderID       bson.ObjectID 	`bson:"order_id" json:"order_id"`
	UserID        bson.ObjectID 	`bson:"user_id" json:"user_id"`
	Amount        decimal.Decimal    `bson:"amount" json:"amount"`
	Currency      string             `bson:"currency" json:"currency"`
	PaymentMethod string             `bson:"method" json:"method"`   // "card", "paypal", "stripe", "nkwa_pay", etc.
	TransactionID string             `bson:"transaction_id" json:"transaction_id"`
	Status        string             `bson:"status" json:"status"`   // "pending", "successful", "failed"
	CreatedAt     time.Time          `bson:"created_at" json:"created_at"`
	UpdatedAt     time.Time          `bson:"updated_at" json:"updated_at"`
}