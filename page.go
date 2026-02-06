package cdp

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"os"
	"strings"
	"sync"
	"time"
)

type Page struct {
	browser      *Browser
	targetID     string
	sessionID    string
	timeout      time.Duration
	url          string
	cleanupFuncs []func() // functions to call on Close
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

	unsubscribe1 := p.browser.conn.On("Fetch.authRequired", func(params json.RawMessage) {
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

	unsubscribe2 := p.browser.conn.On("Fetch.requestPaused", func(params json.RawMessage) {
		var event struct {
			RequestID string `json:"requestId"`
		}
		if err := json.Unmarshal(params, &event); err != nil {
			return
		}
		p.callSession("Fetch.continueRequest", map[string]interface{}{
			"requestId": event.RequestID,
		})
	})

	p.cleanupFuncs = append(p.cleanupFuncs, unsubscribe1, unsubscribe2)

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

// Elements returns all elements matching the CSS selector.
func (p *Page) Elements(selector string) ([]*Element, error) {
	nodes, err := p.querySelectorAll(selector)
	if err != nil {
		return nil, err
	}

	elements := make([]*Element, len(nodes))
	for i, node := range nodes {
		elements[i] = &Element{
			page:     p,
			selector: selector,
			nodeID:   node.NodeID,
			objectID: node.ObjectID,
		}
	}

	return elements, nil
}

func (p *Page) Click(selector string) error {
	el, err := p.Element(selector)
	if err != nil {
		return err
	}
	return el.Click()
}

// Type types text into the element matching the selector.
func (p *Page) Type(selector, text string) error {
	el, err := p.Element(selector)
	if err != nil {
		return err
	}
	return el.Type(text)
}

// Fill clears and types text into the element matching the selector.
func (p *Page) Fill(selector, text string) error {
	el, err := p.Element(selector)
	if err != nil {
		return err
	}
	return el.Fill(text)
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

// PDFOptions configures PDF export settings.
type PDFOptions struct {
	Landscape           bool    // Paper orientation
	DisplayHeaderFooter bool    // Display header and footer
	PrintBackground     bool    // Print background graphics
	Scale               float64 // Scale of the webpage rendering (default: 1)
	PaperWidth          float64 // Paper width in inches (default: 8.5)
	PaperHeight         float64 // Paper height in inches (default: 11)
	MarginTop           float64 // Top margin in inches
	MarginBottom        float64 // Bottom margin in inches
	MarginLeft          float64 // Left margin in inches
	MarginRight         float64 // Right margin in inches
	PageRanges          string  // Paper ranges to print, e.g., '1-5, 8, 11-13'
}

// PDF exports the page as a PDF file.
func (p *Page) PDF(path string) error {
	return p.PDFWithOptions(path, PDFOptions{})
}

// PDFWithOptions exports the page as a PDF file with custom options.
func (p *Page) PDFWithOptions(path string, opts PDFOptions) error {
	params := map[string]interface{}{
		"printBackground": opts.PrintBackground,
	}

	if opts.Landscape {
		params["landscape"] = true
	}
	if opts.DisplayHeaderFooter {
		params["displayHeaderFooter"] = true
	}
	if opts.Scale > 0 {
		params["scale"] = opts.Scale
	}
	if opts.PaperWidth > 0 {
		params["paperWidth"] = opts.PaperWidth
	}
	if opts.PaperHeight > 0 {
		params["paperHeight"] = opts.PaperHeight
	}
	if opts.MarginTop > 0 {
		params["marginTop"] = opts.MarginTop
	}
	if opts.MarginBottom > 0 {
		params["marginBottom"] = opts.MarginBottom
	}
	if opts.MarginLeft > 0 {
		params["marginLeft"] = opts.MarginLeft
	}
	if opts.MarginRight > 0 {
		params["marginRight"] = opts.MarginRight
	}
	if opts.PageRanges != "" {
		params["pageRanges"] = opts.PageRanges
	}

	result, err := p.callSession("Page.printToPDF", params)
	if err != nil {
		return wrapError("pdf", err)
	}

	var resp struct {
		Data string `json:"data"`
	}
	if err := json.Unmarshal(result, &resp); err != nil {
		return wrapError("pdf", err)
	}

	data, err := base64.StdEncoding.DecodeString(resp.Data)
	if err != nil {
		return wrapError("pdf", err)
	}

	return os.WriteFile(path, data, 0644)
}

func (p *Page) Close() error {
	// Cleanup event handlers
	for _, cleanup := range p.cleanupFuncs {
		cleanup()
	}
	p.cleanupFuncs = nil

	// Remove from browser's page list
	p.browser.mu.Lock()
	for i, page := range p.browser.pages {
		if page == p {
			p.browser.pages = append(p.browser.pages[:i], p.browser.pages[i+1:]...)
			break
		}
	}
	p.browser.mu.Unlock()

	_, err := p.browser.conn.Call("Target.closeTarget", map[string]interface{}{
		"targetId": p.targetID,
	})
	return err
}

func (p *Page) SetTimeout(d time.Duration) {
	p.timeout = d
}

// SetViewport sets the browser viewport size.
func (p *Page) SetViewport(width, height int) error {
	_, err := p.callSession("Emulation.setDeviceMetricsOverride", map[string]interface{}{
		"width":             width,
		"height":            height,
		"deviceScaleFactor": 1,
		"mobile":            false,
	})
	if err != nil {
		return wrapError("set_viewport", err)
	}
	return nil
}

func (p *Page) URL() string {
	return p.url
}

// GoBack navigates back in the browser history.
// Returns nil immediately if there's no history to go back to.
func (p *Page) GoBack() error {
	// Get navigation history
	result, err := p.callSession("Page.getNavigationHistory", nil)
	if err != nil {
		return wrapError("go_back", err)
	}

	var history struct {
		CurrentIndex int `json:"currentIndex"`
		Entries      []struct {
			ID int `json:"id"`
		} `json:"entries"`
	}
	if err := json.Unmarshal(result, &history); err != nil {
		return wrapError("go_back", err)
	}

	// No history to go back to
	if history.CurrentIndex == 0 {
		return nil
	}

	// Get the previous entry
	prevEntry := history.Entries[history.CurrentIndex-1]

	ctx, cancel := context.WithTimeout(p.browser.ctx, p.timeout)
	defer cancel()

	// Listen for multiple possible navigation completion events
	loadCh := make(chan struct{}, 1)
	signal := func(_ json.RawMessage) {
		select {
		case loadCh <- struct{}{}:
		default:
		}
	}

	unsub1 := p.browser.conn.OnOnce("Page.loadEventFired", signal)
	unsub2 := p.browser.conn.OnOnce("Page.frameStoppedLoading", signal)
	unsub3 := p.browser.conn.OnOnce("Page.navigatedWithinDocument", signal)
	defer func() {
		unsub1()
		unsub2()
		unsub3()
	}()

	_, err = p.callSession("Page.navigateToHistoryEntry", map[string]interface{}{
		"entryId": prevEntry.ID,
	})
	if err != nil {
		return wrapError("go_back", err)
	}

	select {
	case <-loadCh:
		return nil
	case <-ctx.Done():
		return wrapError("go_back", ErrTimeout)
	}
}

// GoForward navigates forward in the browser history.
// Returns nil immediately if there's no history to go forward to.
func (p *Page) GoForward() error {
	// Get navigation history
	result, err := p.callSession("Page.getNavigationHistory", nil)
	if err != nil {
		return wrapError("go_forward", err)
	}

	var history struct {
		CurrentIndex int `json:"currentIndex"`
		Entries      []struct {
			ID int `json:"id"`
		} `json:"entries"`
	}
	if err := json.Unmarshal(result, &history); err != nil {
		return wrapError("go_forward", err)
	}

	// No history to go forward to
	if history.CurrentIndex >= len(history.Entries)-1 {
		return nil
	}

	// Get the next entry
	nextEntry := history.Entries[history.CurrentIndex+1]

	ctx, cancel := context.WithTimeout(p.browser.ctx, p.timeout)
	defer cancel()

	// Listen for multiple possible navigation completion events
	loadCh := make(chan struct{}, 1)
	signal := func(_ json.RawMessage) {
		select {
		case loadCh <- struct{}{}:
		default:
		}
	}

	unsub1 := p.browser.conn.OnOnce("Page.loadEventFired", signal)
	unsub2 := p.browser.conn.OnOnce("Page.frameStoppedLoading", signal)
	unsub3 := p.browser.conn.OnOnce("Page.navigatedWithinDocument", signal)
	defer func() {
		unsub1()
		unsub2()
		unsub3()
	}()

	_, err = p.callSession("Page.navigateToHistoryEntry", map[string]interface{}{
		"entryId": nextEntry.ID,
	})
	if err != nil {
		return wrapError("go_forward", err)
	}

	select {
	case <-loadCh:
		return nil
	case <-ctx.Done():
		return wrapError("go_forward", ErrTimeout)
	}
}

// Reload reloads the current page.
func (p *Page) Reload() error {
	ctx, cancel := context.WithTimeout(p.browser.ctx, p.timeout)
	defer cancel()

	loadCh := make(chan struct{}, 1)
	unsubscribe := p.browser.conn.OnOnce("Page.loadEventFired", func(_ json.RawMessage) {
		select {
		case loadCh <- struct{}{}:
		default:
		}
	})
	defer unsubscribe()

	_, err := p.callSession("Page.reload", nil)
	if err != nil {
		return wrapError("reload", err)
	}

	select {
	case <-loadCh:
		return nil
	case <-ctx.Done():
		return wrapError("reload", ErrTimeout)
	}
}

// Title returns the current page title.
func (p *Page) Title() (string, error) {
	result, err := p.Evaluate("document.title")
	if err != nil {
		return "", wrapError("title", err)
	}
	if result == nil {
		return "", nil
	}
	if title, ok := result.(string); ok {
		return title, nil
	}
	return "", nil
}

// HTML returns the full HTML content of the page.
func (p *Page) HTML() (string, error) {
	result, err := p.Evaluate("document.documentElement.outerHTML")
	if err != nil {
		return "", wrapError("html", err)
	}
	if result == nil {
		return "", nil
	}
	if html, ok := result.(string); ok {
		return html, nil
	}
	return "", nil
}

// WaitForNetworkIdle waits until there are no network connections for at least 500ms.
func (p *Page) WaitForNetworkIdle() error {
	return p.WaitForNetworkIdleWithTimeout(500 * time.Millisecond)
}

// WaitForNetworkIdleWithTimeout waits until there are no network connections for the specified duration.
func (p *Page) WaitForNetworkIdleWithTimeout(idleTime time.Duration) error {
	ctx, cancel := context.WithTimeout(p.browser.ctx, p.timeout)
	defer cancel()

	// Enable Network domain if not already enabled
	p.callSession("Network.enable", nil)

	var activeRequests int
	var lastActivity time.Time
	var mu sync.Mutex

	requestStarted := func(_ json.RawMessage) {
		mu.Lock()
		activeRequests++
		lastActivity = time.Now()
		mu.Unlock()
	}

	requestFinished := func(_ json.RawMessage) {
		mu.Lock()
		if activeRequests > 0 {
			activeRequests--
		}
		lastActivity = time.Now()
		mu.Unlock()
	}

	// Register handlers and get unsubscribe functions
	unsubscribe1 := p.browser.conn.On("Network.requestWillBeSent", requestStarted)
	unsubscribe2 := p.browser.conn.On("Network.loadingFinished", requestFinished)
	unsubscribe3 := p.browser.conn.On("Network.loadingFailed", requestFinished)

	// Clean up handlers when done
	defer func() {
		unsubscribe1()
		unsubscribe2()
		unsubscribe3()
	}()

	lastActivity = time.Now()
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return wrapError("wait_for_network_idle", ErrTimeout)
		case <-ticker.C:
			mu.Lock()
			idle := activeRequests == 0 && time.Since(lastActivity) >= idleTime
			mu.Unlock()

			if idle {
				return nil
			}
		}
	}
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

func (p *Page) querySelectorAll(selector string) ([]*nodeInfo, error) {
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

	result, err := p.callSession("DOM.querySelectorAll", map[string]interface{}{
		"nodeId":   doc.Root.NodeID,
		"selector": selector,
	})
	if err != nil {
		return nil, wrapErrorWithDetails("query_selector_all", err, selector)
	}

	var resp struct {
		NodeIDs []int64 `json:"nodeIds"`
	}
	if err := json.Unmarshal(result, &resp); err != nil {
		return nil, wrapError("query_selector_all", err)
	}

	nodes := make([]*nodeInfo, 0, len(resp.NodeIDs))
	for _, nodeID := range resp.NodeIDs {
		if nodeID == 0 {
			continue
		}

		objResult, err := p.callSession("DOM.resolveNode", map[string]interface{}{
			"nodeId": nodeID,
		})
		if err != nil {
			continue
		}

		var obj struct {
			Object struct {
				ObjectID string `json:"objectId"`
			} `json:"object"`
		}
		if err := json.Unmarshal(objResult, &obj); err != nil {
			continue
		}

		nodes = append(nodes, &nodeInfo{
			NodeID:   nodeID,
			ObjectID: obj.Object.ObjectID,
		})
	}

	return nodes, nil
}
