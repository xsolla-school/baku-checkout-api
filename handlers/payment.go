package handlers

import (
	"errors"
	"math/rand"
	"time"
)

var PaymentFailedError = errors.New("Payment failed")

func mockPayment() error {
	if rand.Intn(10) < 5 {
		return PaymentFailedError
	}

	return nil
}

func processPaymentWithRetry() error {
	delayTimes := []time.Duration{100 * time.Millisecond, 200 * time.Millisecond, 400 * time.Millisecond}

	var err error
	for attempt := 0; attempt < len(delayTimes); attempt++ {
		err = mockPayment()
		if err == nil {
			return nil
		}

		if attempt < len(delayTimes) {
			time.Sleep(delayTimes[attempt])
		}
	}
	return err
}
