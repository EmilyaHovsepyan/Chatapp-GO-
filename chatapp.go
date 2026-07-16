package main

import (
	_"fmt"
	"log"
	"sync"
	"net/http"
	"encoding/json"
	"github.com/gorilla/websocket"
)


var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request)bool{
		return true
	},
}


type Box struct {
	First bool `json:"first"`
	Text string `json:"text"`
	ID int `json:"id"`
}


type Client struct {
	First bool `json:"first"`
	conn *websocket.Conn
	id int
	send chan []byte
}

var clients = make(map[*Client]bool)
var nextID int = 0
var mu sync.Mutex


func ftest(w http.ResponseWriter, r *http.Request){

	conn, err := upgrader.Upgrade(w, r, nil)

	if err != nil {
		log.Println(err)
		return
	}
	
	nextID++
	client := &Client{
		conn: conn,
		id: nextID,
		send: make(chan []byte),
	}

	idgen := Box{
		First: true,
		ID: nextID,
	}

	data, err := json.Marshal(idgen)
	if err != nil {
		log.Println(err)
		return
	}

	client.conn.WriteMessage(websocket.TextMessage, data,)

	mu.Lock()
	clients[client] = true
	mu.Unlock()


	go client.readfromfront()
	client.sendtofront()

}

func (c *Client) readfromfront() {

	defer func(){
		mu.Lock()
		delete(clients, c)
		mu.Unlock()
		c.conn.Close()
	}()


	for {
		_, msg, err := c.conn.ReadMessage()

		log.Printf("%d sent %s", c.id, msg)
		if err != nil {
			break
		}
		msggen := Box{
					First: false,
					ID: c.id,
					Text: string(msg),
		}
		data, _ := json.Marshal(msggen)
		mu.Lock()
		for client := range clients{
			client.send <- data
		}
		mu.Unlock()
	}
}

func (c *Client) sendtofront(){
	for {
		msg := <-c.send

		err := c.conn.WriteMessage(websocket.TextMessage, msg)

		if err != nil {
			return
		}
	}
}


func home(w http.ResponseWriter, r *http.Request) {

	http.ServeFile(w, r, "ws.html")

}

func main(){
	http.HandleFunc("/test", ftest)


	http.HandleFunc("/pus", home)
	http.ListenAndServe(":8080", nil)
}