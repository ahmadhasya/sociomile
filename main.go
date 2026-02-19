package main

import (
	"sociomile/bootstrap"
)

func main() {
	app := bootstrap.Boot()

	app.Start()
}
