package main

import "github.com/skakunma/FishermanTrail/pkg/app/bot"

func main() {
	if err := bot.StartApplication(); err != nil {
		panic(err)
	}
}
