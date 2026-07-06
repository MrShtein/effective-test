package validator

import "github.com/google/uuid"

func IsNotValidUUIDString(value string) bool {
	return uuid.Validate(value) != nil
}

func IsNotValidUUID(value uuid.UUID) bool {
	return uuid.Validate(value.String()) != nil
}
