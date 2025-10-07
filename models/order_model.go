package models

import (
	"time"

	"github.com/shopspring/decimal"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type Order struct {
	ID           bson.ObjectID `bson:"_id,omitempty" json:"id"`
	UserID       bson.ObjectID `bson:"user_id" json:"user_id"`
	Items        []OrderItem        `bson:"items" json:"items"`
	Total        decimal.Decimal    `bson:"total" json:"total"`
	Currency     string             `bson:"currency" json:"currency"`
	PaymentID    bson.ObjectID `bson:"payment_id,omitempty" json:"payment_id,omitempty"`
	ShippingAddr string            `bson:"shipping_addr" json:"shipping_addr"`
	Status       string             `bson:"status" json:"status"` // "pending", "paid", "shipped", "delivered", "cancelled"

	CreatedAt     time.Time          `bson:"placed_at" json:"placed_at"`
	UpdatedAt    time.Time          `bson:"updated_at" json:"updated_at"`
}

type OrderItem struct {
	ProductID bson.ObjectID 	`bson:"product_id" json:"product_id"`
	Name      string             `bson:"name" json:"name"`
	Price     decimal.Decimal    `bson:"price" json:"price"`
	Quantity  int64              `bson:"quantity" json:"quantity"`
	Image     string             `bson:"image,omitempty" json:"image,omitempty"`
}