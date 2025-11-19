package controllers

import (
    "encoding/json"
    "fmt"
    "net/http"
    "sync"
    "time"
)

type orderEvent struct {
    ID         uint    `json:"id"`
    Estado     string  `json:"estado"`
    Origen     string  `json:"origen"`
    Fecha      string  `json:"fecha"`
    IDMesa     uint    `json:"id_mesa"`
    Total      float64 `json:"total"`
    MetodoPago string  `json:"metodo_pago"`
    Comentario string  `json:"comentario"`
}

type sseMessage struct {
    Name  string
    Event orderEvent
}

var (
    orderClientsMu sync.Mutex
    orderClients   = map[chan sseMessage]bool{}
)

func subscribeOrders() (chan sseMessage, func()) {
    ch := make(chan sseMessage, 8)
    orderClientsMu.Lock()
    orderClients[ch] = true
    orderClientsMu.Unlock()
    cleanup := func() {
        orderClientsMu.Lock()
        delete(orderClients, ch)
        orderClientsMu.Unlock()
        close(ch)
    }
    return ch, cleanup
}

func broadcastEvent(name string, evt orderEvent) {
    orderClientsMu.Lock()
    defer orderClientsMu.Unlock()
    for ch := range orderClients {
        select {
        case ch <- sseMessage{Name: name, Event: evt}:
        default:
            // drop if slow client
        }
    }
}

func broadcastNewOrder(evt orderEvent) { broadcastEvent("nuevo-pedido", evt) }
func broadcastOrderState(evt orderEvent) { broadcastEvent("estado-pedido", evt) }

// SSEPedidos expone un stream SSE con eventos de nuevos pedidos
func SSEPedidos(w http.ResponseWriter, r *http.Request) {
    flusher, ok := w.(http.Flusher)
    if !ok {
        http.Error(w, "Streaming no soportado", http.StatusInternalServerError)
        return
    }
    w.Header().Set("Content-Type", "text/event-stream")
    w.Header().Set("Cache-Control", "no-cache")
    w.Header().Set("Connection", "keep-alive")

    ch, cleanup := subscribeOrders()
    defer cleanup()

    // Heartbeat para mantener la conexión viva
    ticker := time.NewTicker(25 * time.Second)
    defer ticker.Stop()

    // Enviar un ping inicial
    fmt.Fprintf(w, ":ok\n\n")
    flusher.Flush()

    notify := r.Context().Done()

    for {
        select {
        case <-notify:
            return
        case <-ticker.C:
            fmt.Fprintf(w, ":hb %d\n\n", time.Now().Unix())
            flusher.Flush()
        case msg := <-ch:
            data, _ := json.Marshal(msg.Event)
            fmt.Fprintf(w, "event: %s\n", msg.Name)
            fmt.Fprintf(w, "data: %s\n\n", data)
            flusher.Flush()
        }
    }
}
