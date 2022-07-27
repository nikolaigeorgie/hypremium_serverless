package types

import (
	"time"
)

// Purchase is the definition of a Purchase datatype
type Purchase struct {
	ProductID   uint64    `dynamodbav:"productID" json:"product_id"`
	Time        time.Time `dynamodbav:"time,unixtime" json:"time"`
	Price       uint64    `dynamodbav:"price,omitempty" json:"price"`
	OrderNumber string    `dynamodbav:"orderNumber" json:"order_number"`
}

// Deal is the definition of a ProductDiscount datatype
type Deal struct {
	Key          string                 `dynamodbav:"key" json:"key"`
	CurrentPrice uint64                 `dynamodbav:"currentPrice,omitempty" json:"current_price"`
	Discount     float64                `dynamodbav:"discount,omitempty" json:"discount"`
	Product      map[string]interface{} `dynamodbav:"product,omitempty" json:"product"`
	ProductID    uint64                 `dynamodbav:"productID" json:"product_id"`
}

// HourlyAverage stores the average price data from the past hour
type HourlyAverage struct {
	ProductID  uint64     `dynamodbav:"productID" json:"product_id"`
	Price      uint64     `dynamodbav:"price,omitempty" json:"price"`
	Hour       uint64     `dynamodbav:"hour" json:"index"`
	StartStamp *time.Time `dynamodbav:"startStamp,omitempty" json:"start_stamp"`
}

// DailyAverage stores the average price data from the past day
type DailyAverage struct {
	ProductID  uint64     `dynamodbav:"productID" json:"product_id"`
	Price      uint64     `dynamodbav:"price,omitempty" json:"price"`
	Day        uint64     `dynamodbav:"day" json:"index"`
	StartStamp *time.Time `dynamodbav:"startStamp,omitempty" json:"start_stamp"`
}

// WeeklyAverage stores the average price data from the past Week
type WeeklyAverage struct {
	ProductID  uint64     `dynamodbav:"productID" json:"product_id"`
	Price      uint64     `dynamodbav:"price,omitempty" json:"price"`
	Week       uint64     `dynamodbav:"week" json:"index"`
	StartStamp *time.Time `dynamodbav:"startStamp,omitempty" json:"start_stamp"`
}

// Averages stores the average price data across a multitude of time spans in appropriate increments of time
type Averages struct {
	Day   []*HourlyAverage `json:"day"`
	Week  []*DailyAverage  `json:"week"`
	Month []*DailyAverage  `json:"month"`
	Year  []*WeeklyAverage `json:"year"`
}
