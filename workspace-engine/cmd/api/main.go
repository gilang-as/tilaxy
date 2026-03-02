package main

import (
	"log"

	workspaceengine "github.com/tilaxi/workspace-engine"
)

func main() {
	if err := workspaceengine.RunAPI(); err != nil {
		log.Fatalf("Err RunAPI(): %s", err.Error())
	}
}
