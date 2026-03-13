package main

import (
	"asciiGo/cmd"
	"os"
)

func main() {
	switch os.Args[1] {
	case "ascii":
		cmd.Ascii(os.Args[2])

	default:
		return
	}
}
