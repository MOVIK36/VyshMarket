package main

import (
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
)

func proxy(address string) http.Handler {
	target, err := url.Parse(address)
	if err != nil {
		log.Fatal(err)
	}
	return httputil.NewSingleHostReverseProxy(target)
}

func main() {
	orders := proxy(os.Getenv("ORDERS_URL"))
	payments := proxy(os.Getenv("PAYMENTS_URL"))
	mux := http.NewServeMux()
	mux.Handle("/orders", orders)
	mux.Handle("/orders/", orders)
	mux.Handle("/accounts", payments)
	mux.Handle("/accounts/", payments)
	log.Fatal(http.ListenAndServe(":8080", mux))
}
