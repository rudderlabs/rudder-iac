package kotlin

import (
	"fmt"
	"maps"
	"sort"

	"github.com/rudderlabs/rudder-iac/typer/generator/core"
	"github.com/rudderlabs/rudder-iac/typer/plan"
)

// formatDiscriminatorValue formats a discriminator value based on its runtime type
// For multi-type properties, wraps the value in the appropriate sealed class constructor
func formatDiscriminatorValue(value any, property *plan.Property, kotlinType string) string {
	// Check if this is a multi-type property
	if len(property.Types) > 1 {
		return formatMultiTypeDiscriminatorValue(kotlinType, value)
	}

	return FormatKotlinLiteral(value)
}

// formatMultiTypeDiscriminatorValue wraps a discriminator value in the appropriate
// sealed class constructor for multi-type properties
func formatMultiTypeDiscriminatorValue(kotlinType string, value any) string {
	var subclassName string

	switch value.(type) {
	case bool:
		subclassName = "BooleanValue"
	case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64:
		subclassName = "IntegerValue"
	case float32, float64:
		subclassName = "NumberValue"
	case string:
		subclassName = "StringValue"
	default:
		// Fallback to StringValue
		subclassName = "StringValue"
	}

	formattedValue := FormatKotlinLiteral(value)

	return fmt.Sprintf("%s.%s(%s)", kotlinType, subclassName, formattedValue)
}

// addCustomTypeVariantTypes adds the types for a custom type with variants.
func addCustomTypeVariantTypes(
	ctx *KotlinContext,
	customType *plan.CustomType,
	nameRegistry *core.NameRegistry,
) error {
	className, err := getOrRegisterCustomTypeName(customType, nameRegistry)
	if err != nil {
		return err
	}

	return addVariantTypes(
		ctx,
		className,
		customType.Description,
		customType.Schema,
		customType.Variants,
		fmt.Sprintf("custom type %q", customType.Name),
		nameRegistry,
	)
}

// addEventRuleVariantTypes adds the types for an event rule with variants.
func addEventRuleVariantTypes(
	ctx *KotlinContext,
	rule *plan.EventRule,
	nameRegistry *core.NameRegistry,
) error {
	className, err := getOrRegisterEventDataClassName(rule, nameRegistry)
	if err != nil {
		return err
	}

	return addVariantTypes(
		ctx,
		className,
		rule.Event.Description,
		&rule.Schema,
		rule.Variants,
		fmt.Sprintf("event %q", rule.Event.Name),
		nameRegistry,
	)
}

// addVariantTypes adds the types for a rule or custom type with variants.
//
// One variant becomes one sealed class that holds the base properties in each
// of its subclasses. Several variants are satisfied independently, one case
// from each, so each gets its own sealed class named after its discriminator,
// and the type itself becomes a data class holding the base properties plus one
// field per variant. Its serializer merges all of them into one object. The
// sealed classes carry only their discriminator and case properties, so the
// base properties are not repeated in every subclass.
func addVariantTypes(
	ctx *KotlinContext,
	name string,
	comment string,
	baseSchema *plan.ObjectSchema,
	variants []plan.Variant,
	where string,
	nameRegistry *core.NameRegistry,
) error {
	if len(variants) == 0 {
		return fmt.Errorf("%s has no variants", where)
	}

	if len(variants) == 1 {
		sealedClass, err := createVariantSealedClass(name, comment, baseSchema, variants, nameRegistry, ctx.PackageName)
		if err != nil {
			return err
		}
		ctx.SealedClasses = append(ctx.SealedClasses, *sealedClass)
		return nil
	}

	if err := core.CheckVariantKeys(where, variants); err != nil {
		return err
	}

	// The wrapper carries the base properties; each variant sealed class
	// carries its discriminator and its cases' properties.
	ownBase := &plan.ObjectSchema{Properties: maps.Clone(baseSchema.Properties)}
	for _, v := range variants {
		delete(ownBase.Properties, v.Discriminator)
	}
	wrapper, err := createDataClass(name, core.WithSharedKeysNote(comment, variants), ownBase, nameRegistry, ctx.PackageName)
	if err != nil {
		return err
	}

	for i := range variants {
		v := &variants[i]

		sealedName, err := nameRegistry.RegisterName(
			"variant:"+name+":"+v.Discriminator, globalTypeScope, name+FormatClassName("", v.Discriminator))
		if err != nil {
			return err
		}

		// Each variant sees only its discriminator from the base schema.
		discSchema := &plan.ObjectSchema{Properties: map[string]plan.PropertySchema{}}
		discProp, hasDisc := baseSchema.Properties[v.Discriminator]
		if hasDisc {
			discSchema.Properties[v.Discriminator] = discProp
		}

		sealedClass, err := createVariantSealedClass(sealedName, "", discSchema, []plan.Variant{*v}, nameRegistry, ctx.PackageName)
		if err != nil {
			return err
		}
		ctx.SealedClasses = append(ctx.SealedClasses, *sealedClass)

		fieldName, err := getOrRegisterPropertyName(name, v.Discriminator, nameRegistry)
		if err != nil {
			return err
		}
		wrapper.Properties = append(wrapper.Properties, KotlinProperty{
			Name:       fieldName,
			SerialName: v.Discriminator,
			Type:       fmt.Sprintf("%s.%s", ctx.PackageName, sealedName),
			Comment:    discProp.Property.Description,
			Flatten:    true,
		})
	}

	ctx.DataClasses = append(ctx.DataClasses, *wrapper)
	return nil
}

// createVariantSealedClass creates a sealed class from a variant definition
func createVariantSealedClass(
	name string,
	comment string,
	baseSchema *plan.ObjectSchema,
	variants []plan.Variant,
	nameRegistry *core.NameRegistry,
	packageName string,
) (*KotlinSealedClass, error) {
	if len(variants) == 0 {
		return nil, fmt.Errorf("no variants provided")
	}

	// Several variants are split into one sealed class each by addVariantTypes.
	if len(variants) > 1 {
		return nil, fmt.Errorf("expected one variant for %q; got %d", name, len(variants))
	}

	variant := variants[0]

	// Create abstract discriminator property
	var abstractProperties []KotlinProperty
	if discriminatorProp, exists := baseSchema.Properties[variant.Discriminator]; exists {
		kotlinType, err := getOrRegisterPropertyTypeName(&discriminatorProp.Property, nameRegistry)
		if err != nil {
			return nil, err
		}

		dpn, err := getOrRegisterPropertyName(name, variant.Discriminator, nameRegistry)
		if err != nil {
			return nil, err
		}

		abstractProperties = append(abstractProperties, KotlinProperty{
			Name:       dpn,
			SerialName: variant.Discriminator,
			Type:       fmt.Sprintf("%s.%s", packageName, kotlinType),
			Comment:    discriminatorProp.Property.Description,
			Nullable:   false,
			Abstract:   true,
		})
	}

	var subclasses []KotlinSealedSubclass

	// Create a subclass for each match value in each case
	for _, variantCase := range variant.Cases {
		for _, matchValue := range plan.Float64Numbers(variantCase.Match) {
			subclass, err := createSealedSubclass(
				name,
				matchValue,
				variant.Discriminator,
				baseSchema,
				&variantCase.Schema,
				variantCase.Description,
				packageName,
				nameRegistry,
			)
			if err != nil {
				return nil, err
			}
			subclasses = append(subclasses, *subclass)
		}
	}

	// Always create a default subclass
	// If DefaultSchema is explicitly provided, use it; otherwise use an empty schema
	defaultSchema := variant.DefaultSchema
	if defaultSchema == nil {
		// Create an empty schema with no additional properties
		defaultSchema = &plan.ObjectSchema{
			Properties:           map[string]plan.PropertySchema{},
			AdditionalProperties: false,
		}
	}

	defaultSubclass, err := createSealedSubclass(
		name,
		nil,
		variant.Discriminator,
		baseSchema,
		defaultSchema,
		"Default case",
		packageName,
		nameRegistry,
	)
	if err != nil {
		return nil, err
	}
	subclasses = append(subclasses, *defaultSubclass)

	return &KotlinSealedClass{
		Name:              name,
		Comment:           comment,
		Properties:        abstractProperties,
		Subclasses:        subclasses,
		SerializeToObject: true,
	}, nil
}

// createSealedSubclass creates a sealed subclass for a specific match value
func createSealedSubclass(
	baseClassName string,
	matchValue any,
	discriminator string,
	baseSchema *plan.ObjectSchema,
	caseSchema *plan.ObjectSchema,
	comment string,
	packageName string,
	nameRegistry *core.NameRegistry,
) (*KotlinSealedSubclass, error) {
	// Format subclass name from match value
	var subclassName string
	if matchValue == nil {
		subclassName = "Default"
	} else {
		subclassName = formatSealedSubclassName(matchValue)
	}

	// Merge base and case properties
	constructorProps, bodyProps, err := mergeVariantSchemaProperties(
		baseClassName,
		baseSchema,
		caseSchema,
		discriminator,
		matchValue,
		packageName,
		nameRegistry,
	)
	if err != nil {
		return nil, err
	}

	// Determine if this should be a data class or regular class
	// Data classes require at least one constructor parameter
	isDataClass := len(constructorProps) > 0

	return &KotlinSealedSubclass{
		Name:           subclassName,
		Comment:        comment,
		Properties:     constructorProps,
		BodyProperties: bodyProps,
		IsDataClass:    isDataClass,
	}, nil
}

// mergeVariantSchemaProperties merges properties from base schema and case schema of a variant and a case.
// Depending on the presence of the discriminator property, it returns different sets of properties.
// constructorProperties are the properties that go in the constructor (non-override) of the subclass.
// bodyProperties are the properties that go in the body (override) of the subclass.
func mergeVariantSchemaProperties(
	baseClassName string,
	baseSchema *plan.ObjectSchema,
	caseSchema *plan.ObjectSchema,
	discriminatorProp string,
	discriminatorValue any,
	packageName string,
	nameRegistry *core.NameRegistry,
) ([]KotlinProperty, []KotlinProperty, error) {
	// Create merged property map
	merged := make(map[string]plan.PropertySchema)

	// Start with all base properties
	if baseSchema != nil {
		maps.Copy(merged, baseSchema.Properties)
	}

	// Add/override with case properties
	if caseSchema != nil {
		for name, casePropSchema := range caseSchema.Properties {
			if existing, exists := merged[name]; exists {
				// Property exists in both - use case's required status
				existing.Required = existing.Required || casePropSchema.Required
				merged[name] = existing
			} else {
				// New property from case
				merged[name] = casePropSchema
			}
		}
	}

	// Convert to sorted KotlinProperty array
	var sortedNames []string
	for name := range merged {
		sortedNames = append(sortedNames, name)
	}
	sort.Strings(sortedNames)

	var constructorProps []KotlinProperty
	var bodyProps []KotlinProperty

	for _, name := range sortedNames {
		propSchema := merged[name]

		// Special handling for discriminator property
		if name == discriminatorProp {
			kotlinType, err := getOrRegisterPropertyTypeName(&propSchema.Property, nameRegistry)
			if err != nil {
				return nil, nil, err
			}
			qualifiedType := fmt.Sprintf("%s.%s", packageName, kotlinType)

			var defaultValue string
			if discriminatorValue != nil {
				// Check if the property type is an enum
				if hasEnumConfig(propSchema.Property.Config) {
					// For enums, use the enum constant name (e.g., PropertyDeviceType.MOBILE)
					enumValueName, err := getOrRegisterEnumValue(
						kotlinType,
						discriminatorValue,
						nameRegistry,
					)
					if err != nil {
						return nil, nil, err
					}
					defaultValue = fmt.Sprintf("%s.%s", qualifiedType, enumValueName)
				} else {
					// For non-enum types, format based on the discriminator value's type
					// (handles both single-type and multi-type properties)
					defaultValue = formatDiscriminatorValue(discriminatorValue, &propSchema.Property, qualifiedType)
				}
			}

			propName, err := getOrRegisterPropertyName(baseClassName, name, nameRegistry)
			if err != nil {
				return nil, nil, err
			}

			// Discriminator goes in the body as an override property (or constructor for Default case)
			discProp := KotlinProperty{
				Name:       propName,
				SerialName: name,
				Type:       qualifiedType,
				Comment:    propSchema.Property.Description,
				Nullable:   false, // Discriminator is always required
				Default:    defaultValue,
				Override:   true, // Discriminator always overrides the abstract property
			}

			// For non-default cases (when discriminatorValue is set), put in body
			// For default case (when discriminatorValue is nil), put in constructor
			if discriminatorValue != nil {
				bodyProps = append(bodyProps, discProp)
			} else {
				constructorProps = append(constructorProps, discProp)
			}
		} else {
			// Regular property handling - always goes in constructor
			kotlinType, err := getOrRegisterPropertyTypeName(&propSchema.Property, nameRegistry)
			if err != nil {
				return nil, nil, err
			}

			propName, err := getOrRegisterPropertyName(baseClassName, name, nameRegistry)
			if err != nil {
				return nil, nil, err
			}

			prop := KotlinProperty{
				Name:       propName,
				SerialName: name,
				Type:       fmt.Sprintf("%s.%s", packageName, kotlinType),
				Comment:    propSchema.Property.Description,
				Nullable:   !propSchema.Required,
			}

			if !propSchema.Required {
				prop.Default = "null"
			}

			constructorProps = append(constructorProps, prop)
		}
	}

	return constructorProps, bodyProps, nil
}
