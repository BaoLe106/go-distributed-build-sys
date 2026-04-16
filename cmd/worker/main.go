package main

import (
	"flag"
	"log"
	"net/http"

	"github.com/lgbao/go-distributed-build-sys/internal/worker"
)

func main() {
	listen := flag.String("listen", ":9091", "worker listen address")
	flag.Parse()

	srv := worker.NewServer()
	log.Printf("worker listening on %s", *listen)
	if err := http.ListenAndServe(*listen, srv.Routes()); err != nil {
		log.Fatalf("worker stopped: %v", err)
	}
}
