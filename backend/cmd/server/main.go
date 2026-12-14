package main

import (
	"calculatorapp/api"
	"calculatorapp/calculator"
	"flag"
	"log"
	"net/http"
	"time"
)

func main() {
	addr := flag.String("addr", ":8080", "HTTP listen address")
	static := flag.String("static", "../frontend/dist", "built frontend directory")
	flag.Parse()
	mux := http.NewServeMux()
	handler := api.Handler(calculator.Calculate)
	mux.Handle("/api/", handler)
	mux.Handle("/api", handler)
	mux.Handle("/", http.FileServer(http.Dir(*static)))
	server := http.Server{Addr: *addr, Handler: mux, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 15 * time.Second}
	log.Printf("Listening on %s", *addr)
	log.Fatal(server.ListenAndServe())
}
