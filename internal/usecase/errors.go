package usecase

import "errors"

var (
	ErrRepoNotFound  = errors.New("repository not found")
	ErrInvalidRepo   = errors.New("invalid repository format")
	ErrAlreadyExists = errors.New("subscription already exists")
)
