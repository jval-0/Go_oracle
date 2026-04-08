package service

import (
	"database/sql"
	"errors"
	"testing_GO/internal/models"
	"testing_GO/internal/repository"
)

type CustomerService struct {
	DB *sql.DB
}

func NewCustomerService(db *sql.DB) *CustomerService {
	return &CustomerService{DB: db}
}

func (s *CustomerService) CreateCustomer(input models.CreateCustomersDetails) (*models.CreateCustomerFeedback, error) {
	result, err := repository.CreateUser(
		s.DB,
		input.FirstName,
		input.LastName,
		input.Email,
		input.PhoneNumber,
		input.AccountType,
	)

	if err != nil {
		return nil, err
	}

	return result, nil

}

// TO GET ALL CUSTOMERS
func (s *CustomerService) GetAllCustomers() ([]models.GeatherAllDetails, error) {
	customers, err := repository.GetAllCustomers(s.DB)
	if err != nil {
		return nil, err
	}

	return customers, nil
}


// TO GET CUSTOMERS BY THERE ID

func (s *CustomerService) GetCustomerByID(id int64) (*models.GeatherAllDetails, error) {
	if id <= 0 {
		return nil, errors.New("Invalid customer ID")
	}

	customer, err := repository.GetCustomerByID(s.DB, id)
	if err != nil {
		return nil, err
	}

	if customer == nil {
		return nil, errors.New("Customer not found")
	}

	return customer, nil
}