package binance

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"net"
	"os"
	"strconv"
	"strings"
	"time"

	"coinwatch/backend/internal/model"

	"github.com/gorilla/websocket"
	"golang.org/x/net/proxy"
)

const wsBaseURL = "wss://data-stream.binance.vision/stream?streams="

// Client connects to Binance combined stream and pushes PriceUpdates to ingestChan
type Client struct {
	ingestChan chan<- model.PriceUpdate
}

func New(ingestChan chan<- model.PriceUpdate) *Client {
	return &Client{ingestChan: ingestChan}
}

// Run connects to Binance WS and reconnects on error. Blocks until ctx is cancelled.
func (c *Client) Run(ctx context.Context) {
	for {
		if err := c.connect(ctx); err != nil {
			if ctx.Err() != nil {
				return
			}
			log.Printf("[binance] connection error: %v — reconnecting in 5s", err)
			select {
			case <-ctx.Done():
				return
			case <-time.After(5 * time.Second):
			}
		}
	}
}

func (c *Client) connect(ctx context.Context) error {
	streams := make([]string, len(model.Symbols))
	for i, s := range model.Symbols {
		streams[i] = strings.ToLower(s) + "@ticker"
	}
	url := wsBaseURL + strings.Join(streams, "/")

	dialer := websocket.Dialer{
		HandshakeTimeout: 15 * time.Second,
		// Force TLS 1.2 / HTTP1.1 — some proxies drop HTTP/2 ALPN negotiation
		TLSClientConfig: &tls.Config{
			NextProtos: []string{"http/1.1"},
		},
	}

	// If ALL_PROXY / all_proxy is set (SOCKS5), use it for the WS dialer.
	// gorilla/websocket doesn't read proxy env vars on its own.
	if socksAddr := getSocksAddr(); socksAddr != "" {
		if d, err := proxy.SOCKS5("tcp", socksAddr, nil, proxy.Direct); err == nil {
			dialer.NetDial = func(network, addr string) (net.Conn, error) {
				return d.Dial(network, addr)
			}
		}
	}

	conn, _, err := dialer.DialContext(ctx, url, nil)
	if err != nil {
		return fmt.Errorf("dial: %w", err)
	}
	defer conn.Close()
	log.Println("[binance] connected to stream")

	// Ping keepalive
	go func() {
		ticker := time.NewTicker(20 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if err := conn.WriteMessage(websocket.PingMessage, nil); err != nil {
					return
				}
			}
		}
	}()

	for {
		select {
		case <-ctx.Done():
			return nil
		default:
		}

		// Set a read deadline so we can detect stalled connections
		conn.SetReadDeadline(time.Now().Add(30 * time.Second))
		msgType, raw, err := conn.ReadMessage()
		if err != nil {
			return fmt.Errorf("read: %w", err)
		}
		conn.SetReadDeadline(time.Time{})
		if msgType != 1 {
			continue
		}

		var msg struct {
			Stream string          `json:"stream"`
			Data   json.RawMessage `json:"data"`
		}
		if err := json.Unmarshal(raw, &msg); err != nil {
			continue
		}

		var data map[string]json.RawMessage
		if err := json.Unmarshal(msg.Data, &data); err != nil {
			continue
		}

		symbol := jsonString(data["s"])
		if symbol == "" {
			continue
		}
		price := jsonFloat(data["c"])
		if price == 0 {
			continue
		}
		update := model.PriceUpdate{
			Symbol:    symbol,
			Price:     math.Round(price*1e8) / 1e8,
			Change24h: math.Round(jsonFloat(data["P"])*1e4) / 1e4,
			High24h:   jsonFloat(data["h"]),
			Low24h:    jsonFloat(data["l"]),
			Volume:    jsonFloat(data["v"]),
			UpdatedAt: time.UnixMilli(jsonInt64(data["E"])),
		}

		select {
		case c.ingestChan <- update:
		default:
			// ingestChan full — drop rather than block
		}
	}
}

func getSocksAddr() string {
	for _, key := range []string{"ALL_PROXY", "all_proxy"} {
		v := os.Getenv(key)
		if v == "" {
			continue
		}
		v = strings.TrimPrefix(v, "socks5://")
		v = strings.TrimPrefix(v, "socks5h://")
		return v
	}
	return ""
}

func jsonString(raw json.RawMessage) string {
	if raw == nil {
		return ""
	}
	var s string
	json.Unmarshal(raw, &s)
	return s
}

func jsonFloat(raw json.RawMessage) float64 {
	if raw == nil {
		return 0
	}
	// Try number first
	var f float64
	if err := json.Unmarshal(raw, &f); err == nil {
		return f
	}
	// Fall back to quoted string (Binance sends prices as strings)
	var s string
	if err := json.Unmarshal(raw, &s); err == nil {
		f, _ = strconv.ParseFloat(s, 64)
		return f
	}
	return 0
}

func jsonInt64(raw json.RawMessage) int64 {
	if raw == nil {
		return 0
	}
	var i int64
	json.Unmarshal(raw, &i)
	return i
}
