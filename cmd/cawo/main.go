package main

import (
	"os"

	"github.com/joho/godotenv"
	"github.com/yosekit/go-cawo/cmd/cawo/commands"
)

func main() {
	_ = godotenv.Load()

	if err := commands.Execute(); err != nil {
		os.Exit(1)
	}
}
