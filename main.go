package main

import (
	"fmt"
	"log"
	"os"

	"github.com/tadeifelipe/command-line/app"
)

func main() {
	fmt.Println("Starting the application...")

	application := app.Generate()

	if err := application.Run(os.Args); err != nil {
		log.Fatal(err)
	}
}
