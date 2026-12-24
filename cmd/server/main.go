package main

import (
	"log"
	"net/http"
	"os"

	"gulam-chor/m/internal/ws"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

func main() {
	hub := ws.NewHub()

	http.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			log.Printf("upgrade error: %v", err)
			return
		}

		client := &ws.Client{
			ID:   hub.NewClientID(),
			Hub:  hub,
			Conn: conn,
			Send: make(chan []byte, 64),
		}

		go client.WritePump()
		client.SendJSON(ws.WelcomeMessage{Type: "WELCOME", PlayerID: client.ID})
		client.ReadPump()
	})

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "web/index.html")
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("Gulam Chor server listening on http://localhost:%s", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
