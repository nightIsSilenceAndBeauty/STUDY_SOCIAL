package domain

import "time"

type Session struct {
	UserID string
	Expiry time.Time
}
