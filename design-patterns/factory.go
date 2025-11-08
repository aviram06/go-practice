package main

import (
	"errors"
	"fmt"
)

const (
	Cash       = 1
	DebitCard  = 2
	CreditCard = 3
)

type PaymentMethod interface {
	Pay(amount float32) string
}

func GetPaymentMethod(m int) (PaymentMethod, error) {
	// return nil, errors.New("Not implemented yet")
	switch m {
	case Cash:
		return new(CashPM), nil
	case DebitCard:
		return new(DebitCardPM), nil
	case CreditCard:
		return new(CreditCardPM), nil
	default:
		return nil, errors.New("Not a valid payment method")
	}

}

type CashPM struct{}

func (c *CashPM) Pay(amount float32) string {
	return fmt.Sprintf("%0.2f paid using cash\n", amount)
}

type DebitCardPM struct{}

func (c *DebitCardPM) Pay(amount float32) string {
	return fmt.Sprintf("%#0.2f paid using debit card\n", amount)

}

type CreditCardPM struct{}

func (d *CreditCardPM) Pay(amount float32) string {
	return fmt.Sprintf("%#0.2f paid using new credit card implementation\n", amount)
}

func RunFactoryDemo() {
	paymentMethod, err := GetPaymentMethod(1)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(paymentMethod.Pay(100.00))
	paymentMethod, err = GetPaymentMethod(2)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(paymentMethod.Pay(200.00))
	paymentMethod, err = GetPaymentMethod(3)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(paymentMethod.Pay(300.00))
	paymentMethod, err = GetPaymentMethod(4)
	if err != nil {
		fmt.Println(err)
		return
	}
}
