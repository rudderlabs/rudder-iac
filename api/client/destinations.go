package client

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type DestinationTransformationLink struct {
	ID string `json:"id"`
}

type Destination struct {
	ID             string                         `json:"id,omitempty"`
	ExternalID     string                         `json:"externalId,omitempty"`
	Name           string                         `json:"name"`
	Type           string                         `json:"type"`
	Version        int64                          `json:"version,omitempty"`
	VersionInfo    *VersionInfo                   `json:"versionInfo,omitempty"`
	IsEnabled      bool                           `json:"enabled"`
	Config         json.RawMessage                `json:"config"`
	WorkspaceID    string                         `json:"workspaceId,omitempty"`
	CreatedAt      *time.Time                     `json:"createdAt,omitempty"`
	UpdatedAt      *time.Time                     `json:"updatedAt,omitempty"`
	Transformation *DestinationTransformationLink `json:"transformation,omitempty"`
}

// defaultDestinationVersion is the definition major a destination without a
// stored version runs on: config-backend's DEFAULT_MAJOR_VERSION, applied by
// Destination.resolveMajor.
const defaultDestinationVersion = 1

// UnmarshalJSON reads a missing or null version as defaultDestinationVersion.
// Destinations created before definitions were versioned store no version, and
// read as 0 they would match no registered definition: import would skip them
// and a managed one would fail every apply.
func (d *Destination) UnmarshalJSON(data []byte) error {
	type plain Destination
	var decoded plain
	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}
	if decoded.Version == 0 {
		decoded.Version = defaultDestinationVersion
	}
	*d = Destination(decoded)
	return nil
}

// VersionInfo is the lifecycle advisory the API attaches to a destination whose stored major is not
// its definition's current one: whether that major is still supported or already retired, how
// urgently the user should move, and where the upgrade is documented.
//
// Response only, and nil when the destination is already on the current major — absence is the "no
// advisory" signal, so there is no `action: none` on the wire and consumers should branch on the
// pointer rather than on a field value.
//
// The JSON tag on MigrationDocsURL is `migrationDocsUrl`: that is the key the control plane emits,
// and a Go-idiomatic `...URL` field name must not leak into the wire contract.
type VersionInfo struct {
	Status           string  `json:"status"`                   // supported | retired
	Action           string  `json:"action"`                   // upgrade_recommended | upgrade_required
	RetirementDate   *string `json:"retirementDate,omitempty"` // ISO date; set once a retirement is scheduled
	MigrationDocsURL *string `json:"migrationDocsUrl,omitempty"`
}

type destinations struct {
	*service
}

type DestinationsPage struct {
	APIPage
	Destinations []Destination `json:"destinations"`
}

type ListDestinationsOption func(*ListDestinationsOptions)

func WithDestinationsHasExternalID(hasExternalID bool) ListDestinationsOption {
	return func(o *ListDestinationsOptions) {
		o.HasExternalID = &hasExternalID
	}
}

type ListDestinationsOptions struct {
	HasExternalID *bool
}

type DestinationTransformation struct {
	DestinationID    string    `json:"destinationId"`
	TransformationID string    `json:"transformationId"`
	CreatedAt        time.Time `json:"createdAt"`
	UpdatedAt        time.Time `json:"updatedAt"`
}

func (s *destinations) transformationPath(destinationID string) string {
	return strings.Join([]string{s.basePath, destinationID, "transformation"}, "/")
}

func (s *destinations) ConnectTransformation(ctx context.Context, destinationID, transformationID string) (*DestinationTransformation, error) {
	body, err := json.Marshal(map[string]string{"transformationId": transformationID})
	if err != nil {
		return nil, err
	}

	res, err := s.client.Do(ctx, "PUT", s.transformationPath(destinationID), bytes.NewReader(body))
	if err != nil {
		return nil, err
	}

	result := &DestinationTransformation{}
	if err = json.Unmarshal(res, result); err != nil {
		return nil, err
	}

	return result, nil
}

func (s *destinations) DisconnectTransformation(ctx context.Context, destinationID string) error {
	_, err := s.client.Do(ctx, "DELETE", s.transformationPath(destinationID), nil)
	if err != nil {
		return fmt.Errorf("disconnecting transformation from destination: %w", err)
	}
	return nil
}

func (s *destinations) GetTransformation(ctx context.Context, destinationID string) (*DestinationTransformation, error) {
	res, err := s.client.Do(ctx, "GET", s.transformationPath(destinationID), nil)
	if err != nil {
		var apiError *APIError

		if errors.As(err, &apiError) && apiError.HTTPStatusCode == 404 {
			return nil, ErrResourceNotFound
		}
		return nil, err
	}

	result := &DestinationTransformation{}
	if err = json.Unmarshal(res, result); err != nil {
		return nil, err
	}

	return result, nil
}

func (s *destinations) Next(ctx context.Context, paging Paging) (*DestinationsPage, error) {
	page := &DestinationsPage{}
	ok, err := s.service.next(ctx, paging, page)
	if !ok {
		page = nil
	}
	return page, err
}

func (s *destinations) List(ctx context.Context, opts ...ListDestinationsOption) (*DestinationsPage, error) {
	page := &DestinationsPage{}
	if err := s.list(ctx, page, opts...); err != nil {
		return nil, err
	}

	return page, nil
}

func (s *destinations) list(ctx context.Context, result interface{}, opts ...ListDestinationsOption) error {
	options := &ListDestinationsOptions{}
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

func (s *destinations) Get(ctx context.Context, id string) (*Destination, error) {
	response := struct{ Destination *Destination }{}
	if err := s.get(ctx, id, &response); err != nil {
		return nil, err
	}

	return response.Destination, nil
}

func (s *destinations) Create(ctx context.Context, destination *Destination) (*Destination, error) {
	// copy input and remove fields that should not be in request body without modifying input
	dst := *destination
	dst.ID = ""
	// Response-only: a caller that read a destination and passed it straight back would otherwise
	// echo the server's own advisory into the request body.
	dst.VersionInfo = nil

	response := struct{ Destination *Destination }{}
	if err := s.create(ctx, &dst, &response); err != nil {
		return nil, err
	}

	return response.Destination, nil
}

func (s *destinations) Update(ctx context.Context, destination *Destination) (*Destination, error) {
	// copy input and remove ID from request body without modifying input
	dst := *destination
	dst.ID = ""
	dst.ExternalID = ""
	// Response-only — see Create.
	dst.VersionInfo = nil

	response := struct{ Destination *Destination }{}
	if err := s.update(ctx, destination.ID, &dst, &response); err != nil {
		return nil, err
	}

	return response.Destination, nil
}

func (s *destinations) Delete(ctx context.Context, id string) error {
	return s.service.delete(ctx, id)
}

func (s *destinations) GetAll(ctx context.Context, opts ...ListDestinationsOption) ([]Destination, error) {
	var all []Destination

	page, err := s.List(ctx, opts...)
	if err != nil {
		return nil, fmt.Errorf("listing destinations: %w", err)
	}

	for page != nil {
		all = append(all, page.Destinations...)
		page, err = s.Next(ctx, page.Paging)
		if err != nil {
			return nil, fmt.Errorf("fetching next destinations page: %w", err)
		}
	}
	return all, nil
}

func (s *destinations) SetExternalID(ctx context.Context, id string, externalID string) error {
	body, err := json.Marshal(map[string]string{"externalId": externalID})
	if err != nil {
		return fmt.Errorf("marshalling set external ID request: %w", err)
	}

	path := fmt.Sprintf("%s/%s/external-id", s.basePath, id)
	if _, err = s.client.Do(ctx, "PUT", path, bytes.NewReader(body)); err != nil {
		return fmt.Errorf("setting external ID for destination: %w", err)
	}

	return nil
}
