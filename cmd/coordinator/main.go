package main

import (
	"flag"
	"log"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"github.com/lgbao/go-distributed-build-sys/internal/cache"
	"github.com/lgbao/go-distributed-build-sys/internal/coordinator"
	"github.com/lgbao/go-distributed-build-sys/internal/scheduler"
)

func main() {
	listen := flag.String("listen", ":8080", "coordinator listen address")
	manifest := flag.String("manifest", "examples/cpp-project/build.json", "path to project manifest")
	cacheRoot := flag.String("cache-dir", ".dbs/cas", "content-addressable storage directory")
	workers := flag.String("workers", "http://127.0.0.1:9091", "comma-separated worker base URLs")
	maxParallel := flag.Int("parallel", 4, "max parallel targets")
	flag.Parse()

	cas, err := cache.NewCAS(filepath.Clean(*cacheRoot))
	if err != nil {
		log.Fatalf("init cache: %v", err)
	}
	workerList := strings.Split(*workers, ",")
	sch := scheduler.NewClient(workerList, 120*time.Second)

	srv, err := coordinator.NewServer(*manifest, cas, sch, *maxParallel)
	if err != nil {
		log.Fatalf("init coordinator: %v", err)
	}

	log.Printf("coordinator listening on %s", *listen)
	if err := http.ListenAndServe(*listen, srv.Routes()); err != nil {
		log.Fatalf("coordinator stopped: %v", err)
	}
}
