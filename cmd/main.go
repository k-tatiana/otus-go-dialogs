package main

import (
	"log"

	_ "net/http/pprof"

	_ "go.uber.org/automaxprocs"

	"otus/go-server-dialogs/internal/server"
)

func main() {
	srv := server.NewServer(":8082")

	if err := srv.Start(); err != nil {
		log.Fatalf("Could not start server: %v", err)
	}
}
