package main

import "github.com/skakunma/FishermanTrail/pkg/app/order"

func main() {
	err := order.StartApplication()
	if err != nil {
		panic(err)
	}
}
