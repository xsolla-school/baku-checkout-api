package payment

import (
	"math/rand"
	"errors"
)


type PaymentService interface{
	Charge(userID int, orderID int) error
}

type MockPaymentService struct{
	FailureRate int
}

func NewMockPaymentService(failureRate int) *MockPaymentService{
	return &MockPaymentService{
		FailureRate: failureRate,
	}
}

func (m *MockPaymentService) Charge (userID int, orderID int) error{
	randomNumber := rand.Int()%100 

	if(randomNumber >= m.FailureRate){
		return errors.New("Payment Failed")
	}
	return nil
}