package auth

import "errors"

var (
	ErrRegistrationDisabled     = errors.New("registration is currently disabled")
	ErrInviteRequired           = errors.New("an invite code is required to register")
	ErrInvalidInvite            = errors.New("invalid or already used invite code")
	ErrInvalidUsername          = errors.New("username must be 3-30 characters and contain only letters, numbers, underscores, or hyphens")
	ErrReservedUsername         = errors.New("that username is reserved by the site and cannot be used")
	ErrUserBanned               = errors.New("your account has been banned")
	ErrNotSignedIn              = errors.New("not signed in")
	ErrLoginExpired             = errors.New("the login is invalid or has expired")
	ErrNoEngine                 = errors.New("no authentication engine by that name")
	ErrUserNotFound             = errors.New("user not found")
	ErrNoEmailAddress           = errors.New("user has no email set")
	ErrEmailDisabled            = errors.New("password reset is not available")
	ErrEmailChangeUnavailable   = errors.New("email changes are not available while the site cannot send email")
	ErrInvalidResetToken        = errors.New("reset link is invalid or has expired")
	ErrInvalidEmail             = errors.New("a valid email address is required")
	ErrEmailTaken               = errors.New("that email address is already in use")
	ErrEmailUnchanged           = errors.New("that is already your email address")
	ErrInvalidVerificationToken = errors.New("verification link is invalid or has expired")
	ErrEmailAlreadyVerified     = errors.New("your email is already verified")
	ErrEmailNotVerified         = errors.New("this email address is not verified")
)
