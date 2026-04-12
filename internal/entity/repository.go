package entity

import (
	"errors"
	"strings"
	"time"
)

type Repository struct {
	Id          string
	Owner       string
	Name        string
	LastSeenTag string
	CreatedAt   time.Time
}

type RepositoryParser struct{}

func NewRepositryParser() *RepositoryParser {
	return &RepositoryParser{}
}

func (r *RepositoryParser) Parse(full string) (owner, name string, err error) {
	full = strings.TrimSpace(full)

	if full == "" {
		return "", "", errors.New("repository is empty")
	}

	parts := strings.Split(full, "/")
	if len(parts) != 2 {
		return "", "", errors.New("invalid repository format, expected owner/repo")
	}

	owner = strings.TrimSpace(parts[0])
	name = strings.TrimSpace(parts[1])

	if owner == "" || name == "" {
		return "", "", errors.New("owner or repository name is empty")
	}

	return owner, name, nil
}
