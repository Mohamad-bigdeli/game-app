package phonenumber

import (
	"fmt"
	"strconv"
)

func ValidatePhoneNumber(phoneNumber string) error {

	if len(phoneNumber) != 11 {
		return fmt.Errorf("phone number must be 11 characters")
	}

	if _, err := strconv.Atoi(phoneNumber); err != nil {
		return fmt.Errorf("phone number must be a number")
	}

	// TODO - we can use regular expression to support '+98' pattern
	if phoneNumber[0:2] != "09" {
		return fmt.Errorf("phone number must start with '09'")
	}

	return nil
}
