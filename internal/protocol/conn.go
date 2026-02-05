package protocol

import (
	"encoding/json"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gorilla/websocket"
)

type Conn struct {
	ws         *websocket.Conn
	msgID      atomic.Int64
	pending    map[int64]chan *Response
	listeners  map[string][]func(json.RawMessage)
	mu         sync.RWMutex
	listenerMu sync.RWMutex
	writeMu    sync.Mutex // protects concurrent websocket writes
	done       chan struct{}
	closeOnce  sync.Once
}

type Request struct {
	ID     int64       `json:"id"`
	Method string      `json:"method"`
	Params interface{} `json:"params,omitempty"`
}

type Response struct {
	ID     int64           `json:"id"`
	Result json.RawMessage `json:"result,omitempty"`
	Error  *RPCError       `json:"error,omitempty"`
}

type RPCError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func (e *RPCError) Error() string {
	return e.Message
}

type Event struct {
	Method string          `json:"method"`
	Params json.RawMessage `json:"params,omitempty"`
}

func Dial(url string) (*Conn, error) {
	ws, _, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		return nil, err
	}

	c := &Conn{
		ws:        ws,
		pending:   make(map[int64]chan *Response),
		listeners: make(map[string][]func(json.RawMessage)),
		done:      make(chan struct{}),
	}

	go c.readLoop()
	return c, nil
}

func (c *Conn) readLoop() {
	for {
		_, data, err := c.ws.ReadMessage()
		if err != nil {
			c.close()
			return
		}

		var msg struct {
			ID     int64           `json:"id"`
			Method string          `json:"method"`
			Params json.RawMessage `json:"params"`
			Result json.RawMessage `json:"result"`
			Error  *RPCError       `json:"error"`
		}

		if err := json.Unmarshal(data, &msg); err != nil {
			continue
		}

		if msg.Method != "" {
			c.listenerMu.RLock()
			handlers := c.listeners[msg.Method]
			c.listenerMu.RUnlock()

			for _, h := range handlers {
				go h(msg.Params)
			}
			continue
		}

		if msg.ID > 0 {
			c.mu.RLock()
			ch, ok := c.pending[msg.ID]
			c.mu.RUnlock()

			if ok {
				ch <- &Response{
					ID:     msg.ID,
					Result: msg.Result,
					Error:  msg.Error,
				}
			}
		}
	}
}

func (c *Conn) Call(method string, params interface{}) (json.RawMessage, error) {
	return c.callInternal(method, "", params)
}

func (c *Conn) CallWithSession(method, sessionID string, params interface{}) (json.RawMessage, error) {
	return c.callInternal(method, sessionID, params)
}

func (c *Conn) callInternal(method, sessionID string, params interface{}) (json.RawMessage, error) {
	id := c.msgID.Add(1)

	req := make(map[string]interface{})
	req["id"] = id
	req["method"] = method
	if params != nil {
		req["params"] = params
	}
	if sessionID != "" {
		req["sessionId"] = sessionID
	}

	data, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}

	ch := make(chan *Response, 1)
	c.mu.Lock()
	c.pending[id] = ch
	c.mu.Unlock()

	defer func() {
		c.mu.Lock()
		delete(c.pending, id)
		c.mu.Unlock()
	}()

	c.writeMu.Lock()
	err = c.ws.WriteMessage(websocket.TextMessage, data)
	c.writeMu.Unlock()
	if err != nil {
		return nil, err
	}

	select {
	case resp := <-ch:
		if resp.Error != nil {
			return nil, resp.Error
		}
		return resp.Result, nil
	case <-c.done:
		return nil, websocket.ErrCloseSent
	case <-time.After(60 * time.Second):
		return nil, fmt.Errorf("CDP call timeout: %s", method)
	}
}

func (c *Conn) On(method string, handler func(json.RawMessage)) {
	c.listenerMu.Lock()
	c.listeners[method] = append(c.listeners[method], handler)
	c.listenerMu.Unlock()
}

func (c *Conn) OnOnce(method string, handler func(json.RawMessage)) func() {
	var called bool
	var mu sync.Mutex

	wrapper := func(params json.RawMessage) {
		mu.Lock()
		if called {
			mu.Unlock()
			return
		}
		called = true
		mu.Unlock()
		handler(params)
	}

	c.listenerMu.Lock()
	c.listeners[method] = append(c.listeners[method], wrapper)
	c.listenerMu.Unlock()

	return func() {
		mu.Lock()
		called = true
		mu.Unlock()
	}
}

func (c *Conn) close() {
	c.closeOnce.Do(func() {
		close(c.done)
		c.ws.Close()
	})
}

func (c *Conn) Close() error {
	c.close()
	return nil
}
