package main

import (
	"chatapp/server"
	"context"
	"log"
)

func main() {
	ctx := context.Background()

	s, err := server.NewServer(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer s.Shutdown()
	s.Initialize()
	err = s.Run()
	if err != nil {
		log.Fatal(err)
	}
}
