package main

import (
	"fmt"
	"os"

	"github.com/Dimensionexpert/Bills/internal/app"
)

func main() {
	if err := app.Run(); err != nil {
		fmt.Println("ShapoBill:", err)
		os.Exit(1)
	}
}
