package project

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"maps"
	"os"
	"slices"

	"github.com/rudderlabs/rudder-iac/cli/internal/config"
	"github.com/rudderlabs/rudder-iac/cli/internal/logger"
	"github.com/rudderlabs/rudder-iac/cli/internal/project/importmanifest"
	"github.com/rudderlabs/rudder-iac/cli/internal/project/loader"
	prules "github.com/rudderlabs/rudder-iac/cli/internal/project/rules"
	"github.com/rudderlabs/rudder-iac/cli/internal/project/specs"
	"github.com/rudderlabs/rudder-iac/cli/internal/provider"
	"github.com/rudderlabs/rudder-iac/cli/internal/resources"
	"github.com/rudderlabs/rudder-iac/cli/internal/ui"
	"github.com/rudderlabs/rudder-iac/cli/internal/validation"
	"github.com/rudderlabs/rudder-iac/cli/internal/validation/pathindex"
	"github.com/rudderlabs/rudder-iac/cli/internal/validation/renderer"
	"github.com/rudderlabs/rudder-iac/cli/internal/validation/rules"
	"github.com/rudderlabs/rudder-iac/cli/internal/varsubst"
)

var log = logger.New("project")

// Loader defines the interface for loading project specifications.
type Loader interface {
	// Load loads specifications from the specified location.
	Load(location string) (map[string]*specs.RawSpec, error)
}

type ProjectProvider interface {
	provider.SpecLoader
	provider.RuleProvider
	provider.TypeProvider
}

// ImportManifestProvider is a ProjectProvider that also exposes the aggregated
// import metadata for every loaded manifest, for broadcast into the resource
// provider tree. It sits parallel to the resource providers; the
// CompositeProvider never sees the import-manifest kind.
type ImportManifestProvider interface {
	ProjectProvider
	ImportManifest() []specs.WorkspaceImportMetadata
}

type Project interface {
	Location() string
	Load(location string) error
	ResourceGraph() (*resources.Graph, error)
	Specs() map[string]*specs.Spec
}

type project struct {
	location               string
	provider               provider.Provider
	importManifestProvider ImportManifestProvider
	loader                 Loader
	workspaceID            string
	specs                  map[string]*specs.Spec
	validationEngine       validation.ValidationEngine
	renderer               renderer.Renderer
	substitutor            varsubst.Substitutor
	ignoreUnknownKinds     bool
	sourceIndex            map[string]SourceLocation
}

// ErrValidationFailed marks any failure to validate the project's specs, as
// opposed to a failure to reach the API or to authenticate. Callers classify on
// it to decide whether the fix is "correct the specs and retry".
var ErrValidationFailed = errors.New("validation failed")

// tagged joins a sentinel to err out of band: errors.Is finds the sentinel while
// Error() stays err's own message. A "%w: " prefix would satisfy errors.Is too,
// but it would print "validation failed: syntax validation failed" to the user,
// and the marks here are for classifying, not for reading.
type tagged struct {
	tag error
	err error
}

func (e tagged) Error() string   { return e.err.Error() }
func (e tagged) Unwrap() []error { return []error{e.tag, e.err} }

// validationFailure is a failure marked ErrValidationFailed that also holds the
// ids of the rules that failed, for FailedRuleIDs. It is used as a pointer: the
// slice makes the struct uncomparable, and comparing the errors would panic.
type validationFailure struct {
	tagged
	ruleIDs []string
}

func newValidationFailure(ruleIDs []string, format string, args ...any) error {
	return &validationFailure{tagged{ErrValidationFailed, fmt.Errorf(format, args...)}, ruleIDs}
}

// loadFailed is the rule id of a spec failure no rule raised. The JSON renderer
// labels the same failures with it.
var loadFailed = []string{renderer.LoadFailureRuleID}

// FailedRuleIDs returns the ids of the rules that failed the load err came
// from, sorted and without duplicates. It returns nil when err is not a failure
// to validate the project's specs. The ids are constants in this repo, so they
// hold nothing the user wrote.
func FailedRuleIDs(err error) []string {
	var failure *validationFailure
	if !errors.As(err, &failure) {
		return nil
	}
	return slices.Clone(failure.ruleIDs)
}

// errorRuleIDs returns the ids of the rules behind the errors in diagnostics.
// Warnings are left out, because they do not fail a load.
func errorRuleIDs(diagnostics validation.Diagnostics) []string {
	var ids []string
	for _, d := range diagnostics.Errors() {
		ids = append(ids, d.RuleID)
	}
	slices.Sort(ids)
	return slices.Compact(ids)
}

// ProjectOption defines a functional option for configuring a Project.
type ProjectOption func(*project)

// WithSpecLoader allows providing a custom SpecLoader.
func WithLoader(l Loader) ProjectOption {
	return func(p *project) {
		if l != nil {
			p.loader = l
		}
	}
}

// WithRenderer allows providing a custom validation Renderer.
// Defaults to a stdout text renderer when unset; tests use this to
// capture rendered diagnostics into a buffer for assertions.
func WithRenderer(r renderer.Renderer) ProjectOption {
	return func(p *project) {
		if r != nil {
			p.renderer = r
		}
	}
}

// WithSubstitutor sets an optional variable substitutor that runs on raw spec
// bytes before parsing. When nil (the default), no substitution happens.
func WithSubstitutor(s varsubst.Substitutor) ProjectOption {
	return func(p *project) {
		p.substitutor = s
	}
}

// WithIgnoreUnknownKinds makes Load skip specs whose kind no registered provider
// owns, instead of failing syntax validation on them.
//
// Only for read-only consumers that need a subset of the project: the local
// typer reads the data catalog and tracking plan, but a project directory may
// also hold specs owned by providers it does not register (data-graphs,
// transformations), which are irrelevant to code generation. The apply path must
// never set this — silently ignoring a spec there would mean not applying it.
func WithIgnoreUnknownKinds() ProjectOption {
	return func(p *project) {
		p.ignoreUnknownKinds = true
	}
}

// WithWorkspaceID sets the resolved workspace ID for the project. This scopes
// workspace-aware operations (e.g. import-manifest broadcast) to only the
// entries belonging to the active workspace.
// When empty, workspace-aware operations fall back to unscoped behavior.
func WithWorkspaceID(id string) ProjectOption {
	return func(p *project) {
		p.workspaceID = id
	}
}

// New creates a new Project instance.
// By default, it uses a loader.Loader.
func New(provider provider.Provider, opts ...ProjectOption) Project {
	p := &project{
		provider:               provider,
		importManifestProvider: importmanifest.New(),
		specs:                  make(map[string]*specs.Spec),
	}

	for _, opt := range opts {
		opt(p)
	}

	if p.loader == nil {
		p.loader = &loader.Loader{}
	}

	if p.renderer == nil {
		// fallback to default text renderer if
		// no renderer is provided
		p.renderer = renderer.NewTextRenderer(os.Stdout)
	}

	return p
}

// GetLocation returns the root directory configured for this project, containing all specs.
func (p *project) Location() string {
	return p.location
}

func (p *project) Specs() map[string]*specs.Spec {
	return p.specs
}

func (p *project) loadSpec(path string, spec *specs.Spec) error {
	// Project-level specs (e.g. import-manifest) are handled outside the resource
	// provider tree by their dedicated provider; resource-level specs flow through
	// the version-based dispatch below.
	if classify(spec) == ProjectSpec {
		return p.importManifestProvider.LoadSpec(path, spec)
	}

	switch {
	case spec.IsLegacyVersion():
		return p.provider.LoadLegacySpec(path, spec)
	case spec.Version == specs.SpecVersionV1:
		return p.provider.LoadSpec(path, spec)
	default:
		return fmt.Errorf("unsupported spec version: %s", spec.Version)
	}
}

// ErrReported marks a load error that the renderer's output already holds. A
// caller uses it to avoid printing the failure a second time. It does not say
// why the load failed: under the JSON renderer a missing --location matches it,
// while under the text renderer the same error does not, because the caller
// still has to print it. Do not use it to classify a failure, for example to
// pick an exit code.
var ErrReported = errors.New("already reported")

// reported wraps a load error the renderer already wrote out, so it matches
// ErrReported and still unwraps to the cause. A cause that carries its own mark
// keeps it: errors.Is walks the whole tree, so a reported validation failure
// matches both sentinels.
func reported(cause error) error { return tagged{ErrReported, cause} }

// recordFailure renders the diagnostics carried so far and returns cause. A
// renderer that implements FailureRenderer also records the cause in its
// document, and the returned error then matches ErrReported. The text renderer
// does not, because the caller prints the error.
func (p *project) recordFailure(carried validation.Diagnostics, cause error) error {
	failureRenderer, ok := p.renderer.(renderer.FailureRenderer)
	if !ok {
		if err := p.render(carried); err != nil {
			return err
		}
		return cause
	}

	ui.StopSpinner()
	carried.Sort()
	if err := failureRenderer.RenderFailure(carried, cause); err != nil {
		return fmt.Errorf("rendering diagnostics: %w", err)
	}
	return reported(cause)
}

// Load loads the project specifications from the given location using the
// configured SpecLoader, runs the rules that read specs as written, runs
// variable substitution if a substitutor is configured, then runs the specs
// through the validation engine (syntax, then semantic rules from
// RuleProvider).
func (p *project) Load(location string) error {
	p.location = location

	ui.StartSpinner("Loading project ...")
	defer ui.StopSpinner()

	rawSpecs, err := p.loader.Load(p.location)
	if err != nil {
		return p.recordFailure(nil, fmt.Errorf("failed to load specs using specLoader: %w", err))
	}

	registry, err := p.registry()
	if err != nil {
		return p.recordFailure(nil, fmt.Errorf("setting up registry: %w", err))
	}

	engine, err := validation.NewValidationEngine(registry, log)
	if err != nil {
		return p.recordFailure(nil, fmt.Errorf("initialising validation engine: %w", err))
	}

	// Rules about the variable references themselves read the specs as
	// written, so they run before substitution replaces the references, and
	// their diagnostics are rendered even when substitution then fails.
	sourceDiags, err := engine.ValidateSources(context.Background(), rawSpecs)
	if err != nil {
		return p.recordFailure(nil, fmt.Errorf("source validation: %w", err))
	}

	if p.substitutor != nil {
		substituted, subDiags, hasUndefined := p.substituteSpecs(rawSpecs)
		if subDiags.HasErrors() {
			if err := p.render(slices.Concat(sourceDiags, maskSensitiveLines(subDiags, sourceDiags))); err != nil {
				return err
			}
			ruleIDs := errorRuleIDs(slices.Concat(sourceDiags, subDiags))
			// An undefined variable almost always means a var file was not
			// passed, not a broken spec, so point at the fix.
			if hasUndefined {
				return newValidationFailure(ruleIDs, "variable substitution failed: make sure undefined variables are defined in a variable file and passed with --var-file")
			}
			return reported(newValidationFailure(ruleIDs, "variable substitution failed"))
		}
		rawSpecs = substituted
	}

	return p.handleValidation(engine, rawSpecs, sourceDiags)
}

// handleValidation orchestrates the two-phase validation workflow:
// syntactic validation runs first to catch structural issues, and only if that passes,
// we proceed to build the resource graph and run semantic validation.
// This approach avoids expensive graph building when specs have basic syntax errors.
// sourceDiags come from the rules that read the specs before substitution, and
// are reported with the syntactic diagnostics.
func (p *project) handleValidation(engine validation.ValidationEngine, rawSpecs map[string]*specs.RawSpec, sourceDiags validation.Diagnostics) error {
	ctx := context.Background()

	// Parse the raw specs into structured form before syntactic validation.
	parsedRawSpecs, specDiags := p.parseSpecs(rawSpecs)

	// Built before the syntax gate below so a project that fails validation
	// still reports positions for the URNs that did parse — editors need to
	// point at resources precisely when the project is broken.
	p.sourceIndex = buildSourceIndex(p.provider, parsedRawSpecs)

	// At this point, rawspecs are successfully parsed as well and information
	// parsed gets augmented to the base struct
	syntaxDiags, err := engine.ValidateSyntax(ctx, parsedRawSpecs)
	if err != nil {
		return p.recordFailure(slices.Concat(sourceDiags, specDiags), fmt.Errorf("syntactic validation: %w", err))
	}
	syntaxDiags = slices.Concat(sourceDiags, syntaxDiags)

	// If any spec or syntax diagnostic errors exist, render the diagnostics and return
	// Both of them are part of the syntax validation although done at different places.
	if specDiags.HasErrors() || syntaxDiags.HasErrors() {
		if err := p.render(slices.Concat(specDiags, syntaxDiags)); err != nil {
			return err
		}
		return reported(newValidationFailure(errorRuleIDs(slices.Concat(specDiags, syntaxDiags)), "syntax validation failed"))
	}

	// The syntax phase only stops the load on errors, so its warnings are carried
	// past this gate. Every error return below goes through fail, which renders
	// them first — returning bare would drop them, which is the drop this two-phase
	// render exists to fix. The success path folds them into the single render at
	// the end instead.
	fail := func(err error) error {
		return p.recordFailure(slices.Concat(specDiags, syntaxDiags), err)
	}

	// loadSpec turns a user's spec into provider state, so what fails here is the
	// spec's content: an unsupported version, a handler rejecting a field, a
	// transformation whose code does not parse. Marked, because this is the loop
	// the codes exist for: write a spec, validate, fix what it says.
	//
	// The cost is that a provider bug surfacing through loadSpec also reports as
	// "fix your specs". The fix for that is marking the spec errors in the
	// handlers that raise them, which is a change of its own. The same trade
	// applies to the graph build below. The remaining fail() paths stay
	// unclassified: they report engine and manifest failures that no spec edit
	// addresses.
	//
	// Sorted, so that a project with several broken specs always stops at the same one.
	for _, path := range slices.Sorted(maps.Keys(parsedRawSpecs)) {
		rawSpec := parsedRawSpecs[path]
		if err := p.loadSpec(
			path,
			rawSpec.Parsed(),
		); err != nil {
			return fail(newValidationFailure(loadFailed, "loading spec %s: %w", path, err))
		}
	}

	// Broadcast the active workspace's import-manifest into the resource provider
	// tree before graph construction, so handlers attach ImportMetadata from the
	// same maps that inline metadata.import populates. Inline metadata is loaded
	// during the loadSpec loop above; this runs after, so the manifest wins on URN
	// overlap (last writer).
	//
	// Scoping to a single workspace is done here (not in the provider) so a URN
	// maps to at most one remote ID per handler.
	for _, ws := range p.importManifestProvider.ImportManifest() {
		if ws.WorkspaceID != p.workspaceID {
			continue
		}
		if err := p.provider.LoadImportManifest(&ws); err != nil {
			return fail(fmt.Errorf("broadcasting import manifest: %w", err))
		}
		break
	}

	// Graph is built once here - single source of truth for all resource relationships.
	//
	// Marked, because this is where an unresolved reference lands: a tracking-plan
	// rule naming an event no spec defines fails here, and a mistyped ref is the
	// commonest spec error after a syntax one. The user fixes it by editing the
	// ref, which is what exit code 2 tells them to do.
	graph, err := p.provider.ResourceGraph()
	if err != nil {
		return fail(newValidationFailure(loadFailed, "building resource graph: %w", err))
	}

	// Cycles make the graph unusable,
	// so detect them before semantic validation
	if _, err := graph.DetectCycles(); err != nil {
		return fail(newValidationFailure(loadFailed, "cycle detected in resource graph: %w", err))
	}

	// Specs which were parsed will now be validated against semantic rules.
	semanticDiags, err := engine.ValidateSemantic(ctx, parsedRawSpecs, graph, p.workspaceID)
	if err != nil {
		return fail(fmt.Errorf("semantic validation: %w", err))
	}

	// specDiags is error-only by construction today and is folded in only so
	// every render path carries the same set.
	if err := p.render(slices.Concat(specDiags, syntaxDiags, semanticDiags)); err != nil {
		return err
	}

	if semanticDiags.HasErrors() {
		return reported(newValidationFailure(errorRuleIDs(semanticDiags), "semantic validation failed"))
	}

	return nil
}

// render is the single exit for diagnostics, so both validation phases report
// in the same file order whichever one reached the renderer. It also clears the
// Load spinner, which would otherwise interleave with the printed diagnostics.
func (p *project) render(diagnostics validation.Diagnostics) error {
	ui.StopSpinner()
	diagnostics.Sort()
	if err := p.renderer.Render(diagnostics); err != nil {
		return fmt.Errorf("rendering diagnostics: %w", err)
	}
	return nil
}

// substituteSpecs runs variable substitution over each raw spec, returning a
// map of fully-substituted specs ready for parsing. Callers must ensure a
// substitutor is configured before calling.
//
// All-or-nothing: if any spec fails substitution, the returned map is nil and
// the diagnostics carry the substitution errors. This stops downstream
// parsing and validation from surfacing cascading false errors (e.g. missing
// references) for resources whose definitions failed substitution.
//
// hasUndefined reports whether any failure was an undefined variable, which
// callers can resolve by passing a var file.
func (p *project) substituteSpecs(raw map[string]*specs.RawSpec) (substituted map[string]*specs.RawSpec, diags validation.Diagnostics, hasUndefined bool) {
	diags = make(validation.Diagnostics, 0)
	substituted = make(map[string]*specs.RawSpec, len(raw))
	for path, rawSpec := range raw {
		data, subErrs := p.substitutor.SubstituteBytes(rawSpec.Data)
		if len(subErrs) > 0 {
			for _, e := range subErrs {
				hasUndefined = hasUndefined || errors.Is(e.Err, varsubst.ErrUndefinedVariable)
			}
			diags = append(diags, substitutionDiagnostics(path, subErrs)...)
			continue
		}
		// A spec substitution leaves unchanged keeps its RawSpec, and with it
		// the parse the source rules already made of it.
		if bytes.Equal(data, rawSpec.Data) {
			substituted[path] = rawSpec
			continue
		}
		substituted[path] = &specs.RawSpec{Data: data}
	}
	if diags.HasErrors() {
		diags.Sort()
		return nil, diags, hasUndefined
	}
	return substituted, nil, false
}

// parseSpecs converts raw spec bytes into parsed specs, collecting any
// per-spec parse errors as diagnostics. Specs that fail to parse are dropped
// from the returned map so downstream validation only sees usable specs.
//
// Ideally this would live in the validation engine, but the engine only
// operates on already-parsed specs.
func (p *project) parseSpecs(raw map[string]*specs.RawSpec) (map[string]*specs.RawSpec, validation.Diagnostics) {
	var (
		diags              = make(validation.Diagnostics, 0)
		parsedRawSpecs     = make(map[string]*specs.RawSpec)
		importMergeEnabled = config.GetConfig().ExperimentalFlags.ImportMerge
	)

	for path, rawSpec := range raw {
		parsed, err := rawSpec.Parse()
		if err != nil {
			diags = append(diags, validation.Diagnostic{
				RuleID:   "project/spec-syntax-parse-valid",
				Severity: rules.Error,
				Message:  fmt.Sprintf("failed to parse spec from path %s: %s", path, err.Error()),
				File:     path,
				Position: pathindex.StartingPosition,
			})
			// Continue to the next spec if the current one is not parsable
			// preventing addition to the input specs map as we can't create specs
			// for rules to validate on.
			continue
		}

		// Dropped before validation so the gatekeeper rules never see the spec at
		// all: the kind belongs to a provider this caller did not register, so
		// every rule keyed off it would be a false error.
		if p.ignoreUnknownKinds && !p.isKnownKind(parsed.Kind, importMergeEnabled) {
			log.Debug("skipping spec of unregistered kind", "path", path, "kind", parsed.Kind)
			continue
		}

		// At this point, we have a valid parsed spec which
		// we need to add to the specs map on the project required by migrate command.
		p.specs[path] = parsed
		parsedRawSpecs[path] = rawSpec
	}

	diags.Sort()
	return parsedRawSpecs, diags
}

// isKnownKind reports whether the kind is in the active pattern set given the
// current import-merge state. Sharing activePatterns with BuildRegistry is what
// keeps the skip decision and the gatekeeper's notion of "known" from drifting:
// a kind is skipped only where BuildRegistry would otherwise reject it as
// unknown. Notably import-manifest is known only when import-merge is enabled.
func (p *project) isKnownKind(kind string, importMergeEnabled bool) bool {
	for _, pattern := range activePatterns(p.provider, p.importManifestProvider, importMergeEnabled) {
		if pattern.Kind == "*" || pattern.Kind == kind {
			return true
		}
	}

	return false
}

func (p *project) registry() (rules.Registry, error) {
	return BuildRegistry(p.provider, p.importManifestProvider, config.GetConfig().ExperimentalFlags.ImportMerge)
}

// activePatterns is the set of kind/version patterns the validation pipeline
// treats as known: the resource provider's patterns, plus the import-manifest
// provider's only when import-merge is enabled. Shared by BuildRegistry (which
// rules fire) and isKnownKind (which specs the local typer may skip) so the two
// never disagree about which kinds are known.
func activePatterns(provider, manifestProvider ProjectProvider, importMergeEnabled bool) []rules.MatchPattern {
	patterns := append([]rules.MatchPattern{}, provider.SupportedMatchPatterns()...)
	if importMergeEnabled {
		patterns = append(patterns, manifestProvider.SupportedMatchPatterns()...)
	}

	return patterns
}

// BuildRegistry constructs the validation rule registry from the resource
// provider and the project-level import-manifest provider. It is shared by
// project loading and the docs generator so both observe an identical rule set.
//
// The two providers' match patterns are unioned into the active set so the
// gatekeeper rules treat both resource kinds and import-manifest as known. The
// resource-scoped gatekeepers (metadata-syntax-valid, duplicate-urn) are scoped
// to resourcePatterns alone so the engine never hands them a manifest spec.
//
// Import-manifest patterns and dedicated rules are only included when
// importMergeEnabled is set — otherwise the kind is unknown and
// leftover/hand-written manifest files fail syntax validation. The flag is
// resolved by callers and passed in so this stays a pure function of its
// arguments, testable without touching global config.
func BuildRegistry(provider, manifestProvider ProjectProvider, importMergeEnabled bool) (rules.Registry, error) {
	resourcePatterns := provider.SupportedMatchPatterns()
	active := activePatterns(provider, manifestProvider, importMergeEnabled)

	baseRegistry := rules.NewRegistry(active)

	syntactic := []rules.Rule{
		// Gatekeeper rules (spec-syntax-valid, resource-kind-version-valid) keep
		// MatchAll AppliesTo and use the active pattern set as the source of truth
		// for the supported kinds and versions.
		prules.NewSpecSyntaxValidRule(active),
		prules.NewResourceKindVersionValidRule(active),

		// metadata-syntax-valid and duplicate-urn are scoped to resourcePatterns so
		// the engine only hands them resource specs — the import-manifest kind is
		// excluded. See MultiSpecRule filtering.
		prules.NewMetadataSyntaxValidRule(provider.ParseSpec, resourcePatterns),
		prules.NewDuplicateURNRule(provider.ParseSpec, resourcePatterns),
	}
	// Cross-source conflict between import-manifest and inline metadata.import
	// only applies when the import-manifest kind is recognized.
	if importMergeEnabled {
		syntactic = append(syntactic, prules.NewManifestInlineConflictRule(provider.ParseSpec, active))
	}
	syntactic = append(syntactic, provider.SyntacticRules()...)
	if importMergeEnabled {
		syntactic = append(syntactic, manifestProvider.SyntacticRules()...)
	}

	for _, rule := range syntactic {
		if err := baseRegistry.RegisterSyntactic(rule); err != nil {
			return nil, fmt.Errorf("registering syntactic rule %s: %w", rule.ID(), err)
		}
	}

	semantic := provider.SemanticRules()
	if importMergeEnabled {
		semantic = append(semantic, manifestProvider.SemanticRules()...)
	}
	for _, rule := range semantic {
		if err := baseRegistry.RegisterSemantic(rule); err != nil {
			return nil, fmt.Errorf("registering semantic rule %s: %w", rule.ID(), err)
		}
	}

	return baseRegistry, nil
}

func (p *project) ResourceGraph() (*resources.Graph, error) {
	return p.provider.ResourceGraph()
}
