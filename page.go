package cdp

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"os"
	"strings"
	"time"
)

type Page struct {
	browser   *Browser
	targetID  string
	sessionID string
	timeout   time.Duration
	url       string
}

func (p *Page) callSession(method string, params map[string]interface{}) (json.RawMessage, error) {
	return p.browser.conn.CallWithSession(method, p.sessionID, params)
}

func (p *Page) enable() error {
	domains := []string{"Page", "Runtime", "DOM"}
	for _, d := range domains {
		if _, err := p.callSession(d+".enable", nil); err != nil {
			return wrapError("enable_"+strings.ToLower(d), err)
		}
	}

	// Apply timezone emulation via CDP if configured
	if p.browser.timezone != "" {
		if _, err := p.callSession("Emulation.setTimezoneOverride", map[string]interface{}{
			"timezoneId": p.browser.timezone,
		}); err != nil {
			// Non-fatal: timezone might already be set by browser
			_ = err
		}
	}

	// Apply geolocation emulation via CDP if configured
	if p.browser.geolocation != nil {
		accuracy := p.browser.geolocation.Accuracy
		if accuracy == 0 {
			accuracy = 10 // Default accuracy in meters
		}
		if _, err := p.callSession("Emulation.setGeolocationOverride", map[string]interface{}{
			"latitude":  p.browser.geolocation.Latitude,
			"longitude": p.browser.geolocation.Longitude,
			"accuracy":  accuracy,
		}); err != nil {
			// Non-fatal: geolocation might already be set by browser
			_ = err
		}
	}

	return nil
}

func (p *Page) setupProxyAuth(username, password string) error {
	_, err := p.callSession("Fetch.enable", map[string]interface{}{
		"handleAuthRequests": true,
	})
	if err != nil {
		return wrapError("fetch_enable", err)
	}

	p.browser.conn.On("Fetch.authRequired", func(params json.RawMessage) {
		var event struct {
			RequestID string `json:"requestId"`
		}
		if err := json.Unmarshal(params, &event); err != nil {
			return
		}

		p.callSession("Fetch.continueWithAuth", map[string]interface{}{
			"requestId": event.RequestID,
			"authChallengeResponse": map[string]interface{}{
				"response": "ProvideCredentials",
				"username": username,
				"password": password,
			},
		})
	})

	p.browser.conn.On("Fetch.requestPaused", func(params json.RawMessage) {
		var event struct {
			RequestID string `json:"requestId"`
		}
		if err := json.Unmarshal(params, &event); err != nil {
			return
		}
		_, err2 := p.callSession("Fetch.continueRequest", map[string]interface{}{
			"requestId": event.RequestID,
		})
		if err2 != nil {
			return
		}
	})

	return nil
}

func (p *Page) Navigate(url string) error {
	ctx, cancel := context.WithTimeout(p.browser.ctx, p.timeout)
	defer cancel()

	loadCh := make(chan struct{}, 1)

	var unsubscribe func()
	unsubscribe = p.browser.conn.OnOnce("Page.loadEventFired", func(_ json.RawMessage) {
		select {
		case loadCh <- struct{}{}:
		default:
		}
	})
	defer unsubscribe()

	_, err := p.callSession("Page.navigate", map[string]interface{}{
		"url": url,
	})
	if err != nil {
		return wrapErrorWithURL("navigate", url, err)
	}

	select {
	case <-loadCh:
		p.url = url
		return nil
	case <-ctx.Done():
		return wrapErrorWithURL("navigate", url, ErrTimeout)
	}
}

func (p *Page) WaitForSelector(selector string) error {
	ctx, cancel := context.WithTimeout(p.browser.ctx, p.timeout)
	defer cancel()

	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return wrapErrorWithDetails("wait_for_selector", ErrTimeout, selector)
		case <-ticker.C:
			el, err := p.querySelector(selector)
			if err == nil && el != nil {
				return nil
			}
		}
	}
}

func (p *Page) Element(selector string) (*Element, error) {
	node, err := p.querySelector(selector)
	if err != nil {
		return nil, err
	}
	if node == nil {
		return nil, wrapErrorWithDetails("element", ErrElementNotFound, selector)
	}

	return &Element{
		page:     p,
		selector: selector,
		nodeID:   node.NodeID,
		objectID: node.ObjectID,
	}, nil
}

func (p *Page) Click(selector string) error {
	el, err := p.Element(selector)
	if err != nil {
		return err
	}
	return el.Click()
}

func (p *Page) Screenshot(path string) error {
	result, err := p.callSession("Page.captureScreenshot", map[string]interface{}{
		"format": "png",
	})
	if err != nil {
		return wrapError("screenshot", err)
	}

	var resp struct {
		Data string `json:"data"`
	}
	if err := json.Unmarshal(result, &resp); err != nil {
		return wrapError("screenshot", err)
	}

	data, err := base64.StdEncoding.DecodeString(resp.Data)
	if err != nil {
		return wrapError("screenshot", err)
	}

	return os.WriteFile(path, data, 0644)
}

func (p *Page) Close() error {
	_, err := p.browser.conn.Call("Target.closeTarget", map[string]interface{}{
		"targetId": p.targetID,
	})
	return err
}

func (p *Page) SetTimeout(d time.Duration) {
	p.timeout = d
}

func (p *Page) URL() string {
	return p.url
}

func (p *Page) Evaluate(expression string) (interface{}, error) {
	result, err := p.callSession("Runtime.evaluate", map[string]interface{}{
		"expression":    expression,
		"returnByValue": true,
		"awaitPromise":  true,
	})
	if err != nil {
		return nil, wrapError("evaluate", err)
	}

	var resp struct {
		Result struct {
			Type  string      `json:"type"`
			Value interface{} `json:"value"`
		} `json:"result"`
		ExceptionDetails *struct {
			Text string `json:"text"`
		} `json:"exceptionDetails"`
	}
	if err := json.Unmarshal(result, &resp); err != nil {
		return nil, wrapError("evaluate", err)
	}

	if resp.ExceptionDetails != nil {
		return nil, wrapErrorWithDetails("evaluate", ErrJSException, resp.ExceptionDetails.Text)
	}

	return resp.Result.Value, nil
}

type nodeInfo struct {
	NodeID   int64
	ObjectID string
}

// ---- Cookie and Storage Methods ----

// Cookie represents a browser cookie.
type Cookie struct {
	Name     string  `json:"name"`
	Value    string  `json:"value"`
	Domain   string  `json:"domain"`
	Path     string  `json:"path"`
	Expires  float64 `json:"expires,omitempty"` // Unix timestamp
	Size     int     `json:"size,omitempty"`
	HTTPOnly bool    `json:"httpOnly"`
	Secure   bool    `json:"secure"`
	Session  bool    `json:"session"`
	SameSite string  `json:"sameSite,omitempty"` // "Strict", "Lax", "None"
	Priority string  `json:"priority,omitempty"`
}

// BrowserState holds exportable browser state (cookies + localStorage).
// This can be serialized to JSON and stored in any database/storage.
type BrowserState struct {
	// Cookies from all domains
	Cookies []Cookie `json:"cookies"`

	// LocalStorage data keyed by origin (e.g., "https://example.com")
	LocalStorage map[string]map[string]string `json:"localStorage,omitempty"`

	// Metadata
	ExportedAt int64  `json:"exportedAt"` // Unix timestamp
	ProfileID  string `json:"profileId,omitempty"`
}

// GetCookies returns all cookies from the browser.
func (p *Page) GetCookies() ([]Cookie, error) {
	result, err := p.callSession("Network.getAllCookies", nil)
	if err != nil {
		return nil, wrapError("get_cookies", err)
	}

	var resp struct {
		Cookies []Cookie `json:"cookies"`
	}
	if err := json.Unmarshal(result, &resp); err != nil {
		return nil, wrapError("get_cookies", err)
	}

	return resp.Cookies, nil
}

// SetCookies sets cookies in the browser.
func (p *Page) SetCookies(cookies []Cookie) error {
	if len(cookies) == 0 {
		return nil
	}

	// Convert to the format expected by CDP
	cdpCookies := make([]map[string]interface{}, len(cookies))
	for i, c := range cookies {
		cookie := map[string]interface{}{
			"name":     c.Name,
			"value":    c.Value,
			"domain":   c.Domain,
			"path":     c.Path,
			"httpOnly": c.HTTPOnly,
			"secure":   c.Secure,
		}
		if c.Expires > 0 {
			cookie["expires"] = c.Expires
		}
		if c.SameSite != "" {
			cookie["sameSite"] = c.SameSite
		}
		cdpCookies[i] = cookie
	}

	_, err := p.callSession("Network.setCookies", map[string]interface{}{
		"cookies": cdpCookies,
	})
	if err != nil {
		return wrapError("set_cookies", err)
	}

	return nil
}

// ClearCookies removes all cookies from the browser.
func (p *Page) ClearCookies() error {
	_, err := p.callSession("Network.clearBrowserCookies", nil)
	if err != nil {
		return wrapError("clear_cookies", err)
	}
	return nil
}

// GetLocalStorage returns localStorage data for the current page's origin.
func (p *Page) GetLocalStorage() (map[string]string, error) {
	result, err := p.Evaluate(`
		(() => {
			const data = {};
			for (let i = 0; i < localStorage.length; i++) {
				const key = localStorage.key(i);
				data[key] = localStorage.getItem(key);
			}
			return data;
		})()
	`)
	if err != nil {
		return nil, wrapError("get_localStorage", err)
	}

	if result == nil {
		return map[string]string{}, nil
	}

	// Convert from interface{} to map[string]string
	data := make(map[string]string)
	if m, ok := result.(map[string]interface{}); ok {
		for k, v := range m {
			if s, ok := v.(string); ok {
				data[k] = s
			}
		}
	}

	return data, nil
}

// SetLocalStorage sets localStorage data for the current page's origin.
func (p *Page) SetLocalStorage(data map[string]string) error {
	if len(data) == 0 {
		return nil
	}

	// Convert to JSON for safe injection
	jsonData, err := json.Marshal(data)
	if err != nil {
		return wrapError("set_localStorage", err)
	}

	_, err = p.Evaluate(`
		(() => {
			const data = ` + string(jsonData) + `;
			for (const [key, value] of Object.entries(data)) {
				localStorage.setItem(key, value);
			}
			return true;
		})()
	`)
	if err != nil {
		return wrapError("set_localStorage", err)
	}

	return nil
}

// ClearLocalStorage removes all localStorage data for the current page's origin.
func (p *Page) ClearLocalStorage() error {
	_, err := p.Evaluate(`localStorage.clear()`)
	if err != nil {
		return wrapError("clear_localStorage", err)
	}
	return nil
}

// ExportState exports cookies and localStorage for persistence.
// The returned BrowserState can be serialized to JSON and stored anywhere.
//
// Note: localStorage is exported only for the current page's origin.
// To export localStorage for multiple origins, navigate to each and call GetLocalStorage().
func (p *Page) ExportState() (*BrowserState, error) {
	cookies, err := p.GetCookies()
	if err != nil {
		return nil, err
	}

	localStorage, err := p.GetLocalStorage()
	if err != nil {
		// Non-fatal: page might not have localStorage access
		localStorage = nil
	}

	state := &BrowserState{
		Cookies:    cookies,
		ExportedAt: time.Now().Unix(),
	}

	// Store localStorage by origin if we got any
	if len(localStorage) > 0 && p.url != "" {
		state.LocalStorage = map[string]map[string]string{
			getOrigin(p.url): localStorage,
		}
	}

	return state, nil
}

// ImportState imports previously exported cookies and localStorage.
// Cookies are set immediately. LocalStorage is set only if the current page
// matches one of the stored origins.
func (p *Page) ImportState(state *BrowserState) error {
	if state == nil {
		return nil
	}

	// Import cookies
	if err := p.SetCookies(state.Cookies); err != nil {
		return err
	}

	// Import localStorage for current origin if available
	if p.url != "" && state.LocalStorage != nil {
		origin := getOrigin(p.url)
		if data, ok := state.LocalStorage[origin]; ok {
			if err := p.SetLocalStorage(data); err != nil {
				return err
			}
		}
	}

	return nil
}

// getOrigin extracts the origin (scheme + host) from a URL.
func getOrigin(url string) string {
	// Simple extraction: find scheme + host
	if idx := strings.Index(url, "://"); idx != -1 {
		rest := url[idx+3:]
		if pathIdx := strings.Index(rest, "/"); pathIdx != -1 {
			return url[:idx+3+pathIdx]
		}
		return url
	}
	return url
}

func (p *Page) querySelector(selector string) (*nodeInfo, error) {
	docResult, err := p.callSession("DOM.getDocument", nil)
	if err != nil {
		return nil, wrapError("get_document", err)
	}

	var doc struct {
		Root struct {
			NodeID int64 `json:"nodeId"`
		} `json:"root"`
	}
	if err := json.Unmarshal(docResult, &doc); err != nil {
		return nil, wrapError("get_document", err)
	}

	result, err := p.callSession("DOM.querySelector", map[string]interface{}{
		"nodeId":   doc.Root.NodeID,
		"selector": selector,
	})
	if err != nil {
		return nil, wrapErrorWithDetails("query_selector", err, selector)
	}

	var node struct {
		NodeID int64 `json:"nodeId"`
	}
	if err := json.Unmarshal(result, &node); err != nil {
		return nil, wrapError("query_selector", err)
	}

	if node.NodeID == 0 {
		return nil, nil
	}

	objResult, err := p.callSession("DOM.resolveNode", map[string]interface{}{
		"nodeId": node.NodeID,
	})
	if err != nil {
		return nil, wrapError("resolve_node", err)
	}

	var obj struct {
		Object struct {
			ObjectID string `json:"objectId"`
		} `json:"object"`
	}
	if err := json.Unmarshal(objResult, &obj); err != nil {
		return nil, wrapError("resolve_node", err)
	}

	return &nodeInfo{
		NodeID:   node.NodeID,
		ObjectID: obj.Object.ObjectID,
	}, nil
}
