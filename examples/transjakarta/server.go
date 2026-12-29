package main

import (
	"entropy/internal/transit"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
)

func main() {
	mux := transit.Handler(".entropy/transit")
	port := 18080
	if p, e := strconv.Atoi(os.Getenv("PORT")); e == nil && p > 0 && p < 65536 {
		port = p
	}
	fmt.Printf("TransJakarta example API on http://127.0.0.1:%d\n", port)
	if err := http.ListenAndServe("127.0.0.1:"+strconv.Itoa(port), http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("%s %s", r.Method, r.URL.Path)
		mux.ServeHTTP(w, r)
	})); err != nil {
		panic(err)
	}
}
