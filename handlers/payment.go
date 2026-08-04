package handlers

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"time"
)

const maxAttempts = 4

func chargePayment(amount int) error {
	if rand.IntN(3) == 1 {
		return errors.New("cannot charge a payment")
	}
	return nil
}

func payWithRetry(amount int) error {
	delay := 100 * time.Millisecond
	var err error

	for attempt := 1; attempt <= maxAttempts; attempt++ {
		if err = chargePayment(amount); err == nil {
			return nil
		}
		if attempt < maxAttempts {
			time.Sleep(delay)
			delay *= 2
		}
	}
	return fmt.Errorf("payment failed after %d attempts: %w", maxAttempts, err)
}
