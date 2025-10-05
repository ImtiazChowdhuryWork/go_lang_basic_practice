package main

import "fmt"

type paymenter interface {
	pay(amount float64)
}

///Section : -------------///Making Payment///----------------------
type payment struct {
	paymentGTW paymenter
}

func (p payment) makePayment(amount float64) {

	///Section : -------------///Payment Type --> PAYMENTER_INTERFACE///---------------

	p.paymentGTW.pay(amount)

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

	razorPayGTW := razorPay{}
	newPayment := payment{}

	newPayment.paymentGTW = razorPayGTW
	newPayment.makePayment(100)

}
