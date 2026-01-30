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
