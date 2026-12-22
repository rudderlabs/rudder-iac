package testutils

import "github.com/rudderlabs/rudder-iac/typer/plan"

// GetUnsafeTextPlan returns a plan whose names, descriptions and enum values
// hold comment delimiters, a carriage return, a string template marker and a
// non-scalar. Generators must write all of it as inert comment text or as a
// quoted literal. Each field carries a distinct marker call so a test can tell
// which one leaked.
func GetUnsafeTextPlan() *plan.TrackingPlan {
	return &plan.TrackingPlan{
		Name: "Plan */ planName(); /*\rplanTail()",
		Metadata: plan.PlanMetadata{
			TrackingPlanID:      "tp_*/ planID(); /* ${planTemplate()}",
			TrackingPlanVersion: 1,
			URL:                 "https://example.com/*/ planURL(); /*\rurlTail()",
		},
		Rules: []plan.EventRule{
			{
				Event:   plan.Event{EventType: plan.EventTypeTrack, Name: "Evt{};eventIdent();var/**/x"},
				Section: plan.IdentitySectionProperties,
			},
			{
				Event: plan.Event{
					EventType:   plan.EventTypeTrack,
					Name:        "Event */ eventName(); /*\reventTail()",
					Description: "Desc */ eventDesc(); /*\rdescTail()",
				},
				Section: plan.IdentitySectionProperties,
				Schema: plan.ObjectSchema{
					Properties: map[string]plan.PropertySchema{
						"p:Int=propIdent();var/**/y": {
							Property: plan.Property{
								Name:  "p:Int=propIdent();var/**/y",
								Types: []plan.PropertyType{plan.PrimitiveTypeString},
							},
						},
						"mode": {
							Required: true,
							Property: plan.Property{
								Name:        "mode",
								Description: "Mode */ propDesc(); /*\rpropTail()",
								Types:       []plan.PropertyType{plan.PrimitiveTypeString},
								Config: &plan.PropertyConfig{
									Enum: []any{"on", "v=enumIdent();case/**/z", []any{"enumValue()"}, map[string]any{"k": "enumMap()"}},
								},
							},
						},
					},
				},
			},
		},
	}
}
