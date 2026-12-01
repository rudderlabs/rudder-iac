package kotlin_test

import (
	_ "embed"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/rudderlabs/rudder-iac/typer/generator/core"
	"github.com/rudderlabs/rudder-iac/typer/generator/platforms/kotlin"
	"github.com/rudderlabs/rudder-iac/typer/plan/testutils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

//go:embed testdata/validator/src/main/kotlin/com/rudderstack/ruddertyper/Main.kt
var mainContent string

//go:embed testdata/validator/src/main/kotlin/com/rudderstack/ruddertyper/composeimmutable/Main.kt
var composeImmutableContent string

//go:embed testdata/validator/src/main/kotlin/com/rudderstack/ruddertyper/common/Main.kt
var commonContent string

//go:embed testdata/validator/src/main/kotlin/com/rudderstack/ruddertyper/multivariant/Main.kt
var multiVariantContent string

func TestGenerate(t *testing.T) {
	// Create a tracking plan with primitive custom types
	trackingPlan := testutils.GetReferenceTrackingPlan()

	generator := &kotlin.Generator{}
	files, err := generator.Generate(trackingPlan, core.GenerateOptions{
		RudderCLIVersion: "1.0.0",
	}, nil)

	assert.NoError(t, err)
	assert.Len(t, files, 1)
	assert.NotNil(t, files[0])
	assert.Equal(t, "Main.kt", files[0].Path)

	// Use go-cmp to provide a nice diff if the content doesn't match
	if diff := cmp.Diff(mainContent, files[0].Content); diff != "" {
		t.Errorf("Generated content does not match expected (-expected +actual):\n%s", diff)
	}
}

func TestGenerateWithCustomPackageName(t *testing.T) {
	trackingPlan := testutils.GetReferenceTrackingPlan()

	generator := &kotlin.Generator{}
	files, err := generator.Generate(trackingPlan, core.GenerateOptions{
		RudderCLIVersion: "1.0.0",
	}, kotlin.KotlinOptions{
		PackageName: "com.example.analytics",
	})

	assert.NoError(t, err)
	assert.Len(t, files, 1)
	assert.NotNil(t, files[0])
	assert.Equal(t, "Main.kt", files[0].Path)

	// Verify that the generated code has the custom package name
	assert.Contains(t, files[0].Content, "package com.example.analytics", "generated code should contain custom package name")
}

func TestGenerateWithInvalidPackageName(t *testing.T) {
	trackingPlan := testutils.GetReferenceTrackingPlan()

	generator := &kotlin.Generator{}
	_, err := generator.Generate(trackingPlan, core.GenerateOptions{
		RudderCLIVersion: "1.0.0",
	}, kotlin.KotlinOptions{
		PackageName: "Com.Example.Analytics", // Invalid: starts with uppercase letters
	})

	assert.Error(t, err, "should fail with invalid package name")
}

func TestGenerateWithCustomOutputFileName(t *testing.T) {
	trackingPlan := testutils.GetReferenceTrackingPlan()

	generator := &kotlin.Generator{}
	files, err := generator.Generate(trackingPlan, core.GenerateOptions{
		RudderCLIVersion: "1.0.0",
	}, kotlin.KotlinOptions{
		OutputFileName: "Events.kt",
	})

	assert.NoError(t, err)
	assert.Len(t, files, 1)
	assert.NotNil(t, files[0])
	assert.Equal(t, "Events.kt", files[0].Path)
}

// Snapshot is committed under the validator project so `make typer-kotlin-validate`
// compiles it against the stub androidx.compose.runtime.Immutable annotation.
func TestGenerateWithComposeImmutable(t *testing.T) {
	trackingPlan := testutils.GetReferenceTrackingPlan()

	generator := &kotlin.Generator{}
	files, err := generator.Generate(trackingPlan, core.GenerateOptions{
		RudderCLIVersion: "1.0.0",
	}, kotlin.KotlinOptions{
		PackageName:      "com.rudderstack.ruddertyper.composeimmutable",
		ComposeImmutable: true,
	})

	assert.NoError(t, err)
	assert.Len(t, files, 1)

	if diff := cmp.Diff(composeImmutableContent, files[0].Content); diff != "" {
		t.Errorf("Generated content does not match expected (-expected +actual):\n%s", diff)
	}
}

// The golden also sits in the validator project, but that project is a JVM module with the Kotlin
// SDK on its classpath, and JVM modules import kotlin.jvm implicitly. Compiling it there does not
// show that the file builds in common code. The assertions below pin the SDK-free promise textually.
func TestGenerateWithEmitCommon(t *testing.T) {
	trackingPlan := testutils.GetReferenceTrackingPlan()

	generator := &kotlin.Generator{}
	files, err := generator.Generate(trackingPlan, core.GenerateOptions{
		RudderCLIVersion: "1.0.0",
	}, kotlin.KotlinOptions{
		PackageName: "com.rudderstack.ruddertyper.common",
		Emit:        kotlin.EmitCommon,
	})

	require.NoError(t, err)
	require.Len(t, files, 1)

	assert.NotContains(t, files[0].Content, "com.rudderstack.sdk")
	assert.NotContains(t, files[0].Content, "RudderOption(")
	if diff := cmp.Diff(commonContent, files[0].Content); diff != "" {
		t.Errorf("Generated content does not match expected (-expected +actual):\n%s", diff)
	}
}

func TestGenerateWithInvalidEmit(t *testing.T) {
	trackingPlan := testutils.GetReferenceTrackingPlan()

	generator := &kotlin.Generator{}
	_, err := generator.Generate(trackingPlan, core.GenerateOptions{
		RudderCLIVersion: "1.0.0",
	}, kotlin.KotlinOptions{Emit: "models"})

	assert.ErrorContains(t, err, `invalid emit value "models"`)
}

func TestGenerateMultiVariant(t *testing.T) {
	files, err := (&kotlin.Generator{}).Generate(testutils.GetMultiVariantPlan(), core.GenerateOptions{
		RudderCLIVersion: "1.0.0",
	}, kotlin.KotlinOptions{PackageName: "com.rudderstack.ruddertyper.multivariant"})

	require.NoError(t, err)
	require.Len(t, files, 1)

	if diff := cmp.Diff(multiVariantContent, files[0].Content); diff != "" {
		t.Errorf("Generated content does not match expected (-expected +actual):\n%s\nRun 'make typer-kotlin-update-testdata' to update the golden files.", diff)
	}
}

func TestGenerateMultiVariantRejectsConflictingProperty(t *testing.T) {
	_, err := (&kotlin.Generator{}).Generate(testutils.GetMultiVariantConflictingPropertyPlan(), core.GenerateOptions{
		RudderCLIVersion: "1.0.0",
	}, kotlin.KotlinOptions{})

	require.Error(t, err)
	assert.Contains(t, err.Error(), `event "Checkout Started": property "os_version" is defined by variant "device_type" and variant "plan_tier" with different types`)
}

func TestGenerateMultiVariantSharedProperty(t *testing.T) {
	files, err := (&kotlin.Generator{}).Generate(testutils.GetMultiVariantPlan(), core.GenerateOptions{
		RudderCLIVersion: "1.0.0",
	}, kotlin.KotlinOptions{})
	require.NoError(t, err)
	require.Len(t, files, 1)

	content := files[0].Content

	// Each variant's sealed class keeps its own field for the shared property.
	assert.Contains(t, content, "data class CaseMobile(\n        /** Operating system version */\n        val osVersion: com.rudderstack.ruddertyper.PropertyOsVersion\n")
	assert.Contains(t, content, "data class CasePro(\n        /** Operating system version */\n        val osVersion: com.rudderstack.ruddertyper.PropertyOsVersion? = null,")

	// The wrapper has one field per variant, none for the shared property, and
	// its KDoc states which variant wins.
	assert.Contains(t, content, `Several variants list "os_version". Each variant keeps its own field, and the serialized properties take the value of the later variant when both set it`)
	assert.Contains(t, content, "data class TrackDeviceRegisteredProperties(")
	assert.Contains(t, content, "val deviceType: com.rudderstack.ruddertyper.TrackDeviceRegisteredPropertiesDeviceType,")
	assert.Contains(t, content, "val planTier: com.rudderstack.ruddertyper.TrackDeviceRegisteredPropertiesPlanTier\n)")
}
