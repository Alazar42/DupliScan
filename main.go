package main

import (
	"melkam/dupliscan/config"

	"os"
)

func main() {
	config.ProcessArgs(os.Args[1:])
}
