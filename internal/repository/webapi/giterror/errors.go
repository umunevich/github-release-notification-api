package giterror

import "fmt"

type GitError struct {
	Code    string
	Message string
	Err     error
}

const (
	CodeRateLimit           = "rate_limit"
	CodeNotGetRepo          = "not_get_repo"
	CodeNotGetLatestRelease = "not_get_latest_release"
)

func (r *GitError) Error() string {
	return r.Message
}

func (r *GitError) Unwrap() error {
	return fmt.Errorf("%s: %w", r.Message, r.Err)
}

func RateLimit(err error, msg string) error {
	return &GitError{
		Code:    CodeRateLimit,
		Message: msg,
		Err:     err,
	}
}

func NotGetRepo(err error, msg string) error {
	return &GitError{
		Code:    CodeNotGetRepo,
		Message: msg,
		Err:     err,
	}
}

func NotGetLatestRelease(err error, msg string) error {
	return &GitError{
		Code:    CodeNotGetLatestRelease,
		Message: msg,
		Err:     err,
	}
}
