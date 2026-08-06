package jwtauth

import (
	"fmt"
	"regexp"
	"strings"
)

var emailRe = regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]+$`)

// Errors collects field-level validation failures. It implements error so
// handlers can return it directly, and callers can also inspect it as a map
// (e.g. to render {"field": "message"} JSON).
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

func (e Errors) HasErrors() bool {
	return len(e) > 0
}

func newErrors() Errors {
	return Errors{}
}

// --- Item ---

type ItemInput struct {
	Name     string
	Category string
	Price    float64
	Stock    int
}

func ValidateItem(in ItemInput) error {
	errs := newErrors()
	
	if strings.TrimSpace(in.Name) == "" {
		errs.Add("name", "is required")
	}
	if strings.TrimSpace(in.Category) == "" {
		errs.Add("category", "is required")
	}
	if in.Price < 0 {
		errs.Add("price", "must be >= 0")
	}
	if in.Stock < 0 {
		errs.Add("stock", "must be >= 0")
	}
	
	if errs.HasErrors() {
		return errs
	}
	return nil
}

// --- Cart ---

type CartItemInput struct {
	ItemID   string
	Quantity int
}

func ValidateCartItem(in CartItemInput) error {
	errs := newErrors()
	
	if strings.TrimSpace(in.ItemID) == "" {
		errs.Add("item_id", "is required")
	}
	if in.Quantity <= 0 {
		errs.Add("quantity", "must be > 0")
	}
	
	if errs.HasErrors() {
		return errs
	}
	return nil
}

// --- Order ---

// ValidateOrderCreate checks that a cart has at least one line item before an
// order can be placed from it.
func ValidateOrderCreate(lineItemCount int) error {
	if lineItemCount == 0 {
		errs := newErrors()
		errs.Add("cart", "must contain at least one item")
		return errs
	}
	return nil
}

// --- Auth ---

type CredentialsInput struct {
	Email    string
	Password string
}

func ValidateCredentials(in CredentialsInput) error {
	errs := newErrors()
	
	email := strings.TrimSpace(in.Email)
	if email == "" {
		errs.Add("email", "is required")
	} else if !emailRe.MatchString(email) {
		errs.Add("email", "must be a valid email address")
	}
	
	if len(in.Password) < 8 {
		errs.Add("password", "must be at least 8 characters")
	}
	
	if errs.HasErrors() {
		return errs
	}
	return nil
}