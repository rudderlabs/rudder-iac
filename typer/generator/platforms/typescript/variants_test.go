package typescript

import (
	"testing"

	"github.com/rudderlabs/rudder-iac/typer/plan"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBuildVariantGroup_StringDiscriminator(t *testing.T) {
	baseSchema := &plan.ObjectSchema{
		Properties: map[string]plan.PropertySchema{
			"kind": {Property: plan.Property{Name: "kind", Types: []plan.PropertyType{plan.PrimitiveTypeString}}, Required: true},
		},
	}
	variant := &plan.Variant{
		Discriminator: "kind",
		Cases: []plan.VariantCase{
			{
				DisplayName: "Alpha",
				Match:       []any{"alpha"},
				Description: "The alpha case",
				Schema: plan.ObjectSchema{Properties: map[string]plan.PropertySchema{
					"score": {Property: plan.Property{Name: "score", Types: []plan.PropertyType{plan.PrimitiveTypeInteger}}, Required: true},
				}},
			},
			{
				DisplayName: "Beta",
				Match:       []any{"beta"},
				Description: "The beta case",
				Schema:      plan.ObjectSchema{Properties: map[string]plan.PropertySchema{}},
			},
		},
		DefaultSchema: &plan.ObjectSchema{Properties: map[string]plan.PropertySchema{
			"fallback": {Property: plan.Property{Name: "fallback", Types: []plan.PropertyType{plan.PrimitiveTypeBoolean}}},
		}},
	}

	group, err := buildVariantGroup("TestType", "Test variant", baseSchema, variant, newTestRegistry())
	require.NoError(t, err)

	assert.Equal(t, &TSVariantGroup{
		CaseInterfaces: []TSInterface{
			{
				Name:    "TestTypeCaseAlpha",
				Comment: "The alpha case",
				Properties: []TSInterfaceProperty{
					{Name: "kind", Type: `"alpha"`, SerialName: "kind"},
					{Name: "score", Type: "number", SerialName: "score"},
				},
			},
			{
				Name:    "TestTypeCaseBeta",
				Comment: "The beta case",
				Properties: []TSInterfaceProperty{
					{Name: "kind", Type: `"beta"`, SerialName: "kind"},
				},
			},
			{
				Name:    "TestTypeDefault",
				Comment: "Default case",
				Properties: []TSInterfaceProperty{
					{Name: "fallback", Type: "boolean", Optional: true, SerialName: "fallback"},
					{Name: "kind", Type: `Exclude<string, "alpha" | "beta">`, SerialName: "kind"},
				},
			},
		},
		UnionAlias: TSTypeAlias{
			Alias:   "TestType",
			Type:    "TestTypeCaseAlpha | TestTypeCaseBeta | TestTypeDefault",
			Comment: "Test variant",
		},
	}, group)
}

func TestBuildVariantGroup_BooleanDiscriminator(t *testing.T) {
	activeProp := plan.Property{Name: "active", Types: []plan.PropertyType{plan.PrimitiveTypeBoolean}}
	baseSchema := &plan.ObjectSchema{
		Properties: map[string]plan.PropertySchema{
			"active": {Property: activeProp, Required: true},
		},
	}
	variant := &plan.Variant{
		Discriminator: "active",
		Cases: []plan.VariantCase{
			{
				Match:       []any{true},
				Description: "Active user",
				Schema: plan.ObjectSchema{Properties: map[string]plan.PropertySchema{
					"email": {Property: plan.Property{Name: "email", Types: []plan.PropertyType{plan.PrimitiveTypeString}}, Required: true},
				}},
			},
			{
				Match:       []any{false},
				Description: "Inactive user",
				Schema: plan.ObjectSchema{Properties: map[string]plan.PropertySchema{
					"reason": {Property: plan.Property{Name: "reason", Types: []plan.PropertyType{plan.PrimitiveTypeString}}},
				}},
			},
		},
	}

	group, err := buildVariantGroup("UserAccess", "User access", baseSchema, variant, newTestRegistry())
	require.NoError(t, err)

	ifaceByName := make(map[string]TSInterface)
	for _, iface := range group.CaseInterfaces {
		ifaceByName[iface.Name] = iface
	}

	assert.Equal(t, TSInterface{
		Name:    "UserAccessCaseTrue",
		Comment: "Active user",
		Properties: []TSInterfaceProperty{
			{Name: "active", Type: "true", SerialName: "active"},
			{Name: "email", Type: "string", SerialName: "email"},
		},
	}, ifaceByName["UserAccessCaseTrue"])

	assert.Equal(t, TSInterface{
		Name:    "UserAccessCaseFalse",
		Comment: "Inactive user",
		Properties: []TSInterfaceProperty{
			{Name: "active", Type: "false", SerialName: "active"},
			{Name: "reason", Type: "string", Optional: true, SerialName: "reason"},
		},
	}, ifaceByName["UserAccessCaseFalse"])

	assert.Equal(t, TSInterface{
		Name:    "UserAccessDefault",
		Comment: "Default case",
		Properties: []TSInterfaceProperty{
			{Name: "active", Type: "Exclude<boolean, true | false>", SerialName: "active"},
		},
	}, ifaceByName["UserAccessDefault"], "default discriminator excludes covered values — both cases cover boolean exhaustively, so this resolves to never")

	assert.Equal(t, TSTypeAlias{
		Alias:   "UserAccess",
		Type:    "UserAccessCaseFalse | UserAccessCaseTrue | UserAccessDefault",
		Comment: "User access",
	}, group.UnionAlias)
}

func TestBuildVariantGroup_MultipleMatchValues(t *testing.T) {
	baseSchema := &plan.ObjectSchema{
		Properties: map[string]plan.PropertySchema{
			"mode": {Property: plan.Property{Name: "mode", Types: []plan.PropertyType{plan.PrimitiveTypeString}}, Required: true},
		},
	}
	variant := &plan.Variant{
		Discriminator: "mode",
		Cases: []plan.VariantCase{
			{
				Match:       []any{"fast", "turbo"},
				Description: "Fast modes",
				Schema:      plan.ObjectSchema{Properties: map[string]plan.PropertySchema{}},
			},
		},
	}

	group, err := buildVariantGroup("Config", "Config", baseSchema, variant, newTestRegistry())
	require.NoError(t, err)

	ifaceByName := make(map[string]TSInterface)
	for _, iface := range group.CaseInterfaces {
		ifaceByName[iface.Name] = iface
	}

	assert.Equal(t, TSInterface{
		Name:    "ConfigCaseFast",
		Comment: "Fast modes",
		Properties: []TSInterfaceProperty{
			{Name: "mode", Type: `"fast"`, SerialName: "mode"},
		},
	}, ifaceByName["ConfigCaseFast"])

	assert.Equal(t, TSInterface{
		Name:    "ConfigCaseTurbo",
		Comment: "Fast modes",
		Properties: []TSInterfaceProperty{
			{Name: "mode", Type: `"turbo"`, SerialName: "mode"},
		},
	}, ifaceByName["ConfigCaseTurbo"])

	assert.Contains(t, ifaceByName, "ConfigDefault")
}

func TestBuildVariantGroup_NoDefaultSchema(t *testing.T) {
	baseSchema := &plan.ObjectSchema{
		Properties: map[string]plan.PropertySchema{
			"kind": {Property: plan.Property{Name: "kind", Types: []plan.PropertyType{plan.PrimitiveTypeString}}, Required: true},
		},
	}
	variant := &plan.Variant{
		Discriminator: "kind",
		Cases: []plan.VariantCase{{
			Match:       []any{"a"},
			Description: "Case A",
			Schema:      plan.ObjectSchema{Properties: map[string]plan.PropertySchema{}},
		}},
	}

	group, err := buildVariantGroup("Foo", "", baseSchema, variant, newTestRegistry())
	require.NoError(t, err)

	ifaceByName := make(map[string]TSInterface)
	for _, iface := range group.CaseInterfaces {
		ifaceByName[iface.Name] = iface
	}

	assert.Equal(t, TSInterface{
		Name:    "FooDefault",
		Comment: "Default case",
		Properties: []TSInterfaceProperty{
			{Name: "kind", Type: `Exclude<string, "a">`, SerialName: "kind"},
		},
	}, ifaceByName["FooDefault"])
}

func TestBuildVariantGroup_CasePropertyOverridesRequired(t *testing.T) {
	baseSchema := &plan.ObjectSchema{
		Properties: map[string]plan.PropertySchema{
			"kind":  {Property: plan.Property{Name: "kind", Types: []plan.PropertyType{plan.PrimitiveTypeString}}, Required: true},
			"label": {Property: plan.Property{Name: "label", Types: []plan.PropertyType{plan.PrimitiveTypeString}}, Required: false},
		},
	}
	variant := &plan.Variant{
		Discriminator: "kind",
		Cases: []plan.VariantCase{{
			Match: []any{"special"},
			Schema: plan.ObjectSchema{Properties: map[string]plan.PropertySchema{
				"label": {Property: plan.Property{Name: "label", Types: []plan.PropertyType{plan.PrimitiveTypeString}}, Required: true},
			}},
		}},
	}

	group, err := buildVariantGroup("Item", "", baseSchema, variant, newTestRegistry())
	require.NoError(t, err)

	ifaceByName := make(map[string]TSInterface)
	for _, iface := range group.CaseInterfaces {
		ifaceByName[iface.Name] = iface
	}

	assert.Equal(t, TSInterface{
		Name: "ItemCaseSpecial",
		Properties: []TSInterfaceProperty{
			{Name: "kind", Type: `"special"`, SerialName: "kind"},
			{Name: "label", Type: "string", Optional: false, SerialName: "label"},
		},
	}, ifaceByName["ItemCaseSpecial"], "case upgrades base optional → required via OR")
}

func TestBuildVariantGroup_EnumDiscriminatorInDefault(t *testing.T) {
	enumProp := plan.Property{
		Name:  "device_type",
		Types: []plan.PropertyType{plan.PrimitiveTypeString},
		Config: &plan.PropertyConfig{
			Enum: []any{"mobile", "desktop"},
		},
	}
	baseSchema := &plan.ObjectSchema{
		Properties: map[string]plan.PropertySchema{
			"device_type": {Property: enumProp, Required: true},
		},
	}
	variant := &plan.Variant{
		Discriminator: "device_type",
		Cases: []plan.VariantCase{{
			Match:  []any{"mobile"},
			Schema: plan.ObjectSchema{Properties: map[string]plan.PropertySchema{}},
		}},
	}

	nr := newTestRegistry()
	_, err := getOrRegisterPropertyEnumName(&enumProp, nr)
	require.NoError(t, err)

	group, err := buildVariantGroup("Event", "", baseSchema, variant, nr)
	require.NoError(t, err)

	ifaceByName := make(map[string]TSInterface)
	for _, iface := range group.CaseInterfaces {
		ifaceByName[iface.Name] = iface
	}

	assert.Equal(t, TSInterface{
		Name:    "EventDefault",
		Comment: "Default case",
		Properties: []TSInterfaceProperty{
			{Name: "deviceType", Type: `Exclude<PropertyDeviceType, "mobile">`, SerialName: "device_type"},
		},
	}, ifaceByName["EventDefault"], "default narrows the enum alias to values no named case covers")

	assert.Equal(t, TSInterface{
		Name: "EventCaseMobile",
		Properties: []TSInterfaceProperty{
			{Name: "deviceType", Type: `"mobile"`, SerialName: "device_type"},
		},
	}, ifaceByName["EventCaseMobile"], "named case uses literal")
}

func TestBuildVariantGroup_MissingDiscriminator(t *testing.T) {
	baseSchema := &plan.ObjectSchema{
		Properties: map[string]plan.PropertySchema{
			"name": {Property: plan.Property{Name: "name", Types: []plan.PropertyType{plan.PrimitiveTypeString}}},
		},
	}
	variant := &plan.Variant{
		Discriminator: "kind",
		Cases:         []plan.VariantCase{{Match: []any{"a"}, Schema: plan.ObjectSchema{}}},
	}

	group, err := buildVariantGroup("Foo", "", baseSchema, variant, newTestRegistry())
	require.NoError(t, err, "missing discriminator is silently accepted, matching Kotlin")
	assert.Equal(t, "FooCaseA | FooDefault", group.UnionAlias.Type)
}

func TestFormatMatchValueForName(t *testing.T) {
	tests := []struct {
		input    any
		expected string
	}{
		{"search", "search"},
		{"mobile", "mobile"},
		{true, "True"},
		{false, "False"},
		{42, "42"},
		{3.14, "3.14"},
	}
	for _, tt := range tests {
		assert.Equal(t, tt.expected, formatMatchValueForName(tt.input))
	}
}

func TestFormatVariantCaseName(t *testing.T) {
	tests := []struct {
		parent   string
		match    any
		expected string
	}{
		{"CustomTypePageContext", "search", "CustomTypePageContextCaseSearch"},
		{"CustomTypeUserAccess", true, "CustomTypeUserAccessCaseTrue"},
		{"CustomTypeUserAccess", false, "CustomTypeUserAccessCaseFalse"},
		{"EventWithVariants", "mobile", "EventWithVariantsCaseMobile"},
	}
	for _, tt := range tests {
		assert.Equal(t, tt.expected, formatVariantCaseName(tt.parent, tt.match))
	}
}

func multiVariantFixture() (*plan.ObjectSchema, []plan.Variant) {
	str := plan.Property{Name: "p", Types: []plan.PropertyType{plan.PrimitiveTypeString}}
	base := &plan.ObjectSchema{Properties: map[string]plan.PropertySchema{
		"device": {Property: str, Required: true},
		"tier":   {Property: str, Required: true},
	}}
	variant := func(disc, match, own string) plan.Variant {
		return plan.Variant{
			Discriminator: disc,
			Cases: []plan.VariantCase{{
				Match:  []any{match},
				Schema: plan.ObjectSchema{Properties: map[string]plan.PropertySchema{own: {Property: str, Required: true}}},
			}},
		}
	}
	return base, []plan.Variant{variant("device", "mobile", "os"), variant("tier", "pro", "seats")}
}

func TestBuildVariantTypes_IntersectsOneUnionPerVariant(t *testing.T) {
	base, variants := multiVariantFixture()

	group, err := buildVariantTypes("Checkout", "Checkout event", base, variants, `event "Checkout"`, newTestRegistry())
	require.NoError(t, err)

	names := make([]string, 0, len(group.CaseInterfaces))
	for _, iface := range group.CaseInterfaces {
		names = append(names, iface.Name)
	}
	assert.Equal(t, []string{
		"CheckoutDeviceCaseMobile", "CheckoutDeviceDefault",
		"CheckoutTierCasePro", "CheckoutTierDefault",
	}, names)
	assert.Equal(t, []TSTypeAlias{
		{Alias: "CheckoutDevice", Type: "CheckoutDeviceCaseMobile | CheckoutDeviceDefault"},
		{Alias: "CheckoutTier", Type: "CheckoutTierCasePro | CheckoutTierDefault"},
	}, group.PartAliases)
	assert.Equal(t, TSTypeAlias{
		Alias:   "Checkout",
		Type:    "CheckoutDevice & CheckoutTier",
		Comment: "Checkout event",
	}, group.UnionAlias)
}

func TestBuildVariantTypes_SingleVariantKeepsParentName(t *testing.T) {
	base, variants := multiVariantFixture()

	group, err := buildVariantTypes("Checkout", "", base, variants[:1], `event "Checkout"`, newTestRegistry())
	require.NoError(t, err)

	assert.Empty(t, group.PartAliases)
	assert.Equal(t, "Checkout", group.UnionAlias.Alias)
	assert.Equal(t, "CheckoutCaseMobile | CheckoutDefault", group.UnionAlias.Type)
}

func interfaceByName(t *testing.T, group *TSVariantGroup, name string) TSInterface {
	t.Helper()
	for _, iface := range group.CaseInterfaces {
		if iface.Name == name {
			return iface
		}
	}
	require.Failf(t, "interface not found", "no case interface %q", name)
	return TSInterface{}
}

func TestBuildVariantTypes_SharedPropertyKeepsRequirednessPerCase(t *testing.T) {
	base, variants := multiVariantFixture()
	str := plan.Property{Name: "p", Types: []plan.PropertyType{plan.PrimitiveTypeString}}
	// os is required by the device case and optional in the tier case.
	variants[1].Cases[0].Schema.Properties["os"] = plan.PropertySchema{Property: str}

	group, err := buildVariantTypes("Checkout", "", base, variants, `event "Checkout"`, newTestRegistry())
	require.NoError(t, err)

	osOf := func(name string) TSInterfaceProperty {
		for _, p := range interfaceByName(t, group, name).Properties {
			if p.SerialName == "os" {
				return p
			}
		}
		require.Failf(t, "property not found", "no os in %q", name)
		return TSInterfaceProperty{}
	}
	assert.False(t, osOf("CheckoutDeviceCaseMobile").Optional)
	assert.True(t, osOf("CheckoutTierCasePro").Optional)
	assert.Equal(t, "CheckoutDevice & CheckoutTier", group.UnionAlias.Type)
}

func TestBuildVariantTypes_RejectsConflictingProperty(t *testing.T) {
	base, variants := multiVariantFixture()
	variants[1].Cases[0].Schema.Properties["os"] = plan.PropertySchema{
		Property: plan.Property{Name: "os", Types: []plan.PropertyType{plan.PrimitiveTypeInteger}},
	}

	_, err := buildVariantTypes("Checkout", "", base, variants, `event "Checkout"`, newTestRegistry())

	require.Error(t, err)
	assert.Contains(t, err.Error(), `property "os" is defined by variant "device" and variant "tier" with different types`)
}
