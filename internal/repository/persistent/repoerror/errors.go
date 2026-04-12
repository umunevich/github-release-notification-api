package repoerror

import "fmt"

type RepoError struct {
	Code    string
	Message string
	Err     error
}

const (
	CodeNotCreated  = "not_created"
	CodeNotSelected = "not_selected"
	CodeNotUpdated  = "not_updated"
	CodeNotDeleted  = "not_deleted"
	CodeNotFound    = "not_found"
	CodeScanIssue   = "scan_issue"
)

func (r *RepoError) Error() string {
	return r.Message
}

func (r *RepoError) Unwrap() error {
	return fmt.Errorf("%s: %w", r.Message, r.Err)
}

func NotCreated(err error, msg string) error {
	return &RepoError{
		Code:    CodeNotCreated,
		Message: msg,
		Err:     err,
	}
}

func NotSelected(err error, msg string) error {
	return &RepoError{
		Code:    CodeNotSelected,
		Message: msg,
		Err:     err,
	}
}

func NotUpdated(err error, msg string) error {
	return &RepoError{
		Code:    CodeNotUpdated,
		Message: msg,
		Err:     err,
	}
}

func NotDeleted(err error, msg string) error {
	return &RepoError{
		Code:    CodeNotDeleted,
		Message: msg,
		Err:     err,
	}
}

func NotFound(msg string) error {
	return &RepoError{
		Code:    CodeNotUpdated,
		Message: msg,
	}
}

func ScanIssue(err error, msg string) error {
	return &RepoError{
		Code:    CodeScanIssue,
		Message: msg,
		Err:     err,
	}
}
