package main

import (
	"os"
	"os/signal"
	"syscall"
	"token-golang/internal/authservice/app"
)

func main() {
	app := app.New()

	interuptSignal := make(chan os.Signal, 1)
	signal.Notify(interuptSignal, os.Interrupt, syscall.SIGTERM)

	go func() {
		app.Run()
	}()

	<-interuptSignal

	app.Close()
}
