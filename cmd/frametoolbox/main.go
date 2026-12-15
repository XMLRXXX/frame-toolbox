package main

import (
	"os"

	"tinytools/frame-toolbox/internal/app"
)

var version = "dev"

func main() {
	app.Run(version, os.Args[1:])
}
