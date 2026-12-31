package domain

import {
	"errors"
	"time"
}

var (
	ErrInvalidURL = errors.New("invalid url")
	ErrNotFound   = errors.New("short code not found")
	ErrCodeExists = errors.New("short code already exists")
	ErrExpired    = errors.New("short code expired")
)
