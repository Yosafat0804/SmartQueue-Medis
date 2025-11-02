package main

import (
	"encoding/json"
	"fmt"
)

// Hub mengatur komunikasi antara semua client
type Hub struct {
	clients    map[*Client]bool
	register   chan *Client
	unregister chan *Client
	broadcast  chan []byte
	queue      *Queue
}

func NewHub() *Hub {
	return &Hub{
		clients:    make(map[*Client]bool),
		register:   make(chan *Client),
		unregister: make(chan *Client),
		broadcast:  make(chan []byte),
		queue:      NewQueue(),
	}
}

func (h *Hub) Run() {
	for {
		select {
		case c := <-h.register:
			h.clients[c] = true
			h.sendStatusTo(c)
			fmt.Println("Client tersambung")

		case c := <-h.unregister:
			delete(h.clients, c)
			close(c.send)
			fmt.Println("Client terputus")

		case msg := <-h.broadcast:
			for c := range h.clients {
				select {
				case c.send <- msg:
				default:
					close(c.send)
					delete(h.clients, c)
				}
			}
		}
	}
}

// Tangani pesan dari client
func (h *Hub) HandleMessage(c *Client, msg []byte) {
	var data map[string]string
	if err := json.Unmarshal(msg, &data); err != nil {
		return
	}

	switch data["type"] {
	case "ambil":
		num := h.queue.Add()
		resp, _ := json.Marshal(map[string]any{"type": "nomor_anda", "nomor": num})
		c.send <- resp
		h.updateAll()

	case "panggil":
		h.queue.Next()
		h.updateAll()
	}
}

// Kirim status antrian ke semua client
func (h *Hub) updateAll() {
	resp, _ := json.Marshal(map[string]any{
		"type":   "display",
		"sedang": h.queue.NowServing(),
		"total":  h.queue.Length(),
	})
	h.broadcast <- resp
}

// Kirim status awal ke satu client
func (h *Hub) sendStatusTo(c *Client) {
	resp, _ := json.Marshal(map[string]any{
		"type":   "display",
		"sedang": h.queue.NowServing(),
		"total":  h.queue.Length(),
	})
	c.send <- resp
}
