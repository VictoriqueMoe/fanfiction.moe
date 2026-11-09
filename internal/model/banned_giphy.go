package model

import (
	"time"
)

type (
	BannedGiphy struct {
		Kind      string
		Value     string
		CreatedAt time.Time
		CreatedBy *string
		Reason    string
	}
)
