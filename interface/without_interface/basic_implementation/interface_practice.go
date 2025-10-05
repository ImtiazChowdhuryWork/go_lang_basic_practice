package main

import "fmt"

///Section : -------------///Making Payment///----------------------
type payment struct{}

func (p payment) makePayment(amount float64) {

	///Section : -------------///Payment Type --> RAZOR_PAY///---------------
	// paymentGateWay := razorPay{}

	paymentGateWay := strip{}

	///Section : Payment Type --> STRIP
	paymentGateWay.pay(amount)
}

///Section : -----------Payment Gateway Type : RazorPage
type razorPay struct{}

///Section : RzorPay -> Paymnt Method
func (r razorPay) pay(amount float64) {
	fmt.Println("Payment Gatway : RazorPay")
	fmt.Println("Making Payment -> Amount : ", amount)
}

///section : --------------Payment Gateway Type : Stripe
type strip struct{}

///Section : RzorPay -> Paymnt Method
func (s strip) pay(amount float64) {
	fmt.Println("Payment Gatway : RazorPay")
	fmt.Println("Making Payment -> Amount : ", amount)
}

func main() {

	newPayment := payment{}
	newPayment.makePayment(100)

}
