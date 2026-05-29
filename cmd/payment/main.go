package main

import "github.com/skakunma/FishermanTrail/pkg/app/payment"

func main() {
	err := payment.StartApplication()
	if err != nil {
		panic(err)
	}
}
