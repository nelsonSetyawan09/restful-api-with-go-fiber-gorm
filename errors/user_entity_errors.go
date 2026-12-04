package errors

import "errors"

var (
	ErrUserNotFound  = errors.New("User not found")
	ErrDuplicateUser = errors.New("Email or phone number already exists")
)
