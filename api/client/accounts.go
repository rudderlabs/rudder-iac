package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"time"
)

type Account struct {
	ID          string `json:"id,omitempty"`
	WorkspaceID string `json:"workspaceId"`
	ExternalID  string `json:"externalId,omitempty"`
	Name        string `json:"name"`
	Definition  struct {
		Name     string `json:"name"`
		Type     string `json:"type"`
		Category string `json:"category"`
	} `json:"definition"`
	Options   json.RawMessage `json:"options"`
	CreatedAt *time.Time      `json:"createdAt,omitempty"`
	UpdatedAt *time.Time      `json:"updatedAt,omitempty"`
}

type CreateAccountRequest struct {
	AccountDefinitionName string          `json:"accountDefinitionName"`
	Name                  string          `json:"name"`
	Options               json.RawMessage `json:"options"`
	Secret                json.RawMessage `json:"secret"`
	// ExternalID claims the account under a caller-owned id in the same call —
	// the backend sets it atomically with creation, so no separate SetExternalID
	// round trip. Omitted (webapp-created) accounts leave it empty.
	ExternalID string `json:"externalId,omitempty"`
}

// All fields are required — PUT is a full-state replace, so a missing field means
// "set to empty", not "leave unchanged". accountDefinitionName is immutable after
// creation and intentionally absent.
type UpdateAccountRequest struct {
	Name    string          `json:"name"`
	Options json.RawMessage `json:"options"`
	Secret  json.RawMessage `json:"secret"`
}

// PatchAccountRequest changes only the fields that are set, unlike
// UpdateAccountRequest, which replaces the whole account. Every field is
// omitted from the body when unset, so a rename sends only the name and leaves
// options and the secret untouched on the server.
type PatchAccountRequest struct {
	Name    *string         `json:"name,omitempty"`
	Options json.RawMessage `json:"options,omitempty"`
	Secret  json.RawMessage `json:"secret,omitempty"`
}

type accounts struct {
	*service
}

type ListAccountsOption func(*ListAccountsOptions)

func WithHasExternalID(hasExternalID bool) ListAccountsOption {
	return func(o *ListAccountsOptions) {
		o.HasExternalID = &hasExternalID
	}
}

type ListAccountsOptions struct {
	HasExternalID *bool
}

type AccountsPage struct {
	APIPage
	Accounts []Account `json:"data"`
}

func (s *accounts) Next(ctx context.Context, paging Paging) (*AccountsPage, error) {
	page := &AccountsPage{}
	ok, err := s.service.next(ctx, paging, page)
	if !ok {
		page = nil
	}
	return page, err
}

func (s *accounts) List(ctx context.Context, opts ...ListAccountsOption) (*AccountsPage, error) {
	page := &AccountsPage{}
	if err := s.list(ctx, page, opts...); err != nil {
		return nil, err
	}

	return page, nil
}

func (s *accounts) ListAll(ctx context.Context, opts ...ListAccountsOption) ([]Account, error) {
	var allAccounts []Account

	page, err := s.List(ctx, opts...)
	if err != nil {
		return nil, err
	}
	if page == nil {
		return allAccounts, nil
	}

	allAccounts = append(allAccounts, page.Accounts...)

	for {
		if page.Paging.Next == "" {
			break
		}
		page, err = s.Next(ctx, page.Paging)
		if err != nil {
			return nil, err
		}
		if page == nil {
			break
		}
		allAccounts = append(allAccounts, page.Accounts...)
	}

	return allAccounts, nil
}

func (s *accounts) Get(ctx context.Context, id string) (*Account, error) {
	response := &Account{}
	if err := s.get(ctx, id, response); err != nil {
		return nil, err
	}

	return response, nil
}

func (s *accounts) Create(ctx context.Context, account *CreateAccountRequest) (*Account, error) {
	response := &Account{}
	if err := s.create(ctx, account, response); err != nil {
		return nil, err
	}

	return response, nil
}

func (s *accounts) Update(ctx context.Context, id string, account *UpdateAccountRequest) (*Account, error) {
	response := &Account{}
	if err := s.update(ctx, id, account, response); err != nil {
		return nil, err
	}

	return response, nil
}

// Patch partially updates an account: PATCH /v2/accounts/{id}.
func (s *accounts) Patch(ctx context.Context, id string, req *PatchAccountRequest) (*Account, error) {
	data, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("marshalling account patch: %w", err)
	}

	res, err := s.client.Do(ctx, "PATCH", fmt.Sprintf("%s/%s", s.basePath, id), bytes.NewReader(data))
	if err != nil {
		return nil, err
	}

	account := &Account{}
	if err := json.Unmarshal(res, account); err != nil {
		return nil, fmt.Errorf("unmarshalling account patch response: %w", err)
	}
	return account, nil
}

// Rename changes only the account's display name.
func (s *accounts) Rename(ctx context.Context, id, name string) (*Account, error) {
	return s.Patch(ctx, id, &PatchAccountRequest{Name: &name})
}

func (s *accounts) Delete(ctx context.Context, id string) error {
	return s.service.delete(ctx, id)
}

func (s *accounts) SetExternalID(ctx context.Context, id, externalID string) error {
	path := fmt.Sprintf("%s/%s/external-id", s.basePath, id)
	data, err := json.Marshal(map[string]string{"externalId": externalID})
	if err != nil {
		return fmt.Errorf("marshalling external ID: %w", err)
	}
	_, err = s.client.Do(ctx, "PUT", path, bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("setting external ID: %w", err)
	}
	return nil
}

func (s *accounts) list(ctx context.Context, result interface{}, opts ...ListAccountsOption) error {
	options := &ListAccountsOptions{}
	for _, opt := range opts {
		opt(options)
	}

	path := s.basePath
	query := url.Values{}
	if options.HasExternalID != nil {
		query.Add("hasExternalId", strconv.FormatBool(*options.HasExternalID))
	}
	if len(query) > 0 {
		path = fmt.Sprintf("%s?%s", path, query.Encode())
	}

	_, err := s.next(ctx, Paging{Next: path}, result)
	return err
}
