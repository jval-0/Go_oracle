package validator

import "errors"

func ValidateCustomer(
	first_name string,
	lastName string,
	email string,
	phonenumber string,
	accounttype string,
) error {

	if first_name == "" {
		return errors.New("first_name is required")
	}

	if lastName == "" {
		return errors.New("last_name is required")
	}

	if email == "" {
		return errors.New("email is required")
	}

	if phonenumber == "" {
		return errors.New("phonenumber is required")
	}

	if accounttype == "" {
		return errors.New("accountype is required")
	}

	return nil
}
