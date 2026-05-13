package main

import (
	"flag"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"

	"websocket-chat/internal/chat"

	"github.com/gorilla/websocket"
)

func main() {
	addr := flag.String("addr", ":8080", "http service address")
	allowedOrigin := flag.String("origin", "http://localhost:8080", "allowed websocket origin")
	flag.Parse()

	hub := chat.NewHub()
	go hub.Run()

	mux := http.NewServeMux()
	mux.Handle("/", http.FileServer(http.Dir("./web")))
	mux.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		upgrader := websocket.Upgrader{
			EnableCompression: true,
			CheckOrigin: func(r *http.Request) bool {
				return sameOrigin(r.Header.Get("Origin"), *allowedOrigin)
			},
		}

		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			http.Error(w, "websocket upgrade failed", http.StatusBadRequest)
			return
		}

		user := strings.TrimSpace(r.URL.Query().Get("user"))
		if user == "" {
			user = "guest"
		}
		hub.ServeClient(conn, user)
	})

	server := &http.Server{
		Addr:              *addr,
		Handler:           logging(mux),
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("chat server listening on %s", *addr)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}

func sameOrigin(origin, allowed string) bool {
	if origin == "" || allowed == "" {
		return false
	}
	ou, err := url.Parse(origin)
	if err != nil {
		return false
	}
	au, err := url.Parse(allowed)
	if err != nil {
		return false
	}
	return ou.Scheme == au.Scheme && ou.Host == au.Host
}

func logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("%s %s %s", r.Method, r.URL.Path, r.RemoteAddr)
		next.ServeHTTP(w, r)
	})
}
