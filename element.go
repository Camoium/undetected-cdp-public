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
