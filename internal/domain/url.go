package domain

import {
	"errors"
	"time"
}

type URL struct {
	Code string
	LongURL string
	CreatedAt time.Time
	ExpiresAt *time.Time
}

func (u *URL) IsExpired(now time.Time) bool {
	if u.ExpiresAt == nil {
		return false
	}
	return now.After(*u.ExpiresAt)
}
