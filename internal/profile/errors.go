package profile

import "errors"

var (
	ErrUserNotFound             = errors.New("user not found")
	ErrInvalidDefaultProfileTab = errors.New("default_profile_tab is not a valid tab id")
	ErrInvalidDMsFrom           = errors.New("dms_from must be nobody, following or everyone")
	ErrInvalidWebsite           = errors.New("your website must be a full http or https address")
	ErrEmptyDisplayName         = errors.New("display name is required")
	ErrDisplayNameLocked        = errors.New("your display name has been locked by staff and cannot be changed")
)
