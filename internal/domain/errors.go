package domain

import "fmt"

type RuleError struct {
	Code string `json:"code"`
	Text string `json:"message"`
}

func (e *RuleError) Error() string { return e.Code + ": " + e.Text }

func Invalid(field, detail string) error {
	return &RuleError{Code: "invalid_" + field, Text: detail}
}

func Missing(kind, id string) error {
	return &RuleError{Code: "not_found", Text: fmt.Sprintf("%s %q was not found", kind, id)}
}

func Conflict(detail string) error {
	return &RuleError{Code: "conflict", Text: detail}
}

func Forbidden(detail string) error {
	return &RuleError{Code: "invalid_state", Text: detail}
}

func CodeOf(err error) string {
	if typed, ok := err.(*RuleError); ok {
		return typed.Code
	}
	return "internal"
}

func MessageOf(err error) string {
	if typed, ok := err.(*RuleError); ok {
		return typed.Text
	}
	return "internal service error"
}
