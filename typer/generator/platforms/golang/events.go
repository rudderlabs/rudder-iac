package golang

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/rudderlabs/rudder-iac/typer/generator/core"
	"github.com/rudderlabs/rudder-iac/typer/plan"
)

// skipWarning returns the warning rule is left out with, or "" when it is
// generated. An event type other than the five analytics-go sends, such as
// alias, is checked first, as in TypeScript and Swift. Otherwise the section
// must be one the event type takes, as on every platform: properties for
// track, page and screen, traits or context.traits for identify and group.
// The section check is ported from the Kotlin generator's
// validateEventRuleSection, and both warnings are Kotlin's, word for word.
func skipWarning(rule *plan.EventRule) string {
	var (
		event = rule.Event
		valid bool
	)
	switch event.EventType {
	case plan.EventTypeTrack, plan.EventTypePage, plan.EventTypeScreen:
		valid = rule.Section == plan.IdentitySectionProperties
	case plan.EventTypeIdentify, plan.EventTypeGroup:
		valid = rule.Section == plan.IdentitySectionTraits || rule.Section == plan.IdentitySectionContextTraits
	default:
		return fmt.Sprintf("unsupported event type: %q", event.EventType)
	}
	if valid {
		return ""
	}
	msg := fmt.Sprintf("invalid section %q for event type %q", rule.Section, event.EventType)
	if event.Name != "" {
		msg += fmt.Sprintf(" and event name %q", event.Name)
	}
	return msg + core.SectionHint(event.EventType)
}

// payloadNoun is what an event type's payload holds, which ends its type's
// name and names its conversion method: Traits for identify and group,
// Properties for the others.
func payloadNoun(t plan.EventType) string {
	if t == plan.EventTypeIdentify || t == plan.EventTypeGroup {
		return "Traits"
	}
	return "Properties"
}

// eventLabel names an event in doc comments: `the track event "Name"`, or
// "the identify event" for an event without a name.
func eventLabel(event plan.Event) string {
	label := fmt.Sprintf("the %s event", event.EventType)
	if event.Name != "" {
		label += " " + strconv.Quote(event.Name)
	}
	return label
}

// eventMethod returns the method name of rule r, which sends payload (nil
// when the rule's schema is empty and closed) through its event type's send
// helper. Only a track payload is required: the others may be nil, which
// sends none.
func eventMethod(packageName string, r eventRule, name string, payload *GoStruct) GoMethod {
	var (
		event = r.rule.Event
		track = event.EventType == plan.EventTypeTrack
		noun  = strings.ToLower(payloadNoun(event.EventType))
		m     = GoMethod{Name: name, Type: event.EventType, Payload: payload, Param: "props", Var: "p"}
		// args are the send helper's arguments before the payload.
		args  = []string{"identity"}
		notes []string
	)
	if noun == "traits" {
		m.Param, m.Var = "traits", "t"
	}
	switch event.EventType {
	case plan.EventTypeTrack:
		args = append(args, strconv.Quote(event.Name))
	case plan.EventTypePage, plan.EventTypeScreen:
		args = append(args, "name")
		m.Params = append(m.Params, "name string")
		m.Example = append(m.Example, `"Home"`)
		m.CategoryMode = categoryModeOf(r.schema.declared, r.schema.open)
		notes = append(notes, fmt.Sprintf(`name is the %s name; "" sends none.`, event.EventType))
	case plan.EventTypeGroup:
		args = append(args, "groupID")
		m.Params = append(m.Params, "groupID string")
		m.Example = append(m.Example, `"group-123"`)
	}
	send := func(value, mode string) string {
		a := append(slices.Clone(args), value)
		switch event.EventType {
		case plan.EventTypeIdentify:
			a = append(a, strconv.FormatBool(r.rule.Section == plan.IdentitySectionContextTraits))
		case plan.EventTypePage, plan.EventTypeScreen:
			a = append(a, mode)
		}
		return fmt.Sprintf("r.%s(%s, opts)", event.EventType, strings.Join(a, ", "))
	}
	m.Send, m.OnNil = send(m.Var, m.CategoryMode), send("nil", m.CategoryMode)

	summary := fmt.Sprintf("%s sends %s", name, eventLabel(event))
	switch {
	case payload == nil:
		summary += ", which has no " + noun
	case payload.MapAlias:
		notes = append(notes, m.Param+" may be nil; it is copied, so it can be reused after the call.")
	case payload.Variant != nil && track:
		m.OnNil = fmt.Sprintf(`fmt.Errorf("%%w: %s needs a %s case", ErrNilPayload)`, name, payload.Name)
		notes = append(notes, "props must hold one of the case structs; nil, including a nil pointer, returns ErrNilPayload.")
	case payload.Variant != nil:
		if m.CategoryMode != "" {
			m.Send = send(m.Var, m.Param+".categoryMode()")
		}
		notes = append(notes, fmt.Sprintf("%s may be nil, including a nil pointer, which sends no %s.", m.Param, noun))
	case !track:
		m.Pointer = true
		notes = append(notes, fmt.Sprintf("%s may be nil, which sends no %s.", m.Param, noun))
	}
	if payload != nil && noun == "traits" {
		notes = append(notes, traitsNote(event.EventType, r.rule.Section))
	}
	if m.CategoryMode != "" {
		notes = append(notes, categoryNote(event.EventType, m.CategoryMode, payload))
	}

	if payload != nil {
		var (
			typ     = payload.Name
			example = payload.Name
		)
		if payload.Variant != nil {
			example = payload.Variant.Implementations[0]
		}
		example = packageName + "." + example + "{ /* ... */ }"
		if m.Pointer {
			typ, example = "*"+typ, "&"+example
		}
		m.Params = append(m.Params, m.Param+" "+typ)
		m.Example = append(m.Example, example)
	}
	m.Doc = withDescription(strings.Join(append([]string{summary + "."}, notes...), " "), event.Description)
	return m
}

// traitsNote tells an identify or group method's caller which key of the
// message its traits are sent in, which the rule's section alone does not
// tell: group sends the message's traits from either section.
func traitsNote(t plan.EventType, section plan.IdentitySection) string {
	switch {
	case section != plan.IdentitySectionContextTraits:
		return "The traits are sent as the message's traits."
	case t == plan.EventTypeIdentify:
		return "The traits are sent as context.traits, where they win over the traits WithAnalyticsContext sets."
	}
	return "The traits are sent as the message's traits; context.traits holds the user's traits, not the group's."
}

// The categoryMode constants of the generated code.
const (
	categoryDeclared = "categoryDeclared"
	categoryOpen     = "categoryOpen"
	categoryClosed   = "categoryClosed"
)

// categoryModeOf returns the categoryMode constant of a page or screen
// payload schema with the declared keys: whether it declares category, as a
// field or a discriminator, and otherwise whether it is open.
func categoryModeOf(declared []string, open bool) string {
	switch {
	case slices.Contains(declared, "category"):
		return categoryDeclared
	case open:
		return categoryOpen
	}
	return categoryClosed
}

// categoryNote tells a page or screen method's caller what WithCategory does
// for its payload.
func categoryNote(t plan.EventType, mode string, payload *GoStruct) string {
	switch {
	case payload != nil && payload.Variant != nil:
		return "WithCategory is checked against the schema of the struct in props, or the base schema when props is nil."
	case mode == categoryOpen:
		return fmt.Sprintf("Use WithCategory to set the %s category.", t)
	case mode == categoryDeclared:
		return "This rule declares a category, so set it in props; WithCategory must equal it."
	}
	return "This rule neither declares a category nor accepts undeclared properties, so WithCategory fails with ErrCategoryConflict."
}

// addCategoryModes makes v a page or screen payload interface, whose structs
// each return the categoryMode of their own schema, the base merged with
// their branch.
func addCategoryModes(decls []GoDecl, v *GoVariant) {
	v.Category = true
	for _, d := range decls {
		if st := d.Struct; st != nil && st.Variant == v {
			st.CategoryMode = categoryModeOf(st.DeclaredKeys, st.Open)
		}
	}
}
