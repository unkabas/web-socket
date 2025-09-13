package main

import (
	"log"
	"net/http"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	//return r.Header.Get("Origin") == "https://yourdomain.com"
	CheckOrigin: func(r *http.Request) bool { return true },
}

func wsHandler(w http.ResponseWriter, r *http.Request) {

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("Ошибка при обновлении до WebSocket:", err)
		return
	}
	defer conn.Close()

	log.Println("Клиент успешно подключен")

	for {

		messageType, p, err := conn.ReadMessage()
		if err != nil {
			log.Println("Ошибка при чтении сообщения:", err)
			return
		}

		log.Printf("Получено от клиента: %s", string(p))

		// Эхо: отправляем сообщение обратно клиенту
		if err := conn.WriteMessage(messageType, p); err != nil {
			log.Println("Ошибка при отправке сообщения:", err)
			return
		}
	}
}
func main() {
	http.HandleFunc("/ws", wsHandler)
	log.Println("WebSocket сервер запущен на :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
