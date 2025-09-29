package main

import (
	"time"

	"github.com/go-vgo/robotgo"
)

func main() {
	for {
		robotgo.MoveSmooth(800, 500, 1.0, 1.0)
		time.Sleep(3 * time.Minute)
		robotgo.MoveSmooth(500, 800, 1.0, 1.0)
		time.Sleep(3 * time.Minute)
	}
}
