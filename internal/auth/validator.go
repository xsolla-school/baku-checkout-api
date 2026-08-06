package auth

import (
	"fmt"
	"regexp"
	"strings"
)

var emailRe = regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]+$`)

// Errors collects field-level validation failures. It implements error so
// to render {"field": "message"} JSON).
type Errors map[string]string

func (e Errors) Error() string {
	parts := make([]string, 0, len(e))
	for field, msg := range e {
		parts = append(parts, fmt.Sprintf("%s: %s", field, msg))
	}
	return strings.Join(parts, "; ")
}

func (e Errors) Add(field, msg string) {
	e[field] = msg
}

type CredentialsInput struct {
	Email    string
	Password string
}

func ValidateCredentials(input CredentialsInput) error {
	errs := Errors{}
	
	email := strings.TrimSpace(input.Email)
	if email == "" {
		errs.Add("email", "is required")
	} else if !emailRe.MatchString(email) {
		errs.Add("email", "must be a valid email address")
	}
	
	if len(input.Password) < 8 {
		errs.Add("password", "must be at least 8 characters")
	}
	
	if len(errs) > 0 {
		return errs
	}
	return nil
}