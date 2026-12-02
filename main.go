package main

import (
	"context"
	"log"
	"ordin/cmd"
	"ordin/internal"
	"os"
)

func main() {
	cmd := cmd.CliRunner(internal.NewOrdin())
	if err := cmd.Run(context.Background(), os.Args); err != nil {
		log.Fatal(err)
	}
}
