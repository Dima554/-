package main

import "github.com/skakunma/FishermanTrail/pkg/app/user"

func main() {
	err := user.StartApplication()
	if err != nil {
		panic(err)
	}
}
