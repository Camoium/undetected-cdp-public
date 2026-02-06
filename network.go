package cdp

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// ============================================================================
// Resource Blocking - Simple API
// ============================================================================
//
// Note: Resource blocking uses the CDP Fetch domain. Only one Fetch-based
// feature can be active at a time (BlockResources OR OnRequest/OnResponse).
// Calling a new one will override the previous configuration.
// ============================================================================

// BlockImages blocks all image resources from loading.
func (p *Page) BlockImages() error {
	return p.blockResourceTypes([]string{"Image"})
}

// BlockStylesheets blocks all CSS stylesheets from loading.
func (p *Page) BlockStylesheets() error {
	return p.blockResourceTypes([]string{"Stylesheet"})
}

// BlockFonts blocks all font resources from loading.
func (p *Page) BlockFonts() error {
	return p.blockResourceTypes([]string{"Font"})
}

// BlockMedia blocks all media (video/audio) resources from loading.
func (p *Page) BlockMedia() error {
	return p.blockResourceTypes([]string{"Media"})
}

// BlockScripts blocks all JavaScript from loading.
// Warning: This may break many websites.
func (p *Page) BlockScripts() error {
	return p.blockResourceTypes([]string{"Script"})
}

// BlockURLs blocks requests matching any of the given URL patterns.
// Patterns support wildcards: "*" matches any characters.
// Examples: "*ads*", "*.png", "*google-analytics*"
func (p *Page) BlockURLs(patterns ...string) error {
	return p.setupBlocker(nil, patterns)
}

// Block creates a resource blocker for blocking multiple resource types at once.
// Usage: page.Block(cdp.Images, cdp.Fonts, cdp.URLs("*ads*"))
func (p *Page) Block(options ...BlockOption) error {
	config := &blockConfig{}
	for _, opt := range options {
		opt(config)
	}
	return p.setupBlocker(config.resourceTypes, config.urlPatterns)
}

// BlockOption configures what resources to block.
type BlockOption func(*blockConfig)

type blockConfig struct {
	resourceTypes []string
	urlPatterns   []string
}

// Images blocks image resources.
var Images BlockOption = func(c *blockConfig) { c.resourceTypes = append(c.resourceTypes, "Image") }

// Stylesheets blocks CSS resources.
var Stylesheets BlockOption = func(c *blockConfig) { c.resourceTypes = append(c.resourceTypes, "Stylesheet") }

// Fonts blocks font resources.
var Fonts BlockOption = func(c *blockConfig) { c.resourceTypes = append(c.resourceTypes, "Font") }

// Media blocks video/audio resources.
var Media BlockOption = func(c *blockConfig) { c.resourceTypes = append(c.resourceTypes, "Media") }

// Scripts blocks JavaScript resources.
var Scripts BlockOption = func(c *blockConfig) { c.resourceTypes = append(c.resourceTypes, "Script") }

// URLs blocks requests matching the given URL patterns.
func URLs(patterns ...string) BlockOption {
	return func(c *blockConfig) { c.urlPatterns = append(c.urlPatterns, patterns...) }
}

// Unblock stops blocking resources and allows all requests through.
func (p *Page) Unblock() error {
	_, err := p.callSession("Fetch.disable", nil)
	if err != nil {
		return wrapError("unblock", err)
	}
	return nil
}

// blockResourceTypes blocks specific resource types.
func (p *Page) blockResourceTypes(types []string) error {
	return p.setupBlocker(types, nil)
}

// setupBlocker configures the Fetch domain to block specified resources.
func (p *Page) setupBlocker(resourceTypes []string, urlPatterns []string) error {
	patterns := make([]map[string]interface{}, 0)

	for _, rt := range resourceTypes {
		patterns = append(patterns, map[string]interface{}{
			"resourceType": rt,
		})
	}

	for _, urlPattern := range urlPatterns {
		patterns = append(patterns, map[string]interface{}{
			"urlPattern": urlPattern,
		})
	}

	if len(patterns) == 0 {
		patterns = append(patterns, map[string]interface{}{
			"urlPattern": "*",
		})
	}

	_, err := p.callSession("Fetch.enable", map[string]interface{}{
		"patterns": patterns,
	})
	if err != nil {
		return wrapError("block_resources", err)
	}

	blockedTypes := make(map[string]bool)
	for _, rt := range resourceTypes {
		blockedTypes[rt] = true
	}

	unsubscribe := p.browser.conn.On("Fetch.requestPaused", func(params json.RawMessage) {
		var event struct {
			RequestID string `json:"requestId"`
			Request   struct {
				URL string `json:"url"`
			} `json:"request"`
			ResourceType string `json:"resourceType"`
		}
		if err := json.Unmarshal(params, &event); err != nil {
			return
		}

		shouldBlock := blockedTypes[event.ResourceType]
		if !shouldBlock {
			for _, pattern := range urlPatterns {
				if matchWildcard(pattern, event.Request.URL) {
					shouldBlock = true
					break
				}
			}
		}

		if shouldBlock {
			p.callSession("Fetch.failRequest", map[string]interface{}{
				"requestId":   event.RequestID,
				"errorReason": "BlockedByClient",
			})
		} else {
			p.callSession("Fetch.continueRequest", map[string]interface{}{
				"requestId": event.RequestID,
			})
		}
	})

	p.cleanupFuncs = append(p.cleanupFuncs, unsubscribe)
	return nil
}

// ============================================================================
// Network Interception - Simple Callback API
// ============================================================================
//
// Note: Network interception uses the CDP Fetch domain. Only one Fetch-based
// feature can be active at a time. Using OnRequest/OnResponse will override
// any active resource blocking. Call StopIntercepting() or Unblock() to disable.
// ============================================================================

// Request represents an intercepted HTTP request.
type Request struct {
	ID       string
	URL      string
	Method   string
	Headers  map[string]string
	PostData string
	Type     string // Document, XHR, Fetch, Script, etc.

	page      *Page
	requestID string
}

// Response represents an intercepted HTTP response.
type Response struct {
	Request    *Request
	StatusCode int
	Headers    map[string]string
	Body       []byte
}

// Abort blocks this request from completing.
func (r *Request) Abort() error {
	_, err := r.page.callSession("Fetch.failRequest", map[string]interface{}{
		"requestId":   r.requestID,
		"errorReason": "BlockedByClient",
	})
	return err
}

// Continue allows the request to proceed, optionally with modifications.
func (r *Request) Continue() error {
	_, err := r.page.callSession("Fetch.continueRequest", map[string]interface{}{
		"requestId": r.requestID,
	})
	return err
}

// ContinueWith allows the request to proceed with modifications.
func (r *Request) ContinueWith(url, method, postData string, headers map[string]string) error {
	params := map[string]interface{}{"requestId": r.requestID}
	if url != "" {
		params["url"] = url
	}
	if method != "" {
		params["method"] = method
	}
	if postData != "" {
		params["postData"] = postData
	}
	if headers != nil {
		headerList := make([]map[string]string, 0, len(headers))
		for name, value := range headers {
			headerList = append(headerList, map[string]string{"name": name, "value": value})
		}
		params["headers"] = headerList
	}
	_, err := r.page.callSession("Fetch.continueRequest", params)
	return err
}

// Respond sends a custom response instead of making the actual request.
func (r *Request) Respond(statusCode int, headers map[string]string, body []byte) error {
	headerList := make([]map[string]string, 0)
	for name, value := range headers {
		headerList = append(headerList, map[string]string{"name": name, "value": value})
	}

	_, err := r.page.callSession("Fetch.fulfillRequest", map[string]interface{}{
		"requestId":       r.requestID,
		"responseCode":    statusCode,
		"responseHeaders": headerList,
		"body":            base64.StdEncoding.EncodeToString(body),
	})
	return err
}

// RespondJSON sends a JSON response.
func (r *Request) RespondJSON(statusCode int, data interface{}) error {
	body, err := json.Marshal(data)
	if err != nil {
		return wrapError("respond_json", err)
	}
	return r.Respond(statusCode, map[string]string{"Content-Type": "application/json"}, body)
}

// OnRequest registers a handler for all network requests.
// The handler receives each request and must call request.Continue(), request.Abort(),
// or request.Respond() to handle it.
//
// Example:
//
//	page.OnRequest(func(req *cdp.Request) {
//	    if strings.Contains(req.URL, "ads") {
//	        req.Abort()
//	    } else {
//	        req.Continue()
//	    }
//	})
func (p *Page) OnRequest(handler func(*Request)) error {
	return p.OnRequestMatch("*", handler)
}

// OnRequestMatch registers a handler for requests matching the URL pattern.
// Pattern supports wildcards: "*" matches any characters.
func (p *Page) OnRequestMatch(pattern string, handler func(*Request)) error {
	_, err := p.callSession("Fetch.enable", map[string]interface{}{
		"patterns": []map[string]interface{}{
			{"urlPattern": pattern},
		},
	})
	if err != nil {
		return wrapError("on_request", err)
	}

	unsubscribe := p.browser.conn.On("Fetch.requestPaused", func(params json.RawMessage) {
		var event struct {
			RequestID string `json:"requestId"`
			Request   struct {
				URL      string            `json:"url"`
				Method   string            `json:"method"`
				Headers  map[string]string `json:"headers"`
				PostData string            `json:"postData"`
			} `json:"request"`
			ResourceType string `json:"resourceType"`
		}
		if err := json.Unmarshal(params, &event); err != nil {
			return
		}

		req := &Request{
			ID:        event.RequestID,
			URL:       event.Request.URL,
			Method:    event.Request.Method,
			Headers:   event.Request.Headers,
			PostData:  event.Request.PostData,
			Type:      event.ResourceType,
			page:      p,
			requestID: event.RequestID,
		}

		handler(req)
	})

	p.cleanupFuncs = append(p.cleanupFuncs, unsubscribe)
	return nil
}

// OnResponse registers a handler for all network responses.
// The handler can modify the response before it's delivered to the page.
//
// Example:
//
//	page.OnResponse(func(resp *cdp.Response) []byte {
//	    // Return nil to use original response
//	    // Return modified body to override
//	    if strings.Contains(resp.Request.URL, "api") {
//	        return []byte(`{"mocked": true}`)
//	    }
//	    return nil
//	})
func (p *Page) OnResponse(handler func(*Response) []byte) error {
	return p.OnResponseMatch("*", handler)
}

// OnResponseMatch registers a handler for responses matching the URL pattern.
func (p *Page) OnResponseMatch(pattern string, handler func(*Response) []byte) error {
	_, err := p.callSession("Fetch.enable", map[string]interface{}{
		"patterns": []map[string]interface{}{
			{"urlPattern": pattern, "requestStage": "Response"},
		},
	})
	if err != nil {
		return wrapError("on_response", err)
	}

	unsubscribe := p.browser.conn.On("Fetch.requestPaused", func(params json.RawMessage) {
		var event struct {
			RequestID string `json:"requestId"`
			Request   struct {
				URL      string            `json:"url"`
				Method   string            `json:"method"`
				Headers  map[string]string `json:"headers"`
				PostData string            `json:"postData"`
			} `json:"request"`
			ResponseStatusCode int `json:"responseStatusCode"`
			ResponseHeaders    []struct {
				Name  string `json:"name"`
				Value string `json:"value"`
			} `json:"responseHeaders"`
		}
		if err := json.Unmarshal(params, &event); err != nil {
			return
		}

		// Get response body
		bodyResult, _ := p.callSession("Fetch.getResponseBody", map[string]interface{}{
			"requestId": event.RequestID,
		})

		var body []byte
		if bodyResult != nil {
			var resp struct {
				Body          string `json:"body"`
				Base64Encoded bool   `json:"base64Encoded"`
			}
			if json.Unmarshal(bodyResult, &resp) == nil {
				if resp.Base64Encoded {
					body, _ = base64.StdEncoding.DecodeString(resp.Body)
				} else {
					body = []byte(resp.Body)
				}
			}
		}

		// Build headers map
		headers := make(map[string]string)
		for _, h := range event.ResponseHeaders {
			headers[h.Name] = h.Value
		}

		response := &Response{
			Request: &Request{
				ID:        event.RequestID,
				URL:       event.Request.URL,
				Method:    event.Request.Method,
				Headers:   event.Request.Headers,
				PostData:  event.Request.PostData,
				page:      p,
				requestID: event.RequestID,
			},
			StatusCode: event.ResponseStatusCode,
			Headers:    headers,
			Body:       body,
		}

		modifiedBody := handler(response)

		if modifiedBody != nil {
			// Send modified response
			p.callSession("Fetch.fulfillRequest", map[string]interface{}{
				"requestId":       event.RequestID,
				"responseCode":    event.ResponseStatusCode,
				"responseHeaders": event.ResponseHeaders,
				"body":            base64.StdEncoding.EncodeToString(modifiedBody),
			})
		} else {
			// Continue with original response
			p.callSession("Fetch.continueRequest", map[string]interface{}{
				"requestId": event.RequestID,
			})
		}
	})

	p.cleanupFuncs = append(p.cleanupFuncs, unsubscribe)
	return nil
}

// StopIntercepting stops all request/response interception.
func (p *Page) StopIntercepting() error {
	_, err := p.callSession("Fetch.disable", nil)
	if err != nil {
		return wrapError("stop_intercepting", err)
	}
	return nil
}

// ============================================================================
// XHR/Fetch Capture and Replay
// ============================================================================

// XHR represents a captured XHR or Fetch request.
type XHR struct {
	ID         string
	URL        string
	Method     string
	Headers    map[string]string
	Body       string
	Status     int
	Response   []byte
	ResponseAt time.Time

	page *Page
}

// ResponseText returns the response body as a string.
func (x *XHR) ResponseText() string {
	return string(x.Response)
}

// ResponseJSON unmarshals the response body into the given value.
func (x *XHR) ResponseJSON(v interface{}) error {
	return json.Unmarshal(x.Response, v)
}

// Replay sends this request again and returns the response.
func (x *XHR) Replay() ([]byte, error) {
	return x.ReplayWith(nil)
}

// ReplayWith sends this request again with optional modifications.
// Modifications can include: url, method, body, headers
func (x *XHR) ReplayWith(mods map[string]interface{}) ([]byte, error) {
	url := x.URL
	method := x.Method
	body := x.Body
	headers := x.Headers

	if mods != nil {
		if v, ok := mods["url"].(string); ok && v != "" {
			url = v
		}
		if v, ok := mods["method"].(string); ok && v != "" {
			method = v
		}
		if v, ok := mods["body"].(string); ok {
			body = v
		}
		if v, ok := mods["headers"].(map[string]string); ok {
			headers = v
		}
	}

	headersJSON, _ := json.Marshal(headers)
	bodyArg := "undefined"
	if body != "" && (method == "POST" || method == "PUT" || method == "PATCH" || method == "DELETE") {
		bodyJSON, _ := json.Marshal(body)
		bodyArg = string(bodyJSON)
	}

	script := `
		(async () => {
			const resp = await fetch(` + jsonString(url) + `, {
				method: ` + jsonString(method) + `,
				headers: ` + string(headersJSON) + `,
				body: ` + bodyArg + `
			});
			return await resp.text();
		})()
	`

	result, err := x.page.Evaluate(script)
	if err != nil {
		return nil, wrapError("replay", err)
	}

	if s, ok := result.(string); ok {
		return []byte(s), nil
	}
	return nil, nil
}

// XHRRecorder records XHR and Fetch requests.
type XHRRecorder struct {
	page     *Page
	pattern  string
	requests sync.Map // map[string]*XHR
	pending  sync.Map // map[string]*XHR (in-flight requests)
	stopped  atomic.Bool
	stopOnce sync.Once
	cleanup  []func()
}

// StartRecordingXHR starts recording all XHR and Fetch requests.
// Returns a recorder that can be used to list and replay requests.
//
// Example:
//
//	recorder := page.StartRecordingXHR()
//	defer recorder.Stop()
//
//	page.Navigate("https://api.example.com")
//	time.Sleep(2 * time.Second)
//
//	for _, xhr := range recorder.All() {
//	    fmt.Printf("%s %s -> %d\n", xhr.Method, xhr.URL, xhr.Status)
//	}
func (p *Page) StartRecordingXHR() (*XHRRecorder, error) {
	return p.StartRecordingXHRMatch("*")
}

// StartRecordingXHRMatch starts recording XHR/Fetch requests matching the URL pattern.
func (p *Page) StartRecordingXHRMatch(pattern string) (*XHRRecorder, error) {
	recorder := &XHRRecorder{page: p, pattern: pattern}

	// Enable Network domain
	_, err := p.callSession("Network.enable", nil)
	if err != nil {
		return nil, wrapError("start_recording", err)
	}

	// Capture requests
	unsub1 := p.browser.conn.On("Network.requestWillBeSent", func(params json.RawMessage) {
		if recorder.stopped.Load() {
			return
		}

		var event struct {
			RequestID string `json:"requestId"`
			Request   struct {
				URL      string            `json:"url"`
				Method   string            `json:"method"`
				Headers  map[string]string `json:"headers"`
				PostData string            `json:"postData"`
			} `json:"request"`
			Type string `json:"type"`
		}
		if err := json.Unmarshal(params, &event); err != nil {
			return
		}

		// Only capture XHR and Fetch
		if event.Type != "XHR" && event.Type != "Fetch" {
			return
		}

		// Check pattern match
		if recorder.pattern != "*" && !matchWildcard(recorder.pattern, event.Request.URL) {
			return
		}

		xhr := &XHR{
			ID:      event.RequestID,
			URL:     event.Request.URL,
			Method:  event.Request.Method,
			Headers: event.Request.Headers,
			Body:    event.Request.PostData,
			page:    p,
		}
		recorder.pending.Store(event.RequestID, xhr)
	})

	// Capture response status
	unsub2 := p.browser.conn.On("Network.responseReceived", func(params json.RawMessage) {
		if recorder.stopped.Load() {
			return
		}

		var event struct {
			RequestID string `json:"requestId"`
			Response  struct {
				Status int `json:"status"`
			} `json:"response"`
		}
		if err := json.Unmarshal(params, &event); err != nil {
			return
		}

		if xhr, ok := recorder.pending.Load(event.RequestID); ok {
			xhr.(*XHR).Status = event.Response.Status
		}
	})

	// Capture response body
	unsub3 := p.browser.conn.On("Network.loadingFinished", func(params json.RawMessage) {
		if recorder.stopped.Load() {
			return
		}

		var event struct {
			RequestID string `json:"requestId"`
		}
		if err := json.Unmarshal(params, &event); err != nil {
			return
		}

		xhrVal, ok := recorder.pending.LoadAndDelete(event.RequestID)
		if !ok {
			return
		}
		xhr := xhrVal.(*XHR)

		// Get response body
		bodyResult, err := p.callSession("Network.getResponseBody", map[string]interface{}{
			"requestId": event.RequestID,
		})
		if err == nil {
			var resp struct {
				Body          string `json:"body"`
				Base64Encoded bool   `json:"base64Encoded"`
			}
			if json.Unmarshal(bodyResult, &resp) == nil {
				if resp.Base64Encoded {
					xhr.Response, _ = base64.StdEncoding.DecodeString(resp.Body)
				} else {
					xhr.Response = []byte(resp.Body)
				}
			}
		}

		xhr.ResponseAt = time.Now()
		recorder.requests.Store(event.RequestID, xhr)
	})

	// Handle failed requests
	unsub4 := p.browser.conn.On("Network.loadingFailed", func(params json.RawMessage) {
		var event struct {
			RequestID string `json:"requestId"`
		}
		if json.Unmarshal(params, &event) == nil {
			recorder.pending.Delete(event.RequestID)
		}
	})

	recorder.cleanup = []func(){unsub1, unsub2, unsub3, unsub4}
	return recorder, nil
}

// All returns all captured XHR requests.
func (r *XHRRecorder) All() []*XHR {
	var result []*XHR
	r.requests.Range(func(_, value interface{}) bool {
		result = append(result, value.(*XHR))
		return true
	})
	return result
}

// Find returns captured requests matching the URL substring.
func (r *XHRRecorder) Find(urlSubstring string) []*XHR {
	var result []*XHR
	r.requests.Range(func(_, value interface{}) bool {
		xhr := value.(*XHR)
		if strings.Contains(xhr.URL, urlSubstring) {
			result = append(result, xhr)
		}
		return true
	})
	return result
}

// First returns the first captured request matching the URL substring.
func (r *XHRRecorder) First(urlSubstring string) *XHR {
	matches := r.Find(urlSubstring)
	if len(matches) > 0 {
		return matches[0]
	}
	return nil
}

// Last returns the most recent captured request matching the URL substring.
func (r *XHRRecorder) Last(urlSubstring string) *XHR {
	var latest *XHR
	r.requests.Range(func(_, value interface{}) bool {
		xhr := value.(*XHR)
		if strings.Contains(xhr.URL, urlSubstring) {
			if latest == nil || xhr.ResponseAt.After(latest.ResponseAt) {
				latest = xhr
			}
		}
		return true
	})
	return latest
}

// Clear removes all captured requests.
func (r *XHRRecorder) Clear() {
	r.requests.Range(func(key, _ interface{}) bool {
		r.requests.Delete(key)
		return true
	})
}

// Stop stops recording XHR requests.
func (r *XHRRecorder) Stop() {
	r.stopOnce.Do(func() {
		r.stopped.Store(true)
		for _, cleanup := range r.cleanup {
			cleanup()
		}
		r.cleanup = nil
	})
}

// ============================================================================
// Helpers
// ============================================================================

// regexCache caches compiled regex patterns to avoid repeated compilation.
var regexCache sync.Map // map[string]*regexp.Regexp

// matchWildcard matches a URL against a wildcard pattern.
func matchWildcard(pattern, url string) bool {
	if pattern == "*" {
		return true
	}

	// Check cache first
	if cached, ok := regexCache.Load(pattern); ok {
		return cached.(*regexp.Regexp).MatchString(url)
	}

	// Convert wildcard pattern to regex
	regexPattern := "^" + regexp.QuoteMeta(pattern) + "$"
	regexPattern = strings.ReplaceAll(regexPattern, `\*`, ".*")
	re, err := regexp.Compile(regexPattern)
	if err != nil {
		return false
	}

	// Cache the compiled regex
	regexCache.Store(pattern, re)
	return re.MatchString(url)
}

// jsonString returns a JSON-encoded string for safe JavaScript injection.
func jsonString(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}

// ============================================================================
// HTTP Client - Browser Session Requests
// ============================================================================

// HTTPResponse represents the response from an HTTP request made via the browser.
type HTTPResponse struct {
	Status     int
	StatusText string
	Headers    map[string]string
	URL        string
	body       []byte
	ok         bool
}

// OK returns true if the response status is 2xx.
func (r *HTTPResponse) OK() bool {
	return r.ok
}

// Text returns the response body as a string.
func (r *HTTPResponse) Text() string {
	return string(r.body)
}

// Bytes returns the response body as bytes.
func (r *HTTPResponse) Bytes() []byte {
	return r.body
}

// JSON unmarshals the response body into the given value.
func (r *HTTPResponse) JSON(v interface{}) error {
	return json.Unmarshal(r.body, v)
}

// FetchOptions configures an HTTP request.
type FetchOptions struct {
	// Method is the HTTP method (GET, POST, PUT, DELETE, etc.)
	Method string

	// Headers to include in the request
	Headers map[string]string

	// Body is the request body (for POST, PUT, PATCH)
	Body string

	// JSON will be marshaled and sent as the body with Content-Type: application/json
	JSON interface{}

	// Form will be encoded and sent as application/x-www-form-urlencoded
	Form map[string]string

	// Credentials controls whether cookies are sent
	// "include" (default) - always send cookies
	// "same-origin" - send cookies only for same-origin requests
	// "omit" - never send cookies
	Credentials string

	// Timeout in milliseconds (0 = no timeout)
	Timeout int
}

// Fetch makes an HTTP request using the browser's session (cookies, auth, etc.).
// This is the most flexible method - use Get/Post/Put/Delete for convenience.
//
// Example:
//
//	resp, err := page.Fetch("https://api.example.com/data", &cdp.FetchOptions{
//	    Method: "POST",
//	    JSON: map[string]interface{}{"key": "value"},
//	    Headers: map[string]string{"X-Custom": "header"},
//	})
func (p *Page) Fetch(url string, opts *FetchOptions) (*HTTPResponse, error) {
	if opts == nil {
		opts = &FetchOptions{}
	}

	method := opts.Method
	if method == "" {
		method = "GET"
	}

	credentials := opts.Credentials
	if credentials == "" {
		credentials = "include"
	}

	// Build headers
	headers := make(map[string]string)
	for k, v := range opts.Headers {
		headers[k] = v
	}

	// Handle body
	var body string
	if opts.JSON != nil {
		jsonBytes, err := json.Marshal(opts.JSON)
		if err != nil {
			return nil, wrapError("fetch", err)
		}
		body = string(jsonBytes)
		if headers["Content-Type"] == "" {
			headers["Content-Type"] = "application/json"
		}
	} else if opts.Form != nil {
		var pairs []string
		for k, v := range opts.Form {
			pairs = append(pairs, encodeURIComponent(k)+"="+encodeURIComponent(v))
		}
		body = strings.Join(pairs, "&")
		if headers["Content-Type"] == "" {
			headers["Content-Type"] = "application/x-www-form-urlencoded"
		}
	} else {
		body = opts.Body
	}

	headersJSON, _ := json.Marshal(headers)
	bodyArg := "undefined"
	if body != "" {
		bodyJSON, _ := json.Marshal(body)
		bodyArg = string(bodyJSON)
	}

	// Build the fetch script
	script := `
		(async () => {
			const controller = new AbortController();
			` + buildTimeoutScript(opts.Timeout) + `

			try {
				const response = await fetch(` + jsonString(url) + `, {
					method: ` + jsonString(method) + `,
					headers: ` + string(headersJSON) + `,
					body: ` + bodyArg + `,
					credentials: ` + jsonString(credentials) + `,
					signal: controller.signal
				});

				const text = await response.text();
				const headers = {};
				response.headers.forEach((v, k) => headers[k] = v);

				return {
					status: response.status,
					statusText: response.statusText,
					headers: headers,
					url: response.url,
					ok: response.ok,
					body: text
				};
			} catch (e) {
				throw new Error(e.message);
			}
		})()
	`

	result, err := p.Evaluate(script)
	if err != nil {
		return nil, wrapError("fetch", err)
	}

	if result == nil {
		return nil, wrapError("fetch", ErrTimeout)
	}

	// Parse the response
	respMap, ok := result.(map[string]interface{})
	if !ok {
		return nil, wrapErrorWithDetails("fetch", ErrJSException, "invalid response format")
	}

	resp := &HTTPResponse{}

	// Safe type assertions with defaults
	if v, ok := respMap["status"].(float64); ok {
		resp.Status = int(v)
	}
	if v, ok := respMap["statusText"].(string); ok {
		resp.StatusText = v
	}
	if v, ok := respMap["url"].(string); ok {
		resp.URL = v
	}
	if v, ok := respMap["ok"].(bool); ok {
		resp.ok = v
	}
	if v, ok := respMap["body"].(string); ok {
		resp.body = []byte(v)
	}

	if h, ok := respMap["headers"].(map[string]interface{}); ok {
		resp.Headers = make(map[string]string)
		for k, v := range h {
			if s, ok := v.(string); ok {
				resp.Headers[k] = s
			}
		}
	}

	return resp, nil
}

// Get makes a GET request using the browser's session.
//
// Example:
//
//	resp, err := page.Get("https://api.example.com/users")
//	if err != nil {
//	    log.Fatal(err)
//	}
//	fmt.Println(resp.Text())
func (p *Page) Get(url string) (*HTTPResponse, error) {
	return p.Fetch(url, nil)
}

// GetWithHeaders makes a GET request with custom headers.
func (p *Page) GetWithHeaders(url string, headers map[string]string) (*HTTPResponse, error) {
	return p.Fetch(url, &FetchOptions{Headers: headers})
}

// Post makes a POST request with a JSON body using the browser's session.
//
// Example:
//
//	resp, err := page.Post("https://api.example.com/users", map[string]interface{}{
//	    "name": "John",
//	    "email": "john@example.com",
//	})
func (p *Page) Post(url string, body interface{}) (*HTTPResponse, error) {
	return p.Fetch(url, &FetchOptions{
		Method: "POST",
		JSON:   body,
	})
}

// PostForm makes a POST request with form-encoded data.
//
// Example:
//
//	resp, err := page.PostForm("https://example.com/login", map[string]string{
//	    "username": "user",
//	    "password": "pass",
//	})
func (p *Page) PostForm(url string, form map[string]string) (*HTTPResponse, error) {
	return p.Fetch(url, &FetchOptions{
		Method: "POST",
		Form:   form,
	})
}

// Put makes a PUT request with a JSON body.
func (p *Page) Put(url string, body interface{}) (*HTTPResponse, error) {
	return p.Fetch(url, &FetchOptions{
		Method: "PUT",
		JSON:   body,
	})
}

// Patch makes a PATCH request with a JSON body.
func (p *Page) Patch(url string, body interface{}) (*HTTPResponse, error) {
	return p.Fetch(url, &FetchOptions{
		Method: "PATCH",
		JSON:   body,
	})
}

// Delete makes a DELETE request.
func (p *Page) Delete(url string) (*HTTPResponse, error) {
	return p.Fetch(url, &FetchOptions{Method: "DELETE"})
}

// DeleteWithBody makes a DELETE request with a JSON body.
func (p *Page) DeleteWithBody(url string, body interface{}) (*HTTPResponse, error) {
	return p.Fetch(url, &FetchOptions{
		Method: "DELETE",
		JSON:   body,
	})
}

// ============================================================================
// API Client - Chainable Request Builder
// ============================================================================

// APIClient provides a fluent API for making HTTP requests with the browser's session.
type APIClient struct {
	page        *Page
	baseURL     string
	headers     map[string]string
	credentials string
	timeout     int
}

// API returns an API client for making HTTP requests with the browser's session.
// Optionally provide a base URL for all requests.
//
// Example:
//
//	api := page.API("https://api.example.com")
//
//	// GET request
//	users, _ := api.Get("/users")
//
//	// POST with JSON
//	resp, _ := api.Post("/users", map[string]interface{}{"name": "John"})
//
//	// With custom headers
//	resp, _ := api.WithHeader("X-API-Key", "secret").Get("/protected")
func (p *Page) API(baseURL ...string) *APIClient {
	client := &APIClient{
		page:        p,
		headers:     make(map[string]string),
		credentials: "include",
	}
	if len(baseURL) > 0 {
		client.baseURL = strings.TrimSuffix(baseURL[0], "/")
	}
	return client
}

// WithHeader adds a header to all requests made by this client.
func (c *APIClient) WithHeader(key, value string) *APIClient {
	clone := c.clone()
	clone.headers[key] = value
	return clone
}

// WithHeaders adds multiple headers to all requests.
func (c *APIClient) WithHeaders(headers map[string]string) *APIClient {
	clone := c.clone()
	for k, v := range headers {
		clone.headers[k] = v
	}
	return clone
}

// WithAuth adds an Authorization header.
func (c *APIClient) WithAuth(token string) *APIClient {
	return c.WithHeader("Authorization", token)
}

// WithBearer adds a Bearer token Authorization header.
func (c *APIClient) WithBearer(token string) *APIClient {
	return c.WithHeader("Authorization", "Bearer "+token)
}

// WithTimeout sets the request timeout in milliseconds.
func (c *APIClient) WithTimeout(ms int) *APIClient {
	clone := c.clone()
	clone.timeout = ms
	return clone
}

// WithCredentials sets the credentials mode.
// "include" - always send cookies (default)
// "same-origin" - send cookies only for same-origin requests
// "omit" - never send cookies
func (c *APIClient) WithCredentials(mode string) *APIClient {
	clone := c.clone()
	clone.credentials = mode
	return clone
}

// Get makes a GET request.
func (c *APIClient) Get(path string) (*HTTPResponse, error) {
	return c.request("GET", path, nil)
}

// Post makes a POST request with JSON body.
func (c *APIClient) Post(path string, body interface{}) (*HTTPResponse, error) {
	return c.request("POST", path, body)
}

// PostForm makes a POST request with form data.
func (c *APIClient) PostForm(path string, form map[string]string) (*HTTPResponse, error) {
	return c.page.Fetch(c.buildURL(path), &FetchOptions{
		Method:      "POST",
		Headers:     c.headers,
		Form:        form,
		Credentials: c.credentials,
		Timeout:     c.timeout,
	})
}

// Put makes a PUT request with JSON body.
func (c *APIClient) Put(path string, body interface{}) (*HTTPResponse, error) {
	return c.request("PUT", path, body)
}

// Patch makes a PATCH request with JSON body.
func (c *APIClient) Patch(path string, body interface{}) (*HTTPResponse, error) {
	return c.request("PATCH", path, body)
}

// Delete makes a DELETE request.
func (c *APIClient) Delete(path string) (*HTTPResponse, error) {
	return c.request("DELETE", path, nil)
}

// request is the internal method for making requests.
func (c *APIClient) request(method, path string, body interface{}) (*HTTPResponse, error) {
	opts := &FetchOptions{
		Method:      method,
		Headers:     c.headers,
		Credentials: c.credentials,
		Timeout:     c.timeout,
	}
	if body != nil {
		opts.JSON = body
	}
	return c.page.Fetch(c.buildURL(path), opts)
}

// buildURL combines base URL and path.
func (c *APIClient) buildURL(path string) string {
	if c.baseURL == "" {
		return path
	}
	if strings.HasPrefix(path, "http://") || strings.HasPrefix(path, "https://") {
		return path
	}
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	return c.baseURL + path
}

// clone creates a copy of the client for method chaining.
func (c *APIClient) clone() *APIClient {
	headers := make(map[string]string)
	for k, v := range c.headers {
		headers[k] = v
	}
	return &APIClient{
		page:        c.page,
		baseURL:     c.baseURL,
		headers:     headers,
		credentials: c.credentials,
		timeout:     c.timeout,
	}
}

// buildTimeoutScript generates JavaScript for timeout handling.
func buildTimeoutScript(timeout int) string {
	if timeout <= 0 {
		return ""
	}
	return `setTimeout(() => controller.abort(), ` + fmt.Sprintf("%d", timeout) + `);`
}

// encodeURIComponent encodes a string for use in a URL.
func encodeURIComponent(s string) string {
	// Use a simple replacement approach for common characters
	var result strings.Builder
	for _, r := range s {
		switch {
		case (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9'):
			result.WriteRune(r)
		case r == '-' || r == '_' || r == '.' || r == '~':
			result.WriteRune(r)
		default:
			for _, b := range []byte(string(r)) {
				result.WriteString(fmt.Sprintf("%%%02X", b))
			}
		}
	}
	return result.String()
}
