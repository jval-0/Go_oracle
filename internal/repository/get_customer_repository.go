package repository

import (
	"database/sql"
	"testing_GO/internal/models"
)

func GetAllCustomers(db *sql.DB) ([]models.GeatherAllDetails, error) {
	query := `SELECT customer_id,
		first_name,
		last_name,
		email,
		phone_number,
		account_number,
		account_type,
		NVL(balance, 0) as balance,
		status,
		created_at
		 FROM customer_accounts`

	rows, err := db.Query(query)

	if err != nil {
		// log.Fatal("Not found")
		return nil, err
	}

	defer rows.Close()

	var result []models.GeatherAllDetails

	for rows.Next() {
		var gather models.GeatherAllDetails

		err := rows.Scan(
			&gather.CustomerId,
			&gather.FirstName,
			&gather.LastName,
			&gather.Email,
			&gather.PhoneNumber,
			&gather.AccountNumber,
			&gather.AccountType,
			&gather.Balance,
			&gather.Status,
			&gather.CreatedAt,
		)

		if err != nil {
			return nil, err
		}

		result = append(result, gather)
	}

	return result, nil
}
