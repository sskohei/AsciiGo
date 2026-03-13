package cmd

import (
	"asciiGo/font"
	"fmt"
)

func Ascii(word string) {
	height := len(font.Diagonal['A'])

	for i := 0; i < height; i++ {
		for _, c := range word {
			fmt.Print(font.Diagonal[c][i], " ")
		}
		fmt.Println()
	}
}
