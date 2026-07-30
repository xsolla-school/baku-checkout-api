package payment

import (
	"errors"
	"math/rand"
	"time"
)

func Charge(amount int) error {
	if rand.Intn(2)%2 != 0 {
		return errors.New("payment failed")
	}
	return nil
}

func ChargeWithRetry(amount int) error {
	var err error
	for d := 100; d <= 400; d *= 2 {
		err = Charge(amount)
		if err == nil {
			return nil
		}
		if d < 400 {
			time.Sleep(time.Duration(d) * time.Millisecond)
		}
	}
	return err
}
