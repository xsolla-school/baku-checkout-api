package payment

import (
	"fmt"
	"math/rand"
	"time"
)

func ProcessPayment() error {

	if rand.Intn(2) == 1 {
		return fmt.Errorf("payment failed")
	}

	return nil
}

func WithRetry() error {

	delay := 100 * time.Millisecond
	var err error

	for attempt := 0; attempt < 3; attempt++ {

		err = ProcessPayment()

		if err == nil {
			return nil
		}

		if attempt != 2 {

			time.Sleep(delay)
			delay *= 2
		}
	}

	return err
}

func Refund() error {

	delay := 50 * time.Millisecond
	var err error

	for attempt := 0; attempt < 3; attempt++ {

		err = ProcessPayment()

		if err == nil {
			return nil
		}

		if attempt != 2 {

			time.Sleep(delay)
			delay *= 2
		}
	}

	return err
}
