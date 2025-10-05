package models

import (
	"time"

	"github.com/shopspring/decimal"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type Product struct {
	ID				bson.ObjectID		`bson:"_id,omitempty" json:"id"`
	Name			string				`bson:"name" json:"name" validate:"required,min=2,max=200"`
	Description		string				`bson:"description,omitempty" json:"description,omitempty"`
	Category		string				`bson:"category,omitempty" json:"category,omitempty"`
	Brand			string				`bson:"brand,omitempty" json:"brand,omitempty"`
	Price			decimal.Decimal		`bson:"price" json:"price" validate:"required"`
	Currency		string				`bson:"currency" json:"currency" validate:"required,len=3"`
	Stock           int64				`bson:"stock" json:"stock" validate:"gte=0"`
	Variants 		[]Variant			`bson:"variants,omitempty" json:"variants,omitempty"`
	AverageRating	float64				`bson:"average_rating,omitempty" json:"average_rating,omitempty"`
	ReviewCount		int64				`bson:"review_count,omitempty" json:"review_count,omitempty"`
	ImageUrls		[]string			`bson:"images,omitempty" json:"images,omitempty"`
	CreatedAt		time.Time			`bson:"created_at" json:"created_at"`
	UpdatedAt		time.Time			`bson:"updated_at" json:"updated_at"`
}

// A Product's variation (e.g Color, size)
type Variant struct {
	Name   		string          	`bson:"name" json:"name"`
	Value  		string          	`bson:"value" json:"value"`
	Price  		*decimal.Decimal 	`bson:"price,omitempty" json:"price,omitempty"` 
	Stock  		int64           	`bson:"stock,omitempty" json:"stock,omitempty"`
	ImageUrl  	string          	`bson:"image,omitempty" json:"image,omitempty"`	
}

type ProductCreation struct {
	Name  		 string  			`bson:"name" json:"name" validate:"required,min=2,max=200"`
	Description  string  			`bson:"description,omitempty" json:"description,omitempty"`
	Category 	 string  			`bson:"category,omitempty" json:"category,omitempty"`
	Brand        string  			`bson:"brand,omitempty" json:"brand,omitempty"`
	Price        decimal.Decimal    `bson:"price" json:"price" validate:"required"`
	Currency     string             `bson:"currency" json:"currency" validate:"required,len=3"`
	Stock        int64              `bson:"stock" json:"stock" validate:"gte=0"`
	Variants 	 []Variant			`bson:"variants,omitempty" json:"variants,omitempty"`
	
}