package repository

import (
	"database/sql"
	"testing_GO/internal/models"
)

func GetCustomerByID(db *sql.DB, id int64) (*models.GeatherAllDetails, error) {
	query := `SELECT customer_id,
		first_name,
		last_name,
		email,
		phone_number,
		account_number,
		account_type,
		NVL(balance, 0),
		status,
		created_at
		FROM customer_accounts
		WHERE customer_id = :1`

		row := db.QueryRow(query, id)

		var getId models.GeatherAllDetails

		err := row.Scan(
			&getId.CustomerId,
			&getId.FirstName,
			&getId.LastName,
			&getId.Email,
			&getId.PhoneNumber,
			&getId.AccountNumber,
			&getId.AccountType,
			&getId.Balance,
			&getId.Status,
			&getId.CreatedAt,
		)

		if err != nil {
			if err == sql.ErrNoRows {
				return nil, err
			}
			return nil, err
		}

		return &getId, nil
} 