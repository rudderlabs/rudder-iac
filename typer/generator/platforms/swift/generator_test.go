package swift_test

import (
	_ "embed"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/rudderlabs/rudder-iac/typer/generator/core"
	"github.com/rudderlabs/rudder-iac/typer/generator/platforms/swift"
	"github.com/rudderlabs/rudder-iac/typer/plan"
	"github.com/rudderlabs/rudder-iac/typer/plan/testutils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

//go:embed testdata/RudderTyper.swift
var rudderTyperSwift string

//go:embed testdata/MultiVariant.swift
var multiVariantSwift string

func TestGenerate(t *testing.T) {
	trackingPlan := testutils.GetReferenceTrackingPlan()

	generator := &swift.Generator{}
	files, err := generator.Generate(trackingPlan, core.GenerateOptions{
		RudderCLIVersion: "1.0.0",
	}, swift.SwiftOptions{})

	assert.NoError(t, err)
	assert.Len(t, files, 1)
	assert.NotNil(t, files[0])
	assert.Equal(t, "RudderTyper.swift", files[0].Path)

	if diff := cmp.Diff(rudderTyperSwift, files[0].Content); diff != "" {
		t.Errorf("generated content does not match testdata/RudderTyper.swift (-want +got):\n%s\nRun 'make typer-swift-update-testdata' to update the golden file.", diff)
	}
}

func TestGenerateWithCustomOutputFileName(t *testing.T) {
	trackingPlan := testutils.GetReferenceTrackingPlan()

	generator := &swift.Generator{}
	files, err := generator.Generate(trackingPlan, core.GenerateOptions{
		RudderCLIVersion: "1.0.0",
	}, swift.SwiftOptions{
		OutputFileName: "Analytics.swift",
	})

	assert.NoError(t, err)
	assert.Len(t, files, 1)
	assert.Equal(t, "Analytics.swift", files[0].Path)
}

func TestGenerateMultiVariant(t *testing.T) {
	files, err := (&swift.Generator{}).Generate(testutils.GetMultiVariantPlan(), core.GenerateOptions{
		RudderCLIVersion: "1.0.0",
	}, swift.SwiftOptions{})

	assert.NoError(t, err)
	assert.Len(t, files, 1)

	if diff := cmp.Diff(multiVariantSwift, files[0].Content); diff != "" {
		t.Errorf("generated content does not match testdata/MultiVariant.swift (-want +got):\n%s\nRun 'make typer-swift-update-testdata' to update the golden file.", diff)
	}
}

func TestGenerateMultiVariantRejectsConflictingProperty(t *testing.T) {
	_, err := (&swift.Generator{}).Generate(testutils.GetMultiVariantConflictingPropertyPlan(), core.GenerateOptions{
		RudderCLIVersion: "1.0.0",
	}, swift.SwiftOptions{})

	require.Error(t, err)
	assert.Contains(t, err.Error(), `event "Checkout Started": property "os_version" is defined by variant "device_type" and variant "plan_tier" with different types`)
}

func TestGenerateEscapesUnsafePlanText(t *testing.T) {
	files, err := (&swift.Generator{}).Generate(testutils.GetUnsafeTextPlan(), core.GenerateOptions{
		RudderCLIVersion: "1.0.0",
	}, swift.SwiftOptions{})
	require.NoError(t, err)
	require.Len(t, files, 1)

	content := files[0].Content
	// A raw carriage return ends a /// comment; string literals hold it as \r.
	assert.NotContains(t, content, "\r")
	for _, leaked := range []string{"= [enumValue()]", "= map[k:enumMap()]", "trackEvt{", "p:int=", "case v="} {
		assert.NotContains(t, content, leaked)
	}
	assert.Contains(t, content, "/// Tracking Plan: Plan */ planName(); /* planTail()")
}

func TestGenerateVariantNamesDoNotCollide(t *testing.T) {
	var (
		kind       = plan.Property{Name: "kind", Types: []plan.PropertyType{plan.PrimitiveTypeString}}
		kindSchema = plan.ObjectSchema{Properties: map[string]plan.PropertySchema{"kind": {Property: kind, Required: true}}}
	)
	trackingPlan := &plan.TrackingPlan{
		Name: "Variant Names",
		Rules: []plan.EventRule{{
			Event:   plan.Event{EventType: plan.EventTypeTrack, Name: "Shape Drawn"},
			Section: plan.IdentitySectionProperties,
			Schema:  kindSchema,
			Variants: []plan.Variant{{
				Type:          "discriminator",
				Discriminator: "kind",
				Cases: []plan.VariantCase{
					{Match: []any{"a-b"}, Schema: kindSchema},
					{Match: []any{"a_b"}, Schema: kindSchema},
					{Match: []any{"other"}, Schema: kindSchema},
					{Match: []any{"default"}, DisplayName: "Default", Schema: kindSchema},
				},
			}},
		}},
	}

	files, err := (&swift.Generator{}).Generate(trackingPlan, core.GenerateOptions{RudderCLIVersion: "1.0.0"}, swift.SwiftOptions{})
	require.NoError(t, err)
	require.Len(t, files, 1)

	content := files[0].Content
	for _, declaration := range []string{
		"case caseAB(CaseAB)", "case caseAB1(CaseAB1)", "case caseOther(CaseOther)", "case other(Default)",
		"public struct CaseAB {", "public struct CaseAB1 {", "public struct Default {", "public struct CaseDefault {",
	} {
		assert.Equal(t, 1, strings.Count(content, declaration), declaration)
	}
}
