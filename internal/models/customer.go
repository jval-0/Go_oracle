package models

import (
	"time"
)

type CreateCustomersDetails struct {
	FirstName   string `json:"firstname"`
	LastName    string `json:"lastname"`
	Email       string `json:"email"`
	PhoneNumber string `json:"phonenumber"`
	AccountType string `json:"accounttype"`
}

type CreateCustomerFeedback struct {
	CustomerId    int64 `json:"customerid"`
	AccountNumber int64 `json:"accountnumber"`
}

type GeatherAllDetails struct {
	CustomerId    int64  `json:"customer_id"`
	FirstName     string `json:"first_name"`
	LastName      string `json:"last_name"`
	Email         string `json:"email"`
	PhoneNumber   string `json:"phone_number"`
	AccountNumber int64  `json:"account_number"`
	AccountType   string `json:"account_type"`
	Balance       int  `json:"balance"`
	Status        *string `json:"status"`
	CreatedAt     *time.Time `json:"created_at"`
}