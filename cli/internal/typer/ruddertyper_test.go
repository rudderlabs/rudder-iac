package typer

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/rudderlabs/rudder-iac/typer/generator/core"
	"github.com/rudderlabs/rudder-iac/typer/plan"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// mockPlanProvider is a test implementation of PlanProvider
type mockPlanProvider struct{}

func (m *mockPlanProvider) GetTrackingPlan(ctx context.Context) (*plan.TrackingPlan, error) {
	return &plan.TrackingPlan{
		Name: "Test Tracking Plan",
		Rules: []plan.EventRule{
			{
				Event: plan.Event{
					EventType:   plan.EventTypeTrack,
					Name:        "TestEvent",
					Description: "Test event",
				},
				Section: plan.IdentitySectionProperties,
				Schema: plan.ObjectSchema{
					Properties:           make(map[string]plan.PropertySchema),
					AdditionalProperties: false,
				},
			},
		},
	}, nil
}

func TestRudderTyper_Generate(t *testing.T) {
	t.Run("Generate (table)", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name      string
			options   core.GenerateOptions
			expectErr bool
			wantErr   string
		}{
			{
				name: "valid kotlin generation",
				options: core.GenerateOptions{
					Platform:   "kotlin",
					OutputPath: "./output",
				},
				expectErr: false,
			},
			{
				name: "unsupported platform",
				options: core.GenerateOptions{
					Platform:   "unsupported",
					OutputPath: "./output",
				},
				expectErr: true,
				wantErr:   "unsupported platform: unsupported",
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()
				mockProvider := &mockPlanProvider{}
				rudderTyper := NewRudderTyper(mockProvider)

				// Create a temporary directory for output
				tempDir := t.TempDir()
				tt.options.OutputPath = tempDir

				err := rudderTyper.Generate(context.Background(), tt.options)

				if tt.expectErr {
					require.Error(t, err)
					if tt.wantErr != "" {
						assert.Contains(t, err.Error(), tt.wantErr)
					}
				} else {
					require.NoError(t, err)

					// Verify that expected files were created
					if tt.options.Platform == "kotlin" {
						expectedFile := filepath.Join(tempDir, "Main.kt")
						assert.FileExists(t, expectedFile, "Expected Main.kt file to be created")

						// Verify the file is not empty
						fileInfo, err := os.Stat(expectedFile)
						require.NoError(t, err)
						assert.Greater(t, fileInfo.Size(), int64(0), "Generated file should not be empty")
					}
				}
			})
		}
	})
}

type fixedPlanProvider struct{ plan *plan.TrackingPlan }

func (p fixedPlanProvider) GetTrackingPlan(context.Context) (*plan.TrackingPlan, error) {
	return p.plan, nil
}

// --strict fails a run that skips events, and only one that does: the Go
// generator also warns about enum values it leaves out of a property or a
// custom type, which never fails it.
func TestRudderTyper_GenerateStrict(t *testing.T) {
	var (
		enum = &plan.PropertyConfig{Enum: []any{"a", 1}}
		tier = plan.CustomType{Name: "tier", Type: plan.PrimitiveTypeInteger, Config: enum}
		kept = plan.EventRule{
			Event:   plan.Event{EventType: plan.EventTypeTrack, Name: "Kept"},
			Section: plan.IdentitySectionProperties,
			Schema: plan.ObjectSchema{Properties: map[string]plan.PropertySchema{
				"kind": {Property: plan.Property{Name: "kind", Types: []plan.PropertyType{plan.PrimitiveTypeInteger}, Config: enum}},
				"tier": {Property: plan.Property{Name: "tier", Types: []plan.PropertyType{tier}}},
			}},
		}
		alias    = plan.EventRule{Event: plan.Event{EventType: "alias"}, Section: plan.IdentitySectionProperties}
		identify = plan.EventRule{Event: plan.Event{EventType: plan.EventTypeIdentify}, Section: plan.IdentitySectionProperties}
	)

	tests := []struct {
		name      string
		rules     []plan.EventRule
		strict    bool
		wantErr   string
		wantFlags []bool // FailsStrict of each warning, in order
	}{
		{name: "strict with skipped events", rules: []plan.EventRule{kept, alias, identify}, strict: true, wantErr: "--strict: 2 event(s) skipped, no files written; see the warnings above", wantFlags: []bool{true, true, false, false}},
		{name: "strict with only other warnings", rules: []plan.EventRule{kept}, strict: true, wantFlags: []bool{false, false}},
		{name: "skipped events without strict", rules: []plan.EventRule{kept, alias, identify}, wantFlags: []bool{true, true, false, false}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var (
				flags    []bool
				warn     = core.Warn
				dir      = t.TempDir()
				previous = filepath.Join(dir, "ruddertyper.go")
			)
			core.Warn = func(w core.Warning) { flags = append(flags, w.FailsStrict) }
			t.Cleanup(func() { core.Warn = warn })
			require.NoError(t, os.WriteFile(previous, []byte("previous"), 0o644))

			err := NewRudderTyper(fixedPlanProvider{&plan.TrackingPlan{Name: "Plan", Rules: tt.rules}}).Generate(context.Background(), core.GenerateOptions{
				Platform:   "go",
				OutputPath: dir,
				Strict:     tt.strict,
			})

			// Every warning is printed, whether or not the run fails.
			assert.Equal(t, tt.wantFlags, flags)
			content, readErr := os.ReadFile(previous)
			require.NoError(t, readErr)
			if tt.wantErr != "" {
				assert.EqualError(t, err, tt.wantErr)
				assert.Equal(t, "previous", string(content), "a failed strict run must leave the previous output in place")
				return
			}
			require.NoError(t, err)
			assert.NotEqual(t, "previous", string(content))
		})
	}
}
