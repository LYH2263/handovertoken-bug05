package main

import (
	"context"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/LYH2263/go-handovertoken"
	"github.com/LYH2263/go-handovertoken/internal/api"
)

func main() {
	addr := flag.String("addr", ":8220", "listen address")
	web := flag.String("web", "web", "static web root")
	flag.Parse()

	svc, err := handovertoken.New(handovertoken.Options{SweepEvery: 5 * time.Second})
	if err != nil {
		log.Fatal(err)
	}
	defer svc.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go svc.StartSweeper(ctx)

	go func() {
		sig := make(chan os.Signal, 1)
		signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
		<-sig
		cancel()
	}()

	srv := &api.Server{Service: svc, WebDir: *web}
	log.Printf("移交令牌服务 listening on %s", *addr)
	log.Fatal(http.ListenAndServe(*addr, srv.Handler()))
}
