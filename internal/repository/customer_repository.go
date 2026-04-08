package repository

import (
	"database/sql"
	"errors"
	"strings"
	"testing_GO/internal/models"
	"testing_GO/internal/validator"

	_ "github.com/godror/godror"
)

func CreateUser(db *sql.DB, firstname, lastname, email, phonenumber, accounttype string) (*models.CreateCustomerFeedback, error) {
	if err := validator.ValidateCustomer(firstname, lastname, email, phonenumber, accounttype); err != nil {
		return nil, err
	}

	var customerID int64
	var accountNumber int64

	_, err := db.Exec(`
		BEGIN 
			create_bank_details( :1, :2, :3, :4, :5, :6, :7);
		END;`,
		firstname,
		lastname,
		email,
		accounttype,
		phonenumber,
		sql.Out{Dest: &customerID},
		sql.Out{Dest: &accountNumber},
	)

	if err != nil {
		if strings.Contains(err.Error(), "ORA-20001") {
			return nil, errors.New("email already exists in database")
		}

		return nil, err
	}

	feedback := &models.CreateCustomerFeedback{
		CustomerId:    customerID,
		AccountNumber: accountNumber,
	}

	return feedback, nil
}
