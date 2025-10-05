package main

import "fmt"

///still breaking the solid rules
type payment struct {
	// paymentGTW razorPay
	paymentGTW strip
}

func (p payment) makePayment(amount float64) {
	// paymentGateWay := razorPay{}
	// paymentGateWay := strip{}
	// paymentGateWay.pay(amount)

	///Improved Logical Implementation
	p.paymentGTW.pay(amount)
}

type razorPay struct{}

func (r razorPay) pay(amount float64) {
	fmt.Println("Making Payment with --> Razor Pay")
	fmt.Println("Paid Amount --> ", amount)
}

type strip struct{}

func (s strip) pay(amount float64) {
	fmt.Println("Making Payment with --> Strip Pay")
	fmt.Println("Paid Amount --> ", amount)
}

func main() {

	newPayment := payment{}
	newPayment.makePayment(5000)

}
