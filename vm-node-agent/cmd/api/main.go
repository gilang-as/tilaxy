package main

import (
	"log"

	vmnodeagent "github.com/tilaxi/vm-node-agent"
)

func main() {
	if err := vmnodeagent.RunAPI(); err != nil {
		log.Fatalf("Err RunAPI(): %s", err.Error())
	}
}
