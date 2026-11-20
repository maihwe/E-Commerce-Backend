package handlers

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"e-commerce-backend/services"
	"e-commerce-backend/storage"

	"github.com/gorilla/websocket"
)

func TestChatErrorNoticesShareTheConnectionWriter(t *testing.T) {
	fixture := newWebhookFixture(t)
	hub := services.NewHub()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /orders/{id}/chat", OrderChatHandler(fixture.pool, hub, nil))
	server := httptest.NewServer(mux)
	defer server.Close()
	recorder := httptest.NewRecorder()
	if err := StartSession(recorder, fixture.buyer.ID); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { storage.DeleteSessionsForUser(fixture.buyer.ID) })
	cookie := recorder.Result().Cookies()[0]
	connection, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(server.URL, "http")+"/orders/"+strconv.Itoa(fixture.order.ID)+"/chat", http.Header{"Cookie": {cookie.String()}})
	if err != nil {
		t.Fatal(err)
	}
	defer connection.Close()
	connection.SetReadDeadline(time.Now().Add(5 * time.Second))
	done := make(chan struct{})
	go func() {
		defer close(done)
		for i := 0; i < 100; i++ {
			hub.BroadcastOrderStatus(fixture.order.ID, "pending", "Still waiting")
		}
	}()
	for i := 0; i < 10; i++ {
		if err := connection.WriteMessage(websocket.TextMessage, []byte("{")); err != nil {
			t.Fatal(err)
		}
	}
	for {
		var message struct {
			Type    string `json:"type"`
			Message string `json:"message"`
		}
		if err := connection.ReadJSON(&message); err != nil {
			t.Fatal(err)
		}
		if message.Type == "error" {
			if message.Message != "That message could not be read" {
				t.Fatal(message.Message)
			}
			break
		}
		// Keep draining broadcasts while the read loop queues an error.
		// A full broadcast queue may drop an early notice for a slow client.
		if err := connection.WriteMessage(websocket.TextMessage, []byte("{")); err != nil {
			t.Fatal(err)
		}
	}
	<-done
}
