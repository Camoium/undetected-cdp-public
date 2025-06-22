package cdp

import (
	"context"
	"encoding/json"
	"sync"
	"time"

	"github.com/uzzalhcse/undetected-cdp/internal/launcher"
	"github.com/uzzalhcse/undetected-cdp/internal/protocol"
)

type Browser struct {
	chrome    *launcher.Chrome
	conn      *protocol.Conn
	ctx       context.Context
	cancel    context.CancelFunc
	pages     []*Page
	mu        sync.Mutex
	proxyAuth *Proxy
}

type LaunchOptions struct {
	Headless    bool
	UserDataDir string
	Args        []string
	Timeout     time.Duration
	Proxy       *Proxy
}

type Proxy struct {
	Server   string
	Username string
	Password string
}

type Option func(*LaunchOptions)

func WithHeadless(headless bool) Option {
	return func(o *LaunchOptions) {
		o.Headless = headless
	}
}

func WithUserDataDir(dir string) Option {
	return func(o *LaunchOptions) {
		o.UserDataDir = dir
	}
}

func WithArgs(args ...string) Option {
	return func(o *LaunchOptions) {
		o.Args = append(o.Args, args...)
	}
}

func WithTimeout(d time.Duration) Option {
	return func(o *LaunchOptions) {
		o.Timeout = d
	}
}

func WithProxy(proxy Proxy) Option {
	return func(o *LaunchOptions) {
		o.Proxy = &proxy
	}
}

func Launch(opts ...Option) (*Browser, error) {
	cfg := &LaunchOptions{
		Headless: false,
		Timeout:  30 * time.Second,
	}
	for _, opt := range opts {
		opt(cfg)
	}

	ctx, cancel := context.WithCancel(context.Background())

	var proxy *launcher.Proxy
	if cfg.Proxy != nil {
		proxy = &launcher.Proxy{
			Server:   cfg.Proxy.Server,
			Username: cfg.Proxy.Username,
			Password: cfg.Proxy.Password,
		}
	}

	chrome, err := launcher.Launch(ctx, launcher.Options{
		Headless:    cfg.Headless,
		UserDataDir: cfg.UserDataDir,
		Args:        cfg.Args,
		Proxy:       proxy,
	})
	if err != nil {
		cancel()
		return nil, wrapError("launch", err)
	}

	conn, err := protocol.Dial(chrome.WebSocketURL())
	if err != nil {
		chrome.Close()
		cancel()
		return nil, wrapError("connect", err)
	}

	b := &Browser{
		chrome: chrome,
		conn:   conn,
		ctx:    ctx,
		cancel: cancel,
	}

	if cfg.Proxy != nil && cfg.Proxy.Username != "" {
		b.proxyAuth = cfg.Proxy
	}

	return b, nil
}

func (b *Browser) NewPage() (*Page, error) {
	result, err := b.conn.Call("Target.createTarget", map[string]interface{}{
		"url": "about:blank",
	})
	if err != nil {
		return nil, wrapError("new_page", err)
	}

	var target struct {
		TargetID string `json:"targetId"`
	}
	if err := json.Unmarshal(result, &target); err != nil {
		return nil, wrapError("new_page", err)
	}

	page, err := b.attachToTarget(target.TargetID)
	if err != nil {
		return nil, err
	}

	b.mu.Lock()
	b.pages = append(b.pages, page)
	b.mu.Unlock()

	return page, nil
}

func (b *Browser) attachToTarget(targetID string) (*Page, error) {
	result, err := b.conn.Call("Target.attachToTarget", map[string]interface{}{
		"targetId": targetID,
		"flatten":  true,
	})
	if err != nil {
		return nil, wrapError("attach", err)
	}

	var session struct {
		SessionID string `json:"sessionId"`
	}
	if err := json.Unmarshal(result, &session); err != nil {
		return nil, wrapError("attach", err)
	}

	page := &Page{
		browser:   b,
		targetID:  targetID,
		sessionID: session.SessionID,
		timeout:   30 * time.Second,
	}

	if err := page.enable(); err != nil {
		return nil, err
	}

	if b.proxyAuth != nil {
		if err := page.setupProxyAuth(b.proxyAuth.Username, b.proxyAuth.Password); err != nil {
			return nil, err
		}
	}

	return page, nil
}

func (b *Browser) Close() error {
	b.mu.Lock()
	pages := b.pages
	b.pages = nil
	b.mu.Unlock()

	for _, p := range pages {
		p.Close()
	}

	if b.conn != nil {
		b.conn.Call("Browser.close", nil)
		b.conn.Close()
	}

	b.cancel()

	if b.chrome != nil {
		b.chrome.Close()
	}

	return nil
}

func (b *Browser) Context() context.Context {
	return b.ctx
}
