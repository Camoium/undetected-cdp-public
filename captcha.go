package cdp

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"time"
)

// DOMNode is a minimal CDP DOM node with shadow root support.
type DOMNode struct {
	NodeID         int64      `json:"nodeId"`
	BackendNodeID  int64      `json:"backendNodeId"`
	NodeType       int        `json:"nodeType"`
	NodeName       string     `json:"nodeName"`
	LocalName      string     `json:"localName"`
	ChildNodeCount int        `json:"childNodeCount"`
	Children       []*DOMNode `json:"children,omitempty"`
	Attributes     []string   `json:"attributes,omitempty"`
	ShadowRoots    []*DOMNode `json:"shadowRoots,omitempty"`
}

// CaptchaResult holds the result of a CAPTCHA detection and solve attempt.
type CaptchaResult struct {
	Detected bool
	Solved   bool
	Type     string // "cloudflare_turnstile" or ""
	Error    error
}

// SolveCaptcha waits for and attempts to solve CAPTCHAs on the current page.
// Waits up to a timeout for the challenge to appear.
func (p *Page) SolveCaptcha() (*CaptchaResult, error) {
	log.Println("[captcha] Searching for Cloudflare interactive challenge elements...")
	timeout := 10 * time.Second
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			log.Printf("[captcha] Timeout: Cloudflare challenge not found within %v", timeout)
			return &CaptchaResult{Detected: false}, nil
		case <-ticker.C:
			// log.Println("[captcha] Checking DOM for challenge elements...")
			doc, err := p.getDocumentDeep()
			if err != nil {
				continue
			}

			shadowHosts := p.findShadowHosts(doc)
			// if len(shadowHosts) > 0 {
			// 	log.Printf("[captcha] Found %d shadow host nodes", len(shadowHosts))
			// }

			for _, host := range shadowHosts {
				for _, shadowRoot := range host.ShadowRoots {
					html, err := p.getOuterHTML(shadowRoot.NodeID)
					if err != nil {
						continue
					}

					if !strings.Contains(html, "challenges.cloudflare.com") {
						continue
					}

					log.Println("[captcha] Found Cloudflare challenge in shadow root")

					// Find the challenge iframe within the shadow root's children
					challengeNodeID := p.findChallengeIframe(shadowRoot)
					if challengeNodeID == 0 {
						continue // Maybe it hasn't rendered yet
					}

					// Verify it has dimensions before proceeding
					b, err := p.getBoxModelByNodeID(challengeNodeID)
					if err != nil || b.Width == 0 || b.Height == 0 {
						continue // Wait for it to render
					}

					log.Println("[captcha] Found challenge iframe")

					result := &CaptchaResult{
						Detected: true,
						Type:     "cloudflare_turnstile",
					}

					err = p.solveCloudflareTurnstile(challengeNodeID, host.NodeID)
					if err != nil {
						log.Printf("[captcha] Failed to solve: %v", err)
						result.Error = err
						return result, nil
					}

					result.Solved = true
					return result, nil
				}
			}
		}
	}
}

// ClickAt performs a coordinate-based mouse click at the given position.
func (p *Page) ClickAt(x, y float64) error {
	log.Printf("[captcha] Clicking at (%.2f, %.2f)", x, y)
	_, err := p.callSession("Input.dispatchMouseEvent", map[string]interface{}{
		"type": "mouseMoved",
		"x":    x,
		"y":    y,
	})
	if err != nil {
		return wrapError("click_at", err)
	}

	for _, typ := range []string{"mousePressed", "mouseReleased"} {
		_, err := p.callSession("Input.dispatchMouseEvent", map[string]interface{}{
			"type":       typ,
			"x":          x,
			"y":          y,
			"button":     "left",
			"clickCount": 1,
		})
		if err != nil {
			return wrapError("click_at", err)
		}
	}

	return nil
}

// getDocumentDeep returns the full DOM tree including shadow roots.
func (p *Page) getDocumentDeep() (*DOMNode, error) {
	result, err := p.callSession("DOM.getDocument", map[string]interface{}{
		"depth":  -1,
		"pierce": true,
	})
	if err != nil {
		return nil, err
	}

	var resp struct {
		Root *DOMNode `json:"root"`
	}
	if err := json.Unmarshal(result, &resp); err != nil {
		return nil, err
	}

	return resp.Root, nil
}

// getOuterHTML returns the outer HTML for a node by its node ID.
func (p *Page) getOuterHTML(nodeID int64) (string, error) {
	result, err := p.callSession("DOM.getOuterHTML", map[string]interface{}{
		"nodeId": nodeID,
	})
	if err != nil {
		return "", err
	}

	var resp struct {
		OuterHTML string `json:"outerHTML"`
	}
	if err := json.Unmarshal(result, &resp); err != nil {
		return "", err
	}

	return resp.OuterHTML, nil
}

// getBoxModelByNodeID returns the box model for a node by its node ID.
func (p *Page) getBoxModelByNodeID(nodeID int64) (*box, error) {
	result, err := p.callSession("DOM.getBoxModel", map[string]interface{}{
		"nodeId": nodeID,
	})
	if err != nil {
		return nil, err
	}

	var resp struct {
		Model struct {
			Content []float64 `json:"content"`
		} `json:"model"`
	}
	if err := json.Unmarshal(result, &resp); err != nil {
		return nil, err
	}

	if len(resp.Model.Content) < 8 {
		return nil, fmt.Errorf("invalid box model")
	}

	content := resp.Model.Content
	xCoords := []float64{content[0], content[2], content[4], content[6]}
	yCoords := []float64{content[1], content[3], content[5], content[7]}

	minX := min(xCoords...)
	maxX := max(xCoords...)
	minY := min(yCoords...)
	maxY := max(yCoords...)

	return &box{
		X:      minX,
		Y:      minY,
		Width:  maxX - minX,
		Height: maxY - minY,
	}, nil
}

// scrollIntoViewByNodeID scrolls a node into view by its node ID.
func (p *Page) scrollIntoViewByNodeID(nodeID int64) error {
	_, err := p.callSession("DOM.scrollIntoViewIfNeeded", map[string]interface{}{
		"nodeId": nodeID,
	})
	return err
}

// querySelectorByNodeID runs querySelector scoped to a specific node.
func (p *Page) querySelectorByNodeID(nodeID int64, selector string) (int64, error) {
	result, err := p.callSession("DOM.querySelector", map[string]interface{}{
		"nodeId":   nodeID,
		"selector": selector,
	})
	if err != nil {
		return 0, err
	}

	var resp struct {
		NodeID int64 `json:"nodeId"`
	}
	if err := json.Unmarshal(result, &resp); err != nil {
		return 0, err
	}

	return resp.NodeID, nil
}

// getPropertyValueByNodeID returns a JS property value (like "value") for a node.
func (p *Page) getPropertyValueByNodeID(nodeID int64, propertyName string) (string, error) {
	objResult, err := p.callSession("DOM.resolveNode", map[string]interface{}{
		"nodeId": nodeID,
	})
	if err != nil {
		return "", err
	}

	var obj struct {
		Object struct {
			ObjectID string `json:"objectId"`
		} `json:"object"`
	}
	if err := json.Unmarshal(objResult, &obj); err != nil {
		return "", err
	}

	fnResult, err := p.callSession("Runtime.callFunctionOn", map[string]interface{}{
		"objectId":            obj.Object.ObjectID,
		"functionDeclaration": fmt.Sprintf("function() { return this.%s || ''; }", propertyName),
		"returnByValue":       true,
	})
	if err != nil {
		return "", err
	}

	var fnResp struct {
		Result struct {
			Value string `json:"value"`
		} `json:"result"`
	}
	if err := json.Unmarshal(fnResult, &fnResp); err != nil {
		return "", err
	}

	return fnResp.Result.Value, nil
}

// findShadowHosts recursively walks the DOM tree and collects nodes that have shadow roots.
func (p *Page) findShadowHosts(node *DOMNode) []*DOMNode {
	if node == nil {
		return nil
	}

	var hosts []*DOMNode

	if len(node.ShadowRoots) > 0 {
		hosts = append(hosts, node)
	}

	for _, child := range node.Children {
		hosts = append(hosts, p.findShadowHosts(child)...)
	}

	for _, sr := range node.ShadowRoots {
		hosts = append(hosts, p.findShadowHosts(sr)...)
	}

	return hosts
}

// findChallengeIframe finds the Cloudflare challenge iframe within a shadow root node.
func (p *Page) findChallengeIframe(node *DOMNode) int64 {
	if node == nil {
		return 0
	}

	for _, child := range node.Children {
		if strings.EqualFold(child.NodeName, "IFRAME") {
			// Check if this iframe points to challenges.cloudflare.com
			html, err := p.getOuterHTML(child.NodeID)
			if err == nil && strings.Contains(html, "challenges.cloudflare.com") {
				// Check visibility: skip if display: none
				if isHidden(child) {
					continue
				}
				return child.NodeID
			}
		}
		// Recurse into children
		if found := p.findChallengeIframe(child); found != 0 {
			return found
		}
	}

	return 0
}

// isHidden checks if a node has display: none in its attributes.
func isHidden(node *DOMNode) bool {
	for i := 0; i+1 < len(node.Attributes); i += 2 {
		if node.Attributes[i] == "style" && strings.Contains(node.Attributes[i+1], "display: none") {
			return true
		}
	}
	return false
}

// solveCloudflareTurnstile clicks the Turnstile checkbox and polls for completion.
func (p *Page) solveCloudflareTurnstile(challengeNodeID int64, hostNodeID int64) error {
	const (
		timeout    = 15 * time.Second
		clickDelay = 5 * time.Second
	)

	log.Println("[captcha] Waiting for Cloudflare checkbox...")

	// Scroll the challenge into view
	if err := p.scrollIntoViewByNodeID(challengeNodeID); err != nil {
		log.Printf("[captcha] scroll error: %v", err)
		return fmt.Errorf("scroll into view: %w", err)
	}

	// Small delay for layout to settle
	time.Sleep(500 * time.Millisecond)

	b, err := p.getBoxModelByNodeID(challengeNodeID)
	if err != nil {
		return fmt.Errorf("failed to get box model: %w", err)
	}

	// Initial log
	log.Printf("[captcha] Initial checkbox dimensions: width=%.2f, height=%.2f", b.Width, b.Height)

	var clickX, clickY float64

	startTime := time.Now()
	selectors := []string{"input[name=cf-turnstile-response]", "input[name=cf_challenge_response]", "input[name=g-recaptcha-response]"}

	// Verify inputs exist before starting
	initialInputFound := false
	for _, sel := range selectors {
		nodeID, err := p.querySelectorByNodeID(hostNodeID, sel)
		if err == nil && nodeID != 0 {
			initialInputFound = true
			break
		}
	}

	if !initialInputFound {
		log.Println("[captcha] No challenge input elements found. Nothing to solve or already solved.")
		return nil
	}

	// Wait loop
	hasClicked := false
	for time.Since(startTime) < timeout {
		// Update box model to get latest dimensions
		b, err := p.getBoxModelByNodeID(challengeNodeID)
		if err == nil && b.Width > 0 && b.Height > 0 {
			// Click at 15% from left edge, center vertically
			clickX = b.X + b.Width*0.15
			clickY = b.Y + b.Height/2
		}

		// Check if input exists and has value
		foundAnyInput := false
		solved := false

		for _, sel := range selectors {
			inputNodeID, err := p.querySelectorByNodeID(hostNodeID, sel)
			if err == nil && inputNodeID != 0 {
				foundAnyInput = true

				// Check value using JS property
				val, err := p.getPropertyValueByNodeID(inputNodeID, "value")
				if err == nil && val != "" {
					log.Printf("[captcha] Input element %s has value. Success!", sel)
					solved = true
					break
				}

				// Also fallback to attribute just in case
				attrVal, _ := p.getPropertyValueByNodeID(inputNodeID, "getAttribute('value')")
				if attrVal != "" {
					log.Printf("[captcha] Input element %s has value attribute. Success!", sel)
					solved = true
					break
				}
			}
		}

		if solved {
			return nil
		}

		// Only assume success if it disappears AFTER we've clicked at least once
		if !foundAnyInput && hasClicked {
			log.Println("[captcha] All input elements disappeared. Assuming success.")
			return nil
		}

		if clickX > 0 && clickY > 0 {
			// Click the checkbox
			err := p.ClickAt(clickX, clickY)
			hasClicked = true
			if err != nil {
				if strings.Contains(err.Error(), "could not find position") {
					log.Println("[captcha] Checkbox disappeared after click. Assuming success.")
					return nil
				}
				return fmt.Errorf("error clicking checkbox: %w", err)
			}
		} else {
			log.Println("[captcha] Waiting for challenge dimensions to become non-zero...")
		}

		time.Sleep(clickDelay)
	}

	return ErrCaptchaNotSolved
}

// min returns the minimum of a slice
func min(vals ...float64) float64 {
	if len(vals) == 0 {
		return 0
	}
	m := vals[0]
	for _, v := range vals[1:] {
		if v < m {
			m = v
		}
	}
	return m
}

// max returns the maximum of a slice
func max(vals ...float64) float64 {
	if len(vals) == 0 {
		return 0
	}
	m := vals[0]
	for _, v := range vals[1:] {
		if v > m {
			m = v
		}
	}
	return m
}
