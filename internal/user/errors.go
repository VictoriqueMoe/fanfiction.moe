package user

import (
	"errors"
	"fmt"
)

var (
	ErrUserNotFound       = errors.New("user not found")
	ErrUsernameTaken      = errors.New("username already taken")
	ErrInvalidCredentials = errors.New("invalid username or password")
	ErrIncorrectPassword  = errors.New("your current password is incorrect")
	ErrPasswordTooShort   = errors.New("password is too short")
	ErrPasswordTooLong    = errors.New("password is longer than 1024 bytes")
	ErrUnknownSetting     = errors.New("there is no such setting")
	ErrInvalidSetting     = errors.New("that is not one of the setting's choices")
)

type (
	PasswordTooShortError struct {
		MinLength int
	}
)

func (e PasswordTooShortError) Error() string {
	return fmt.Sprintf("password must be at least %d characters", e.MinLength)
}

func (e PasswordTooShortError) Is(target error) bool {
	return target == ErrPasswordTooShort
}
