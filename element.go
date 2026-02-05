package cdp

import (
	"encoding/json"
	"fmt"
)

type Element struct {
	page     *Page
	selector string
	nodeID   int64
	objectID string
}

func (e *Element) Click() error {
	box, err := e.boundingBox()
	if err != nil {
		return err
	}

	x := box.X + box.Width/2
	y := box.Y + box.Height/2

	_, err = e.page.callSession("Input.dispatchMouseEvent", map[string]interface{}{
		"type": "mouseMoved",
		"x":    x,
		"y":    y,
	})
	if err != nil {
		return wrapError("click", err)
	}

	for _, typ := range []string{"mousePressed", "mouseReleased"} {
		_, err := e.page.callSession("Input.dispatchMouseEvent", map[string]interface{}{
			"type":       typ,
			"x":          x,
			"y":          y,
			"button":     "left",
			"clickCount": 1,
		})
		if err != nil {
			return wrapError("click", err)
		}
	}

	return nil
}

func (e *Element) Text() (string, error) {
	result, err := e.page.callSession("Runtime.callFunctionOn", map[string]interface{}{
		"objectId":            e.objectID,
		"functionDeclaration": "function() { return this.textContent; }",
		"returnByValue":       true,
	})
	if err != nil {
		return "", wrapError("text", err)
	}

	var resp struct {
		Result struct {
			Value string `json:"value"`
		} `json:"result"`
	}
	if err := json.Unmarshal(result, &resp); err != nil {
		return "", wrapError("text", err)
	}

	return resp.Result.Value, nil
}

func (e *Element) Attribute(name string) (string, error) {
	result, err := e.page.callSession("Runtime.callFunctionOn", map[string]interface{}{
		"objectId":            e.objectID,
		"functionDeclaration": fmt.Sprintf("function() { return this.getAttribute('%s'); }", name),
		"returnByValue":       true,
	})
	if err != nil {
		return "", wrapError("attribute", err)
	}

	var resp struct {
		Result struct {
			Value string `json:"value"`
		} `json:"result"`
	}
	if err := json.Unmarshal(result, &resp); err != nil {
		return "", wrapError("attribute", err)
	}

	return resp.Result.Value, nil
}

func (e *Element) ScrollIntoView() error {
	_, err := e.page.callSession("Runtime.callFunctionOn", map[string]interface{}{
		"objectId":            e.objectID,
		"functionDeclaration": "function() { this.scrollIntoView({block: 'center', inline: 'center'}); }",
	})
	if err != nil {
		return wrapError("scroll_into_view", err)
	}
	return nil
}

// Focus focuses the element.
func (e *Element) Focus() error {
	_, err := e.page.callSession("DOM.focus", map[string]interface{}{
		"nodeId": e.nodeID,
	})
	if err != nil {
		return wrapError("focus", err)
	}
	return nil
}

// Type types text into the element character by character.
// The element must be focusable (input, textarea, contenteditable).
func (e *Element) Type(text string) error {
	if err := e.Focus(); err != nil {
		return err
	}

	for _, char := range text {
		charStr := string(char)

		// keyDown
		_, err := e.page.callSession("Input.dispatchKeyEvent", map[string]interface{}{
			"type": "keyDown",
			"text": charStr,
		})
		if err != nil {
			return wrapError("type", err)
		}

		// char event (required for text to appear in input)
		_, err = e.page.callSession("Input.dispatchKeyEvent", map[string]interface{}{
			"type": "char",
			"text": charStr,
		})
		if err != nil {
			return wrapError("type", err)
		}

		// keyUp
		_, err = e.page.callSession("Input.dispatchKeyEvent", map[string]interface{}{
			"type": "keyUp",
			"text": charStr,
		})
		if err != nil {
			return wrapError("type", err)
		}
	}

	return nil
}

// Clear clears the element's value (for input/textarea elements).
func (e *Element) Clear() error {
	if err := e.Focus(); err != nil {
		return err
	}

	_, err := e.page.callSession("Runtime.callFunctionOn", map[string]interface{}{
		"objectId":            e.objectID,
		"functionDeclaration": "function() { this.value = ''; this.dispatchEvent(new Event('input', {bubbles: true})); }",
	})
	if err != nil {
		return wrapError("clear", err)
	}
	return nil
}

// Fill clears the element and types the given text.
func (e *Element) Fill(text string) error {
	if err := e.Clear(); err != nil {
		return err
	}
	return e.Type(text)
}

// Hover moves the mouse over the element.
func (e *Element) Hover() error {
	box, err := e.boundingBox()
	if err != nil {
		return err
	}

	x := box.X + box.Width/2
	y := box.Y + box.Height/2

	_, err = e.page.callSession("Input.dispatchMouseEvent", map[string]interface{}{
		"type": "mouseMoved",
		"x":    x,
		"y":    y,
	})
	if err != nil {
		return wrapError("hover", err)
	}

	return nil
}

type box struct {
	X      float64
	Y      float64
	Width  float64
	Height float64
}

func (e *Element) boundingBox() (*box, error) {
	if err := e.ScrollIntoView(); err != nil {
		return nil, err
	}

	result, err := e.page.callSession("DOM.getBoxModel", map[string]interface{}{
		"nodeId": e.nodeID,
	})
	if err != nil {
		return nil, wrapError("bounding_box", err)
	}

	var resp struct {
		Model struct {
			Content []float64 `json:"content"`
		} `json:"model"`
	}
	if err := json.Unmarshal(result, &resp); err != nil {
		return nil, wrapError("bounding_box", err)
	}

	if len(resp.Model.Content) < 8 {
		return nil, wrapError("bounding_box", fmt.Errorf("invalid box model"))
	}

	quad := resp.Model.Content
	return &box{
		X:      quad[0],
		Y:      quad[1],
		Width:  quad[2] - quad[0],
		Height: quad[5] - quad[1],
	}, nil
}
