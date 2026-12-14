package source_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/rudderlabs/rudder-iac/api/client"
	esSource "github.com/rudderlabs/rudder-iac/api/client/event-stream/source"
	"github.com/rudderlabs/rudder-iac/api/internal/testutils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func boolPtr(b bool) *bool {
	return &b
}

func TestCreateSource(t *testing.T) {
	httpClient := testutils.NewMockHTTPClient(t, testutils.Call{
		Validate: func(req *http.Request) bool {
			expected := `{"externalId":"ext-123","name":"Test Source","type":"webhook","enabled":true}`
			return testutils.ValidateRequest(t, req, "POST", "/v2/event-stream-sources", expected)
		},
		ResponseStatus: 200,
		ResponseBody: `{
			"id": "src-123",
			"externalId": "ext-123",
			"name": "Test Source",
			"type": "webhook",
			"enabled": true
		}`,
	})

	c, err := client.New("test-token", client.WithHTTPClient(httpClient))
	require.NoError(t, err)

	eventStreamClient := esSource.NewRudderSourceStore(c)

	source := &esSource.CreateSourceRequest{
		ExternalID: "ext-123",
		Name:       "Test Source",
		Type:       "webhook",
		Enabled:    true,
	}

	created, err := eventStreamClient.Create(context.Background(), source)
	require.NoError(t, err)

	assert.Equal(t, &esSource.CreateUpdateSourceResponse{
		ID:         "src-123",
		ExternalID: "ext-123",
		Name:       "Test Source",
		Type:       "webhook",
		Enabled:    true,
	}, created)
	httpClient.AssertNumberOfCalls()
}

func TestUpdateSource(t *testing.T) {
	httpClient := testutils.NewMockHTTPClient(t, testutils.Call{
		Validate: func(req *http.Request) bool {
			expected := `{"name":"Updated Source","enabled":true}`
			return testutils.ValidateRequest(t, req, "PUT", "/v2/event-stream-sources/src-123", expected)
		},
		ResponseStatus: 200,
		ResponseBody: `{
			"id": "src-123",
			"externalId": "ext-123",
			"name": "Updated Source",
			"type": "webhook",
			"enabled": true
		}`,
	})

	c, err := client.New("test-token", client.WithHTTPClient(httpClient))
	require.NoError(t, err)

	eventStreamClient := esSource.NewRudderSourceStore(c)

	source := &esSource.UpdateSourceRequest{
		Name:    "Updated Source",
		Enabled: true,
	}

	updated, err := eventStreamClient.Update(context.Background(), "src-123", source)
	require.NoError(t, err)

	assert.Equal(t, &esSource.CreateUpdateSourceResponse{
		ID:         "src-123",
		ExternalID: "ext-123",
		Name:       "Updated Source",
		Type:       "webhook",
		Enabled:    true,
	}, updated)

	httpClient.AssertNumberOfCalls()
}

func TestDeleteSource(t *testing.T) {
	httpClient := testutils.NewMockHTTPClient(t, testutils.Call{
		Validate: func(req *http.Request) bool {
			return testutils.ValidateRequest(t, req, "DELETE", "/v2/event-stream-sources/src-123", "")
		},
		ResponseStatus: 204,
	})

	c, err := client.New("test-token", client.WithHTTPClient(httpClient))
	require.NoError(t, err)

	eventStreamClient := esSource.NewRudderSourceStore(c)

	err = eventStreamClient.Delete(context.Background(), "src-123")
	require.NoError(t, err)
	httpClient.AssertNumberOfCalls()
}

func TestGetSources(t *testing.T) {
	tests := []struct {
		name            string
		opts            []esSource.ListSourcesOption
		calls           []testutils.Call
		expectedSources []esSource.EventStreamSource
	}{
		{
			name: "single page",
			calls: []testutils.Call{
				{
					Validate: func(req *http.Request) bool {
						return testutils.ValidateRequest(t, req, "GET", "/v2/event-stream-sources", "")
					},
					ResponseStatus: 200,
					ResponseBody: `{
						"data": [
							{
								"id": "src-123",
								"externalId": "ext-123",
								"name": "Source 1",
								"writeKey": "wk-123",
								"type": "webhook",
								"enabled": true
							},
							{
								"id": "src-456",
								"externalId": "ext-456",
								"name": "Source 2",
								"type": "api",
								"enabled": false
							}
						],
						"paging": {
							"total": 2,
							"next": ""
						}
					}`,
				},
			},
			expectedSources: []esSource.EventStreamSource{
				{
					ID:         "src-123",
					ExternalID: "ext-123",
					Name:       "Source 1",
					WriteKey:   "wk-123",
					Type:       "webhook",
					Enabled:    true,
				},
				{
					ID:         "src-456",
					ExternalID: "ext-456",
					Name:       "Source 2",
					Type:       "api",
					Enabled:    false,
				},
			},
		},
		{
			name: "multiple pages",
			calls: []testutils.Call{
				{
					Validate: func(req *http.Request) bool {
						return testutils.ValidateRequest(t, req, "GET", "/v2/event-stream-sources", "")
					},
					ResponseStatus: 200,
					ResponseBody: `{
						"data": [
							{
								"id": "src-123",
								"externalId": "ext-123",
								"name": "Source 1",
								"type": "webhook",
								"enabled": true,
								"trackingPlan": {
									"id": "tp-123",
									"config": {
										"track": {
											"propagateViolations": true,
											"dropUnplannedEvents": true
										}
									}
								}
							}
						],
						"paging": {
							"total": 3,
							"next": "/v2/event-stream-sources?page=2"
						}
					}`,
				},
				{
					Validate: func(req *http.Request) bool {
						return testutils.ValidateRequest(t, req, "GET", "/v2/event-stream-sources?page=2", "")
					},
					ResponseStatus: 200,
					ResponseBody: `{
						"data": [
							{
								"id": "src-456",
								"externalId": "ext-456",
								"name": "Source 2",
								"type": "api",
								"enabled": false
							}
						],
						"paging": {
							"total": 3,
							"next": "/v2/event-stream-sources?page=3"
						}
					}`,
				},
				{
					Validate: func(req *http.Request) bool {
						return testutils.ValidateRequest(t, req, "GET", "/v2/event-stream-sources?page=3", "")
					},
					ResponseStatus: 200,
					ResponseBody: `{
						"data": [
							{
								"id": "src-789",
								"externalId": "ext-789",
								"name": "Source 3",
								"type": "mobile",
								"enabled": true
							}
						],
						"paging": {
							"total": 3,
							"next": ""
						}
					}`,
				},
			},
			expectedSources: []esSource.EventStreamSource{
				{
					ID:         "src-123",
					ExternalID: "ext-123",
					Name:       "Source 1",
					Type:       "webhook",
					Enabled:    true,
					TrackingPlan: &esSource.TrackingPlan{
						ID: "tp-123",
						Config: &esSource.TrackingPlanConfig{
							Track: &esSource.TrackConfig{
								EventTypeConfig: &esSource.EventTypeConfig{
									PropagateViolations: boolPtr(true),
								},
								DropUnplannedEvents: boolPtr(true),
							},
						},
					},
				},
				{
					ID:         "src-456",
					ExternalID: "ext-456",
					Name:       "Source 2",
					Type:       "api",
					Enabled:    false,
				},
				{
					ID:         "src-789",
					ExternalID: "ext-789",
					Name:       "Source 3",
					Type:       "mobile",
					Enabled:    true,
				},
			},
		},
		{
			// The filter survives paging because the server echoes it into the next link, which the client follows verbatim.
			name: "hasExternalId filter across pages",
			opts: []esSource.ListSourcesOption{esSource.WithSourcesHasExternalID(true)},
			calls: []testutils.Call{
				{
					Validate: func(req *http.Request) bool {
						return assert.Equal(t, "https://api.rudderstack.com/v2/event-stream-sources?hasExternalId=true", req.URL.String())
					},
					ResponseStatus: 200,
					ResponseBody: `{
						"data": [{"id": "src-123", "externalId": "ext-123", "name": "Source 1", "type": "webhook", "enabled": true}],
						"paging": {
							"total": 2,
							"next": "/v2/event-stream-sources?hasExternalId=true&page=2"
						}
					}`,
				},
				{
					Validate: func(req *http.Request) bool {
						return assert.Equal(t, "https://api.rudderstack.com/v2/event-stream-sources?hasExternalId=true&page=2", req.URL.String())
					},
					ResponseStatus: 200,
					ResponseBody: `{
						"data": [{"id": "src-456", "externalId": "ext-456", "name": "Source 2", "type": "api", "enabled": false}],
						"paging": {"total": 2, "next": ""}
					}`,
				},
			},
			expectedSources: []esSource.EventStreamSource{
				{ID: "src-123", ExternalID: "ext-123", Name: "Source 1", Type: "webhook", Enabled: true},
				{ID: "src-456", ExternalID: "ext-456", Name: "Source 2", Type: "api", Enabled: false},
			},
		},
		{
			name: "empty response",
			calls: []testutils.Call{
				{
					Validate: func(req *http.Request) bool {
						return testutils.ValidateRequest(t, req, "GET", "/v2/event-stream-sources", "")
					},
					ResponseStatus: 200,
					ResponseBody: `{
						"data": [],
						"paging": {
							"total": 0
						}
					}`,
				},
			},
			expectedSources: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			httpClient := testutils.NewMockHTTPClient(t, tt.calls...)

			c, err := client.New("test-token", client.WithHTTPClient(httpClient))
			require.NoError(t, err)

			eventStreamClient := esSource.NewRudderSourceStore(c)

			sources, err := eventStreamClient.GetSources(context.Background(), tt.opts...)
			require.NoError(t, err)

			assert.Equal(t, tt.expectedSources, sources)
			httpClient.AssertNumberOfCalls()
		})
	}
}

func TestSetExternalID(t *testing.T) {
	httpClient := testutils.NewMockHTTPClient(t, testutils.Call{
		Validate: func(req *http.Request) bool {
			expected := `{"externalId":"ext-123"}`
			return testutils.ValidateRequest(t, req, "PUT", "/v2/event-stream-sources/src-123/external-id", expected)
		},
		ResponseStatus: 200,
	})

	c, err := client.New("test-token", client.WithHTTPClient(httpClient))
	require.NoError(t, err)

	eventStreamClient := esSource.NewRudderSourceStore(c)

	err = eventStreamClient.SetExternalID(context.Background(), "src-123", "ext-123")
	require.NoError(t, err)

	httpClient.AssertNumberOfCalls()
}
