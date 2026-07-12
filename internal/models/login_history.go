package models

import "time"

// LoginHistory is a persisted record of a successful login.
type LoginHistory struct {
	ID        string
	UserID    string
	IPAddress string
	UserAgent string
	CreatedAt time.Time
}

// LoginMeta carries request metadata captured at login time.
type LoginMeta struct {
	IPAddress string
	UserAgent string
}
