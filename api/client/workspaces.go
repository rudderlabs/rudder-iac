package client

import (
	"context"
	"encoding/json"
	"fmt"
)

type Workspace struct {
	ID           string  `json:"id"`
	Name         string  `json:"name"`
	Environment  string  `json:"environment"`
	Status       string  `json:"status"`
	Region       string  `json:"region"`
	DataPlaneURL *string `json:"dataPlaneURL,omitempty"`
}

type workspaces struct {
	client *Client
}

type workspaceResponse struct {
	Workspace *Workspace `json:"workspace"`
}

func (w *workspaces) GetByAuthToken(ctx context.Context) (*Workspace, error) {
	if w.client.discoverRegion {
		if err := w.client.ensureRegion(ctx); err != nil {
			return nil, err
		}
		w.client.regionMu.Lock()
		defer w.client.regionMu.Unlock()
		return w.client.discoveredWorkspace, nil
	}
	return w.getByAuthToken(ctx)
}

func (w *workspaces) getByAuthToken(ctx context.Context) (*Workspace, error) {
	res, err := w.client.do(ctx, "GET", "/v2/workspace", nil)
	if err != nil {
		return nil, err
	}

	response := &workspaceResponse{}
	if err := json.Unmarshal(res, response); err != nil {
		return nil, err
	}

	if response.Workspace == nil {
		return nil, fmt.Errorf("workspace is missing")
	}

	return response.Workspace, nil
}
