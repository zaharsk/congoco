package main

import (
	"congoco/internal/congoco"
)

func main() {
	congoco, err := congoco.New()
	if err != nil {
		panic(err)
	}
	congoco.Hello()
}
