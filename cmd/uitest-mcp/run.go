package main

import (
	"log"
	"os"
)

func main() {
	log.SetFlags(0)
	log.SetOutput(os.Stderr)
	server := &mcpServer{}
	if err := serve(os.Stdin, os.Stdout, server); err != nil {
		log.Fatal(err)
	}
}
