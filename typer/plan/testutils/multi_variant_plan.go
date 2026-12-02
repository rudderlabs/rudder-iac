package testutils

import "github.com/rudderlabs/rudder-iac/typer/plan"

// GetMultiVariantPlan returns a plan whose rules and custom type carry more
// than one variant. The reference plan cannot hold these: its single-variant
// goldens must stay byte-identical, and the Go generator, which accepts one
// variant only, generates the whole reference plan.
//
// An event or custom type with several variants is satisfied by choosing one
// case from each variant independently, plus the base properties.
func GetMultiVariantPlan() *plan.TrackingPlan {
	var (
		str = func(name, description string) plan.Property {
			return plan.Property{Name: name, Description: description, Types: []plan.PropertyType{plan.PrimitiveTypeString}}
		}
		// An enum discriminator lets the TypeScript default case exclude the
		// named cases; Exclude<string, ...> would leave it accepting any string.
		enum = func(name, description string, values ...any) plan.Property {
			return plan.Property{
				Name: name, Description: description,
				Types:  []plan.PropertyType{plan.PrimitiveTypeString},
				Config: &plan.PropertyConfig{Enum: values},
			}
		}
		integer = func(name, description string) plan.Property {
			return plan.Property{Name: name, Description: description, Types: []plan.PropertyType{plan.PrimitiveTypeInteger}}
		}
	)

	var (
		userID     = str("user_id", "ID of the user")
		osVersion  = str("os_version", "Operating system version")
		monitors   = integer("monitor_count", "Number of attached monitors")
		planTier   = enum("plan_tier", "Subscription tier", "pro", "free", "enterprise")
		seats      = integer("seats", "Licensed seats")
		trialDays  = integer("trial_days", "Days left in the trial")
		region     = enum("region", "Billing region", "eu", "us", "apac")
		vatID      = str("vat_id", "VAT registration number")
		usState    = str("us_state", "US state of the buyer")
		channel    = enum("channel", "Sales channel", "web", "app", "kiosk")
		appVersion = str("app_version", "App version")
		referrer   = str("referrer", "Referring page")
	)

	// A custom type with two variants, used as a property of the event below.
	checkoutContext := &plan.CustomType{
		Name:        "checkout_context",
		Description: "Checkout context with a region variant and a channel variant",
		Type:        plan.PrimitiveTypeObject,
		Schema: &plan.ObjectSchema{
			Properties: map[string]plan.PropertySchema{
				"region":  {Property: region, Required: true},
				"channel": {Property: channel, Required: true},
			},
		},
		Variants: []plan.Variant{
			{
				Type:          "discriminator",
				Discriminator: "region",
				Cases: []plan.VariantCase{
					{
						DisplayName: "EU",
						Match:       []any{"eu"},
						Schema: plan.ObjectSchema{Properties: map[string]plan.PropertySchema{
							"vat_id": {Property: vatID, Required: true},
						}},
					},
					{
						DisplayName: "US",
						Match:       []any{"us"},
						Schema: plan.ObjectSchema{Properties: map[string]plan.PropertySchema{
							"us_state": {Property: usState},
						}},
					},
				},
			},
			{
				Type:          "discriminator",
				Discriminator: "channel",
				Cases: []plan.VariantCase{
					{
						DisplayName: "Web",
						Match:       []any{"web"},
						Schema: plan.ObjectSchema{Properties: map[string]plan.PropertySchema{
							"referrer": {Property: referrer},
						}},
					},
					{
						DisplayName: "App",
						Match:       []any{"app"},
						Schema: plan.ObjectSchema{Properties: map[string]plan.PropertySchema{
							"app_version": {Property: appVersion, Required: true},
						}},
					},
				},
			},
		},
	}
	contextProp := plan.Property{
		Name:        "checkout_context",
		Description: "Context of the checkout",
		Types:       []plan.PropertyType{*checkoutContext},
	}

	deviceType := *ReferenceProperties["device_type"]

	deviceVariant := plan.Variant{
		Type:          "discriminator",
		Discriminator: "device_type",
		Cases: []plan.VariantCase{
			{
				DisplayName: "Mobile",
				Match:       []any{"mobile"},
				Description: "Mobile device",
				Schema: plan.ObjectSchema{Properties: map[string]plan.PropertySchema{
					"os_version": {Property: osVersion, Required: true},
				}},
			},
			{
				DisplayName: "Desktop",
				Match:       []any{"desktop"},
				Description: "Desktop device",
				Schema: plan.ObjectSchema{Properties: map[string]plan.PropertySchema{
					"monitor_count": {Property: monitors},
				}},
			},
		},
	}
	planVariant := plan.Variant{
		Type:          "discriminator",
		Discriminator: "plan_tier",
		Cases: []plan.VariantCase{
			{
				DisplayName: "Pro",
				Match:       []any{"pro"},
				Description: "Paid tier",
				Schema: plan.ObjectSchema{Properties: map[string]plan.PropertySchema{
					"seats": {Property: seats, Required: true},
				}},
			},
			{
				DisplayName: "Free",
				Match:       []any{"free"},
				Description: "Free tier",
				Schema:      plan.ObjectSchema{Properties: map[string]plan.PropertySchema{}},
			},
		},
		DefaultSchema: &plan.ObjectSchema{Properties: map[string]plan.PropertySchema{
			"trial_days": {Property: trialDays},
		}},
	}

	// Both variants of "Device Registered" list os_version. The device_type
	// variant requires it for mobile, the plan_tier variant lists it as
	// optional for pro and as required in its default case, so every
	// combination of requiredness shows up in one event.
	sharedDeviceVariant := plan.Variant{
		Type:          "discriminator",
		Discriminator: "device_type",
		Cases: []plan.VariantCase{
			{
				DisplayName: "Mobile",
				Match:       []any{"mobile"},
				Description: "Mobile device",
				Schema: plan.ObjectSchema{Properties: map[string]plan.PropertySchema{
					"os_version": {Property: osVersion, Required: true},
				}},
			},
			{
				DisplayName: "Desktop",
				Match:       []any{"desktop"},
				Description: "Desktop device",
				Schema:      plan.ObjectSchema{Properties: map[string]plan.PropertySchema{}},
			},
		},
	}
	sharedPlanVariant := plan.Variant{
		Type:          "discriminator",
		Discriminator: "plan_tier",
		Cases: []plan.VariantCase{
			{
				DisplayName: "Pro",
				Match:       []any{"pro"},
				Description: "Paid tier",
				Schema: plan.ObjectSchema{Properties: map[string]plan.PropertySchema{
					"os_version": {Property: osVersion},
					"seats":      {Property: seats, Required: true},
				}},
			},
			{
				DisplayName: "Free",
				Match:       []any{"free"},
				Description: "Free tier",
				Schema:      plan.ObjectSchema{Properties: map[string]plan.PropertySchema{}},
			},
		},
		DefaultSchema: &plan.ObjectSchema{Properties: map[string]plan.PropertySchema{
			"os_version": {Property: osVersion, Required: true},
		}},
	}

	// The pro case of "Seats Purchased" lists seats, which the base schema also
	// lists as optional. The case requires it, so choosing pro makes it required.
	baseSeatsPlanVariant := plan.Variant{
		Type:          "discriminator",
		Discriminator: "plan_tier",
		Cases: []plan.VariantCase{
			{
				DisplayName: "Pro",
				Match:       []any{"pro"},
				Description: "Paid tier",
				Schema: plan.ObjectSchema{Properties: map[string]plan.PropertySchema{
					"seats": {Property: seats, Required: true},
				}},
			},
			{
				DisplayName: "Free",
				Match:       []any{"free"},
				Description: "Free tier",
				Schema:      plan.ObjectSchema{Properties: map[string]plan.PropertySchema{}},
			},
		},
	}

	rules := []plan.EventRule{
		{
			Event: plan.Event{
				EventType:   plan.EventTypeTrack,
				Name:        "Checkout Started",
				Description: "A checkout began; device and plan vary independently",
			},
			Section: plan.IdentitySectionProperties,
			Schema: plan.ObjectSchema{Properties: map[string]plan.PropertySchema{
				"user_id":          {Property: userID, Required: true},
				"device_type":      {Property: deviceType, Required: true},
				"plan_tier":        {Property: planTier, Required: true},
				"checkout_context": {Property: contextProp, Required: true},
			}},
			Variants: []plan.Variant{deviceVariant, planVariant},
		},
		{
			// Only discriminators in the base schema: the payload has no
			// properties of its own outside the variants.
			Event: plan.Event{
				EventType:   plan.EventTypeTrack,
				Name:        "Subscription Changed",
				Description: "Variants are the only properties",
			},
			Section: plan.IdentitySectionProperties,
			Schema: plan.ObjectSchema{Properties: map[string]plan.PropertySchema{
				"device_type": {Property: deviceType, Required: true},
				"plan_tier":   {Property: planTier, Required: true},
			}},
			Variants: []plan.Variant{deviceVariant, planVariant},
		},
		{
			// Two variants list os_version, which is one property.
			Event: plan.Event{
				EventType:   plan.EventTypeTrack,
				Name:        "Device Registered",
				Description: "Two variants share the os_version property",
			},
			Section: plan.IdentitySectionProperties,
			Schema: plan.ObjectSchema{Properties: map[string]plan.PropertySchema{
				"user_id":     {Property: userID, Required: true},
				"device_type": {Property: deviceType, Required: true},
				"plan_tier":   {Property: planTier, Required: true},
			}},
			Variants: []plan.Variant{sharedDeviceVariant, sharedPlanVariant},
		},
		{
			// A case lists seats, which is also a base property.
			Event: plan.Event{
				EventType:   plan.EventTypeTrack,
				Name:        "Seats Purchased",
				Description: "A case lists a base property",
			},
			Section: plan.IdentitySectionProperties,
			Schema: plan.ObjectSchema{Properties: map[string]plan.PropertySchema{
				"user_id":     {Property: userID, Required: true},
				"device_type": {Property: deviceType, Required: true},
				"plan_tier":   {Property: planTier, Required: true},
				"seats":       {Property: seats},
			}},
			Variants: []plan.Variant{deviceVariant, baseSeatsPlanVariant},
		},
	}

	return &plan.TrackingPlan{
		Name:  "Multi Variant Plan",
		Rules: rules,
		Metadata: plan.PlanMetadata{
			TrackingPlanID:      "plan_multi_variant",
			TrackingPlanVersion: 1,
			URL:                 "https://app.rudderstack.com/trackingPlans/plan_multi_variant",
		},
	}
}

// GetMultiVariantConflictingPropertyPlan returns GetMultiVariantPlan with one
// change that no generator accepts: the plan_tier variant of the first event
// also lists os_version, but as an integer, while the device_type variant
// lists it as a string. The merged payload could not hold both types.
func GetMultiVariantConflictingPropertyPlan() *plan.TrackingPlan {
	p := GetMultiVariantPlan()
	rule := &p.Rules[0]

	planTier := rule.Variants[1]
	planTier.Cases = []plan.VariantCase{{
		Match: []any{"pro"},
		Schema: plan.ObjectSchema{Properties: map[string]plan.PropertySchema{
			"os_version": {Property: plan.Property{
				Name:  "os_version",
				Types: []plan.PropertyType{plan.PrimitiveTypeInteger},
			}},
		}},
	}}
	rule.Variants = []plan.Variant{rule.Variants[0], planTier}
	return p
}
