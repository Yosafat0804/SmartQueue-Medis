package main

import (
	"log"
	"net/http"
	"github.com/gorilla/websocket"
)

var (
	hub      = NewHub()
	upgrader = websocket.Upgrader{CheckOrigin: func(r *http.Request) bool { return true }}
)

// Handler untuk koneksi websocket
func serveWs(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("Upgrade:", err)
		return
	}
	client := &Client{hub: hub, conn: conn, send: make(chan []byte, 256)}
	hub.register <- client
	go client.writePump()
	go client.readPump()
}

func main() {
	go hub.Run()
	http.Handle("/", http.FileServer(http.Dir("./public")))
	http.HandleFunc("/ws", serveWs)

	log.Println("Server SmartQueue aktif di http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}