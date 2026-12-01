package swift_test

import (
	_ "embed"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/rudderlabs/rudder-iac/typer/generator/core"
	"github.com/rudderlabs/rudder-iac/typer/generator/platforms/swift"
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

func TestGenerateMultiVariantSharedProperty(t *testing.T) {
	files, err := (&swift.Generator{}).Generate(testutils.GetMultiVariantPlan(), core.GenerateOptions{
		RudderCLIVersion: "1.0.0",
	}, swift.SwiftOptions{})
	require.NoError(t, err)
	require.Len(t, files, 1)

	content := files[0].Content

	// Each variant's case struct keeps its own field for the shared property.
	assert.Contains(t, content, "public struct CaseMobile {\n        /// Type of device\n        public let deviceType: PropertyDeviceType = .mobile\n        /// Operating system version\n        public let osVersion: PropertyOsVersion\n")
	assert.Contains(t, content, "public struct CasePro {\n        /// Operating system version\n        public let osVersion: PropertyOsVersion?\n")

	// The wrapper merges the variants in order, so the later variant wins, and
	// its doc comment says so.
	assert.Contains(t, content, `Several variants list "os_version". Each variant keeps its own field, and the serialized properties take the value of the later variant when both set it`)
	assert.Contains(t, content, "props.merge(deviceType.toProperties()) { _, new in new }\n        props.merge(planTier.toProperties()) { _, new in new }")
}
