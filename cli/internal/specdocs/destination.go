package specdocs

import (
	"fmt"
	"slices"
	"strings"

	"github.com/rudderlabs/rudder-iac/cli/internal/provider/rules/funcs"
	"github.com/rudderlabs/rudder-iac/cli/internal/providers/destination"
	"github.com/rudderlabs/rudder-iac/cli/internal/providers/destination/definitions"
	"github.com/rudderlabs/rudder-iac/cli/internal/providers/destination/definitions/builtin"
	"github.com/rudderlabs/rudder-iac/cli/internal/providers/destination/definitions/common"
	"github.com/rudderlabs/rudder-iac/cli/internal/secret"
	"github.com/rudderlabs/rudder-iac/cli/internal/varsubst"
)

// listIndex stands in for a list item's index in a secret's variable name,
// which is only known once the spec writes the list.
const listIndex = "<N>"

// DestinationDoc documents one destination type for one definition version.
type DestinationDoc struct {
	SchemaVersion     int    `json:"schemaVersion"`
	CLIVersion        string `json:"cliVersion"`
	Type              string `json:"type"`
	DisplayName       string `json:"displayName"`
	APIType           string `json:"apiType"`
	DefinitionVersion int64  `json:"definitionVersion"`
	Verified          bool   `json:"verified"`
	// Enable lists the environment variables an unverified type needs.
	Enable map[string]string `json:"enable,omitempty"`
	// Source is the source the document was narrowed to.
	Source *SourceRef `json:"source,omitempty"`
	// ConnectionModes is keyed by source token.
	ConnectionModes  map[string]ConnectionModes `json:"connectionModes"`
	SecretKeys       []string                   `json:"secretKeys"`
	Fields           []Field                    `json:"fields"`
	Patterns         map[string]Pattern         `json:"patterns"`
	CustomValidators []string                   `json:"customValidators"`
	// SpecTemplate is a destination spec holding the keys every spec of this
	// type needs, present when the document names both a source and an ID:
	// the required keys, the keys the connection mode needs, and the keys a
	// requiredIf or requiredUnless rule requires once the defaults apply. It
	// validates once its nulls are filled, with two exceptions its first lines
	// state as a YAML comment: a value the caller fills in can trigger another
	// key's requiredIf, requiredUnless or requiredWith rule, and a custom
	// validator can require a key under conditions only its Go code states.
	// postgres and snowflake do the latter when use_rudder_storage is false.
	SpecTemplate string `json:"specTemplate,omitempty"`
}

// SourceRef is a source spec type and the token it connects as.
type SourceRef struct {
	Type  string `json:"type"`
	Token string `json:"token"`
}

// ConnectionModes are the modes a source token may connect in, and the keys
// each mode requires.
type ConnectionModes struct {
	Modes        []string            `json:"modes"`
	RequiredKeys map[string][]string `json:"requiredKeys"`
}

// Field is one config key. In Key, "[]" marks the items of a list and
// "<sourceToken>" a key of a map keyed by source token, such as
// consent_management.<sourceToken>[].provider. Required holds only for
// top-level keys; a nested key's own required rule applies once its parent
// block or list item is written, which RequiredWhenParentPresent says. Unique
// says no two items of the enclosing list may hold the same value. Var is a
// secret's variable name and Slot the text a spec writes for it; in both,
// "<N>" stands for the item's zero-based index in a list on the key's path,
// so item 0 of headers[].to is SHOP_HEADERS_0_TO.
type Field struct {
	Key                       string      `json:"key"`
	Type                      string      `json:"type"`
	Required                  bool        `json:"required,omitempty"`
	RequiredWhenParentPresent bool        `json:"requiredWhenParentPresent,omitempty"`
	RequiredIf                []Condition `json:"requiredIf,omitempty"`
	RequiredUnless            []Condition `json:"requiredUnless,omitempty"`
	RequiredWith              []string    `json:"requiredWith,omitempty"`
	ExcludedWith              []string    `json:"excludedWith,omitempty"`
	ExcludedIf                []Condition `json:"excludedIf,omitempty"`
	CheckedBy                 []string    `json:"checkedBy,omitempty"`
	Enum                      []any       `json:"enum,omitempty"`
	OpenEnum                  bool        `json:"openEnum,omitempty"`
	Default                   any         `json:"default,omitempty"`
	DefaultRequiresParent     bool        `json:"defaultRequiresParent,omitempty"`
	Pattern                   string      `json:"pattern,omitempty"`
	AcceptsTemplate           bool        `json:"acceptsTemplate,omitempty"`
	Min                       *int        `json:"min,omitempty"`
	Max                       *int        `json:"max,omitempty"`
	OnlyForSourceTypes        []string    `json:"onlyForSourceTypes,omitempty"`
	Secret                    bool        `json:"secret,omitempty"`
	Unique                    bool        `json:"unique,omitempty"`
	Var                       string      `json:"var,omitempty"`
	Slot                      string      `json:"slot,omitempty"`
}

// Condition is one key and value of a requiredIf, requiredUnless or excludedIf
// rule. requiredIf and excludedIf apply when every condition holds,
// requiredUnless unless any does.
type Condition struct {
	Key   string `json:"key"`
	Value any    `json:"value"`
}

type Pattern struct {
	Regex   string `json:"regex"`
	Reject  string `json:"reject,omitempty"`
	Message string `json:"message"`
}

// DestinationList lists the destination types.
type DestinationList struct {
	SchemaVersion int                  `json:"schemaVersion"`
	CLIVersion    string               `json:"cliVersion"`
	Destinations  []DestinationSummary `json:"destinations"`
}

// DestinationSummary is one type in the listing. Verified, Enable and
// SourceTypes describe its default definition version: the latest verified
// version, or the latest version if none is verified. Other versions can have
// different verification status or source tokens. SourceTypes holds connection
// tokens, not source spec types; `docs source` maps one to the other.
type DestinationSummary struct {
	Type               string            `json:"type"`
	DisplayName        string            `json:"displayName"`
	APIType            string            `json:"apiType"`
	DefinitionVersions []int64           `json:"definitionVersions"`
	DefaultVersion     int64             `json:"defaultVersion"`
	Verified           bool              `json:"verified"`
	SourceTypes        []string          `json:"sourceTypes"`
	Enable             map[string]string `json:"enable,omitempty"`
}

// Destinations documents the definitions of a registry. The registry should
// hold the unverified definitions too, so every compiled type can be read.
type Destinations struct {
	registry *definitions.Registry
}

// NewDestinations documents registry, marking each definition verified as
// the builtin table does.
func NewDestinations(registry *definitions.Registry) *Destinations {
	return &Destinations{registry: registry}
}

// ListOptions narrow the listing.
type ListOptions struct {
	CLIVersion string
	// Source keeps only the types that accept this source spec type. Nil
	// keeps every type. An empty string is not a source type, so it fails
	// like any other unknown source.
	Source *string
}

// List lists every type, describing its default definition version.
func (d *Destinations) List(opts ListOptions) (DestinationList, error) {
	var token string
	if opts.Source != nil {
		ref, err := resolveSource(*opts.Source)
		if err != nil {
			return DestinationList{}, err
		}
		token = ref.Token
	}

	list := DestinationList{
		SchemaVersion: SchemaVersion,
		CLIVersion:    opts.CLIVersion,
		Destinations:  []DestinationSummary{},
	}
	for _, destType := range d.registry.SupportedTypes() {
		versions, err := d.registry.Versions(destType)
		if err != nil {
			return DestinationList{}, fmt.Errorf("listing versions of %s: %w", destType, err)
		}
		selected, err := d.registry.Get(destType, defaultVersion(destType, versions))
		if err != nil {
			return DestinationList{}, fmt.Errorf("reading %s: %w", destType, err)
		}

		sourceTypes := selected.SupportedSourceTypes()
		if token != "" && !slices.Contains(sourceTypes, token) {
			continue
		}
		slices.Sort(sourceTypes)

		summary := DestinationSummary{
			Type:               selected.Type,
			DisplayName:        selected.DisplayName,
			APIType:            selected.APIType,
			DefinitionVersions: versions,
			DefaultVersion:     selected.Version,
			Verified:           builtin.IsVerified(selected.Type, selected.Version),
			SourceTypes:        sourceTypes,
		}
		if summary.SourceTypes == nil {
			summary.SourceTypes = []string{}
		}
		if !summary.Verified {
			summary.Enable = unverifiedEnable()
		}
		list.Destinations = append(list.Destinations, summary)
	}
	return list, nil
}

// DescribeOptions pick the definition and what to fill in. Version, Source
// and ID are optional, and nil leaves one out. Describe checks any value that
// is set, so an empty Source or ID fails like any other wrong value, and so
// does a Version of 0.
type DescribeOptions struct {
	CLIVersion string
	Type       string
	// Version is the definition version; nil means the default version.
	Version *int64
	// Source narrows the document to the keys and connection modes of one
	// source spec type.
	Source *string
	// ID is the destination spec ID secret variable names derive from.
	ID *string
}

// Describe documents one destination type. It checks the type, the version,
// the source and the ID in that order and returns the first error.
func (d *Destinations) Describe(opts DescribeOptions) (DestinationDoc, error) {
	registered, err := d.lookup(opts.Type, opts.Version)
	if err != nil {
		return DestinationDoc{}, err
	}
	desc := registered.Describe()

	var source *SourceRef
	if opts.Source != nil {
		ref, err := resolveSource(*opts.Source)
		if err != nil {
			return DestinationDoc{}, err
		}
		if !slices.Contains(desc.SourceTypes, ref.Token) {
			return DestinationDoc{}, unsupportedSource(desc, ref)
		}
		source = &ref
	}

	var id string
	if opts.ID != nil {
		if err := validateID(*opts.ID); err != nil {
			return DestinationDoc{}, err
		}
		id = *opts.ID
	}

	doc := DestinationDoc{
		SchemaVersion:     SchemaVersion,
		CLIVersion:        opts.CLIVersion,
		Type:              desc.Type,
		DisplayName:       desc.DisplayName,
		APIType:           desc.APIType,
		DefinitionVersion: desc.Version,
		Verified:          builtin.IsVerified(desc.Type, desc.Version),
		Source:            source,
		ConnectionModes:   connectionModes(desc, source),
		SecretKeys:        desc.SecretKeys,
		Fields:            []Field{},
		Patterns:          map[string]Pattern{},
		CustomValidators:  desc.CustomValidators,
	}
	if !doc.Verified {
		doc.Enable = unverifiedEnable()
	}
	// A definition may declare SecretKeys as an empty list, which copies to
	// nil; the contract prints every list as an array, never null.
	if doc.SecretKeys == nil {
		doc.SecretKeys = []string{}
	}

	for _, f := range desc.Fields {
		if source != nil && len(f.OnlyForSourceTypes) > 0 && !slices.Contains(f.OnlyForSourceTypes, source.Token) {
			continue
		}
		field := docField(f, id)
		if f.Pattern != "" {
			pattern := desc.Patterns[f.Pattern]
			doc.Patterns[f.Pattern] = Pattern{Regex: pattern.Regex, Reject: pattern.Reject, Message: pattern.Message}
		}
		doc.Fields = append(doc.Fields, field)
	}

	if source != nil && id != "" {
		template, err := specTemplate(doc, id)
		if err != nil {
			return DestinationDoc{}, err
		}
		doc.SpecTemplate = template
	}
	return doc, nil
}

// lookup finds the definition, at its default version when version is nil.
func (d *Destinations) lookup(destType string, version *int64) (*definitions.RegisteredDefinition, error) {
	versions, err := d.registry.Versions(destType)
	if err != nil {
		return nil, &Error{
			Code:        CodeUnknownType,
			Message:     fmt.Sprintf("destination type %q is not supported", destType),
			Suggestions: d.suggestTypes(destType),
			ValidTypes:  d.registry.SupportedTypes(),
		}
	}
	want := defaultVersion(destType, versions)
	if version != nil {
		want = *version
	}
	registered, err := d.registry.Get(destType, want)
	if err != nil {
		return nil, &Error{
			Code:          CodeUnknownDefinitionVersion,
			Message:       fmt.Sprintf("destination type %q has no definition version %d", destType, want),
			ValidVersions: versions,
		}
	}
	return registered, nil
}

// defaultVersion prefers the newest verified version so the default docs
// describe a definition available without experimental flags.
func defaultVersion(destType string, versions []int64) int64 {
	for i := len(versions) - 1; i >= 0; i-- {
		if builtin.IsVerified(destType, versions[i]) {
			return versions[i]
		}
	}
	return versions[len(versions)-1]
}

func (d *Destinations) suggestTypes(input string) []string {
	var candidates []candidate
	for _, registered := range d.registry.Definitions() {
		candidates = append(candidates, candidate{value: registered.Type, aliases: []string{registered.DisplayName}})
	}
	return suggest(input, candidates)
}

func connectionModes(desc definitions.Description, source *SourceRef) map[string]ConnectionModes {
	out := map[string]ConnectionModes{}
	for _, token := range desc.SourceTypes {
		if source != nil && token != source.Token {
			continue
		}
		requiredKeys := desc.ConnectionRequiredKeys[token]
		if requiredKeys == nil {
			requiredKeys = map[string][]string{}
		}
		out[token] = ConnectionModes{Modes: desc.ConnectionModes[token], RequiredKeys: requiredKeys}
	}
	return out
}

func docField(f definitions.Field, id string) Field {
	field := Field{
		Key:                f.Key,
		Type:               f.Type,
		RequiredIf:         docConditions(f.RequiredIf),
		RequiredUnless:     docConditions(f.RequiredUnless),
		RequiredWith:       f.RequiredWith,
		ExcludedWith:       f.ExcludedWith,
		ExcludedIf:         docConditions(f.ExcludedIf),
		CheckedBy:          f.CheckedBy,
		Enum:               f.Enum,
		OpenEnum:           f.OpenEnum,
		Pattern:            f.Pattern,
		AcceptsTemplate:    f.AcceptsTemplate,
		Min:                f.Min,
		Max:                f.Max,
		OnlyForSourceTypes: f.OnlyForSourceTypes,
		Secret:             f.Secret,
		Unique:             f.Unique,
	}
	if f.Required {
		field.Required = !f.Nested()
		field.RequiredWhenParentPresent = f.Nested()
	}
	if f.HasDefault {
		field.Default = f.Default
		field.DefaultRequiresParent = f.Nested()
	}
	if f.Secret && id != "" {
		field.Var = secret.VariableName(id, varSegments(f.Key, listIndex)...)
		field.Slot = slot(field.Var)
	}
	return field
}

func docConditions(conditions []definitions.Condition) []Condition {
	if len(conditions) == 0 {
		return nil
	}
	out := make([]Condition, 0, len(conditions))
	for _, c := range conditions {
		out = append(out, Condition{Key: c.Key, Value: c.Value})
	}
	return out
}

// varSegments splits a field key into the segments secret.VariableName takes,
// with index in place of each list item's position.
func varSegments(key, index string) []string {
	var segments []string
	for _, part := range strings.Split(key, ".") {
		if name, isList := strings.CutSuffix(part, "[]"); isList {
			segments = append(segments, name, index)
			continue
		}
		segments = append(segments, part)
	}
	return segments
}

// slot is the text a spec writes for a secret. Single quotes match what
// import writes and keep a value holding a double quote intact.
func slot(varName string) string {
	return "'" + secret.Reference(varName) + "'"
}

// idAdvice is the rule both checks on an ID add up to.
const idAdvice = "use an ID of 2 to 100 letters, digits, underscores and hyphens that does not start with a digit"

// validateID checks what id becomes: the template's display_name, and the
// secret variable names. Registration requires snake_case secret keys, which
// only add valid characters to a name, so the ID's own part decides.
func validateID(id string) error {
	if !funcs.MatchPattern(destination.DisplayNamePattern, id) {
		pattern, _ := funcs.LookupPattern(destination.DisplayNamePattern)
		return invalidID(fmt.Sprintf("--id %q is also the spec's display_name, which %s; %s", id, pattern.Message, idAdvice))
	}
	if name := secret.VariableName(id); !varsubst.IsValidVariableName(name) {
		return invalidID(fmt.Sprintf("--id %q gives the secret variable name %q, which does not match ^[A-Za-z_][A-Za-z0-9_]*$; %s",
			id, name, idAdvice))
	}
	return nil
}

func invalidID(message string) error {
	return &Error{Code: CodeInvalidID, Message: message}
}

func unsupportedSource(desc definitions.Description, ref SourceRef) error {
	var accepted []string
	for _, sourceType := range sortedSourceTypes() {
		if slices.Contains(desc.SourceTypes, common.SourceTypeToken(sourceType, "")) {
			accepted = append(accepted, sourceType)
		}
	}
	return &Error{
		Code: CodeUnsupportedSource,
		Message: fmt.Sprintf("destination type %q does not accept %s sources, which connect as %q",
			desc.Type, ref.Type, ref.Token),
		ValidTypes: accepted,
	}
}
