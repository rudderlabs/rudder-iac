package sqlmodel

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"

	"github.com/go-viper/mapstructure/v2"
	retlClient "github.com/rudderlabs/rudder-iac/api/client/retl"
	"github.com/rudderlabs/rudder-iac/cli/internal/namer"
	"github.com/rudderlabs/rudder-iac/cli/internal/project/importmanifest"
	"github.com/rudderlabs/rudder-iac/cli/internal/project/specs"
	"github.com/rudderlabs/rudder-iac/cli/internal/project/writer"
	"github.com/rudderlabs/rudder-iac/cli/internal/provider"
	"github.com/rudderlabs/rudder-iac/cli/internal/resolver"
	"github.com/rudderlabs/rudder-iac/cli/internal/resources"
	"github.com/rudderlabs/rudder-iac/cli/internal/resources/state"
)

// modelSourceTypeFilter is the sourceType query value passed to
// ListRetlSources. The sqlmodel handler only cares about SQL model sources.
const modelSourceTypeFilter = string(retlClient.ModelSourceType)

// Handler implements the resourceHandler interface for SQL Model resources
type Handler struct {
	client    retlClient.RETLStore
	resources map[string]*SQLModelResource
	importDir string
}

// NewHandler creates a new SQL Model resource handler
func NewHandler(client retlClient.RETLStore, importDir string) *Handler {
	return &Handler{
		client:    client,
		resources: make(map[string]*SQLModelResource),
		importDir: filepath.Join(importDir, ImportPath),
	}
}

func (h *Handler) ParseSpec(_ string, s *specs.Spec) (*specs.ParsedSpec, error) {
	id, ok := s.Spec["id"].(string)
	if !ok {
		return nil, fmt.Errorf("id not found in sql model spec")
	}
	return &specs.ParsedSpec{
		URNs: []specs.URNEntry{{
			URN:             resources.URN(id, ResourceType),
			JSONPointerPath: "/spec/id",
		}},
		LegacyResourceType: ResourceType,
	}, nil
}

// LoadSpec loads and validates a SQL Model spec
func (h *Handler) LoadSpec(path string, s *specs.Spec) error {
	spec := &SQLModelSpec{}

	// Convert spec map to struct using mapstructure with strict validation
	decoderConfig := &mapstructure.DecoderConfig{
		ErrorUnused: true, // Reject unknown fields
		Result:      spec,
	}
	decoder, err := mapstructure.NewDecoder(decoderConfig)
	if err != nil {
		return fmt.Errorf("creating decoder: %w", err)
	}
	if err := decoder.Decode(s.Spec); err != nil {
		return fmt.Errorf("decoding SQL model spec: %w", err)
	}

	if _, ok := h.resources[spec.ID]; ok {
		return fmt.Errorf("sql model with id %s already exists", spec.ID)
	}

	if spec.SQL == nil && spec.File == nil {
		return fmt.Errorf("sql or file must be specified")
	}

	if spec.SQL != nil && spec.File != nil {
		return fmt.Errorf("sql and file cannot be specified together")
	}

	// Checked before the file read below, so a spec that is wrong about both
	// its SQL and its account does not report only the file error.
	if spec.AccountID == "" && spec.Account == "" {
		return fmt.Errorf("account_id or account must be specified")
	}
	if spec.AccountID != "" && spec.Account != "" {
		return fmt.Errorf("account_id and account cannot be specified together")
	}

	sqlStr := ""
	if spec.SQL != nil {
		sqlStr = *spec.SQL
	} else {
		filePath := *spec.File
		if !filepath.IsAbs(filePath) {
			// If path is relative, resolve it relative to the spec file
			// This properly handles "../" in paths
			specDir := filepath.Dir(path)
			filePath = filepath.Clean(filepath.Join(specDir, filePath))
		}

		sqlContent, err := os.ReadFile(filePath)
		if err != nil {
			return fmt.Errorf("reading SQL file %s (resolved to %s): %w", *spec.File, filePath, err)
		}
		sqlStr = string(sqlContent)
	}

	var account string
	if spec.Account != "" {
		if account, err = ParseAccountRef(spec.Account); err != nil {
			return fmt.Errorf("parsing account reference: %w", err)
		}
	}

	// Default Enabled to true if not specified
	enabled := true
	if spec.Enabled != nil {
		enabled = *spec.Enabled
	}

	// Create resource with SQL directly from spec
	res := &SQLModelResource{
		ID:               spec.ID,
		DisplayName:      spec.DisplayName,
		Description:      spec.Description,
		AccountID:        spec.AccountID,
		AccountLocalID:   account,
		PrimaryKey:       spec.PrimaryKey,
		SourceDefinition: string(spec.SourceDefinition),
		Enabled:          enabled,
		SQL:              sqlStr,
	}

	h.resources[spec.ID] = res
	return h.loadImportMetadata(s)
}

func (h *Handler) loadImportMetadata(s *specs.Spec) error {
	metadata, err := s.CommonMetadata()
	if err != nil {
		return err
	}
	return h.LoadImportMetadata(metadata.Import)
}

// LoadImportMetadata populates the package-level importMetadata map from an
// aggregated WorkspacesImportMetadata payload. Shared by inline metadata.import
// processing (loadImportMetadata) and central import-manifest broadcast
// (retl.Provider.LoadImportManifest). Nil-safe.
func (h *Handler) LoadImportMetadata(m *specs.WorkspacesImportMetadata) error {
	if m == nil {
		return nil
	}
	for _, workspaceMetadata := range m.Workspaces {
		workspaceId := workspaceMetadata.WorkspaceID
		for _, resourceMetadata := range workspaceMetadata.Resources {
			// Support both URN field (new) and LocalID field (legacy)
			var urn string
			if resourceMetadata.URN != "" {
				urn = resourceMetadata.URN
			} else {
				urn = resources.URN(resourceMetadata.LocalID, ResourceType)
			}
			importMetadata[urn] = &ImportResourceInfo{
				WorkspaceId: workspaceId,
				RemoteId:    resourceMetadata.RemoteID,
			}
		}
	}
	return nil
}

// GetResources returns all SQL Model resources
func (h *Handler) GetResources() ([]*resources.Resource, error) {
	result := make([]*resources.Resource, 0, len(h.resources))

	for _, spec := range h.resources {
		// Convert spec to resource data
		data := resources.ResourceData{
			LocalIDKey:          spec.ID,
			DisplayNameKey:      spec.DisplayName,
			DescriptionKey:      spec.Description,
			AccountIDKey:        spec.accountValue(),
			PrimaryKeyKey:       spec.PrimaryKey,
			SourceDefinitionKey: spec.SourceDefinition,
			EnabledKey:          spec.Enabled,
			SQLKey:              spec.SQL,
		}

		var opts []resources.ResourceOpts
		urn := resources.URN(spec.ID, ResourceType)
		if importMeta, ok := importMetadata[urn]; ok {
			opts = []resources.ResourceOpts{
				resources.WithResourceImportMetadata(importMeta.RemoteId, importMeta.WorkspaceId),
			}
		}
		resource := resources.NewResource(
			spec.ID,
			ResourceType,
			data,
			[]string{}, // No dependencies for now
			opts...,
		)
		result = append(result, resource)
	}

	return result, nil
}

// Create creates a new SQL Model resource
func (h *Handler) Create(ctx context.Context, ID string, data resources.ResourceData) (*resources.ResourceData, error) {
	source := &retlClient.RETLSourceCreateRequest{
		Name:                 data[DisplayNameKey].(string),
		Config:               toRETLSQLModelConfig(data),
		SourceType:           retlClient.ModelSourceType,
		SourceDefinitionName: data[SourceDefinitionKey].(string),
		AccountID:            data[AccountIDKey].(string),
		Enabled:              data[EnabledKey].(bool),
		ExternalID:           ID,
	}

	resp, err := h.client.CreateRetlSource(ctx, source)
	if err != nil {
		return nil, fmt.Errorf("creating RETL source: %w", err)
	}

	return toResourceData(resp)
}

// Update updates an existing SQL Model resource
func (h *Handler) Update(ctx context.Context, ID string, data resources.ResourceData, state resources.ResourceData) (*resources.ResourceData, error) {
	// Get source_id from state - needed for API call
	sourceID, ok := state[IDKey].(string)
	if !ok {
		return nil, fmt.Errorf("missing %s in resource state", IDKey)
	}

	if data[SourceDefinitionKey] != nil && data[SourceDefinitionKey].(string) != state[SourceDefinitionKey].(string) {
		return nil, fmt.Errorf("source definition name cannot be changed")
	}

	return h.updateCall(ctx, sourceID, data)
}

func (h *Handler) updateCall(ctx context.Context, sourceID string, data resources.ResourceData) (*resources.ResourceData, error) {
	source := &retlClient.RETLSourceUpdateRequest{
		Name:      data[DisplayNameKey].(string),
		Config:    toRETLSQLModelConfig(data),
		IsEnabled: data[EnabledKey].(bool),
		AccountID: data[AccountIDKey].(string),
	}

	resp, err := h.client.UpdateRetlSource(ctx, sourceID, source)
	if err != nil {
		return nil, fmt.Errorf("updating RETL source: %w", err)
	}

	return toResourceData(resp)
}

// Delete deletes an existing SQL Model resource
func (h *Handler) Delete(ctx context.Context, ID string, state resources.ResourceData) error {
	// Get source_id from state - needed for API call
	sourceID, ok := state[IDKey].(string)
	if !ok {
		return fmt.Errorf("missing %s in resource state", IDKey)
	}

	// Call API to delete RETL source
	if err := h.client.DeleteRetlSource(ctx, sourceID); err != nil {
		return fmt.Errorf("deleting RETL source: %w", provider.ExplainBlockingConnections(err))
	}

	return nil
}

func (h *Handler) List(ctx context.Context, hasExternalId *bool) ([]resources.ResourceData, error) {
	sources, err := h.client.ListRetlSources(ctx, retlClient.WithSourceType(modelSourceTypeFilter), retlClient.WithHasExternalId(hasExternalId))
	if err != nil {
		return nil, fmt.Errorf("listing RETL sources: %w", err)
	}
	re := regexp.MustCompile(`\s+`)
	var resourceData []resources.ResourceData
	for _, source := range sources.Data {
		cfg, err := retlClient.DecodeConfig[retlClient.RETLSQLModelConfig](source.Config)
		if err != nil {
			return nil, fmt.Errorf("decoding SQL model config for source %s: %w", source.ID, err)
		}
		// Replace newlines with spaces and collapse multiple spaces into one
		sql := re.ReplaceAllString(cfg.Sql, " ")
		resourceData = append(resourceData, resources.ResourceData{
			IDKey:               source.ID,
			"name":              source.Name,
			AccountIDKey:        source.AccountID,
			SourceDefinitionKey: source.SourceDefinitionName,
			CreatedAtKey:        source.CreatedAt,
			UpdatedAtKey:        source.UpdatedAt,
			"config": map[string]interface{}{
				PrimaryKeyKey:  cfg.PrimaryKey,
				SQLKey:         sql,
				DescriptionKey: cfg.Description,
			},
		})
	}

	return resourceData, nil
}

func (h *Handler) Import(ctx context.Context, ID string, data resources.ResourceData, remoteId string) (*resources.ResourceData, error) {
	existingSource, err := h.client.GetRetlSource(ctx, remoteId)
	if err != nil {
		return nil, fmt.Errorf("getting RETL source: %w", err)
	}

	err = h.client.SetExternalId(ctx, remoteId, ID)
	if err != nil {
		return nil, fmt.Errorf("setting external ID for RETL source: %w", err)
	}

	existing, err := toResourceData(existingSource)
	if err != nil {
		return nil, err
	}

	existingState := &SQLModelResource{}
	existingState.FromResourceData(*existing)

	currentState := &SQLModelResource{}
	currentState.FromResourceData(data)

	if currentState.DiffUpstream(existingState) {
		updated, err := h.updateCall(ctx, remoteId, data)
		if err != nil {
			return nil, fmt.Errorf("importing RETL source: %w", err)
		}
		return updated, nil
	}
	return existing, nil
}

func (h *Handler) FetchImportData(ctx context.Context, args specs.ImportIds) (writer.FormattableEntity, error) {
	if args.LocalID == "" {
		return writer.FormattableEntity{}, fmt.Errorf("local id is required")
	}
	if args.RemoteID == "" {
		return writer.FormattableEntity{}, fmt.Errorf("remote id is required")
	}

	// First, get all sources to find the one we want to import
	source, err := h.client.GetRetlSource(ctx, args.RemoteID)
	if err != nil {
		return writer.FormattableEntity{}, fmt.Errorf("getting RETL source for import: %w", err)
	}
	// Validate that this is a SQL model source
	if source.SourceType != retlClient.ModelSourceType {
		return writer.FormattableEntity{}, fmt.Errorf("source %s is not a SQL model (type: %s)", args.RemoteID, source.SourceType)
	}

	cfg, err := retlClient.DecodeConfig[retlClient.RETLSQLModelConfig](source.Config)
	if err != nil {
		return writer.FormattableEntity{}, fmt.Errorf("decoding SQL model config for source %s: %w", args.RemoteID, err)
	}

	// Create the base resource data structure for the imported source
	importedData := resources.ResourceData{
		IDKey:               args.LocalID,
		DisplayNameKey:      source.Name,
		DescriptionKey:      cfg.Description,
		AccountIDKey:        source.AccountID,
		PrimaryKeyKey:       cfg.PrimaryKey,
		SourceDefinitionKey: source.SourceDefinitionName,
		EnabledKey:          source.IsEnabled,
		SQLKey:              cfg.Sql,
	}

	importMetadata := specs.Metadata{
		Name: args.LocalID,
		Import: &specs.WorkspacesImportMetadata{
			Workspaces: []specs.WorkspaceImportMetadata{
				{
					WorkspaceID: source.WorkspaceID,
					Resources: []specs.ImportIds{
						{
							URN:      resources.URN(args.LocalID, ResourceType),
							RemoteID: args.RemoteID,
						},
					},
				},
			},
		},
	}

	// Convert metadata to map for spec
	metadataMap, err := importMetadata.ToMap()
	if err != nil {
		return writer.FormattableEntity{}, fmt.Errorf("converting metadata to map: %w", err)
	}

	// Create the spec with the imported data
	spec := &specs.Spec{
		Version:  specs.SpecVersionV1,
		Kind:     ResourceType,
		Metadata: metadataMap,
		Spec:     importedData,
	}

	// Return as FormattableEntity
	return writer.FormattableEntity{
		Content:      spec,
		RelativePath: fmt.Sprintf("%s.yaml", args.LocalID),
	}, nil
}

func (h *Handler) LoadResourcesFromRemote(ctx context.Context) (*resources.RemoteResources, error) {
	collection := resources.NewRemoteResources()
	hasExternalID := true
	sources, err := h.client.ListRetlSources(ctx, retlClient.WithSourceType(modelSourceTypeFilter), retlClient.WithHasExternalId(&hasExternalID))
	if err != nil {
		return nil, fmt.Errorf("listing RETL sources: %w", err)
	}
	resourceMap := make(map[string]*resources.RemoteResource)
	for _, source := range sources.Data {
		// The server's hasExternalId filter is "not NULL", so a source stored
		// with externalId "" comes back here. No spec can own an empty id: kept,
		// every such source would share one state URN and apply would plan to
		// delete it. LoadImportable offers it for import instead.
		if source.ExternalID == "" {
			continue
		}
		resourceMap[source.ID] = &resources.RemoteResource{
			ID:         source.ID,
			ExternalID: source.ExternalID,
			Data:       source,
		}
	}
	collection.Set(ResourceType, resourceMap)
	return collection, nil
}

func (h *Handler) MapRemoteToState(collection *resources.RemoteResources) (*state.State, error) {
	s := state.EmptyState()
	sqlModelResources := collection.GetAll(ResourceType)
	for _, resource := range sqlModelResources {
		source, ok := resource.Data.(retlClient.RETLSource)
		if !ok {
			return nil, fmt.Errorf("unable to cast resource to retl source")
		}
		cfg, err := retlClient.DecodeConfig[retlClient.RETLSQLModelConfig](source.Config)
		if err != nil {
			return nil, fmt.Errorf("decoding SQL model config for source %s: %w", source.ID, err)
		}
		output, err := toResourceData(&source)
		if err != nil {
			return nil, err
		}
		local, ok := h.resources[source.ExternalID]
		input := resources.ResourceData{
			DisplayNameKey:      source.Name,
			DescriptionKey:      cfg.Description,
			AccountIDKey:        AccountInput(source.AccountID, ok && local.AccountLocalID == "", collection),
			PrimaryKeyKey:       cfg.PrimaryKey,
			SQLKey:              cfg.Sql,
			EnabledKey:          source.IsEnabled,
			SourceDefinitionKey: source.SourceDefinitionName,
			LocalIDKey:          source.ExternalID,
		}
		s.AddResource(&state.ResourceState{
			Type:   ResourceType,
			ID:     source.ExternalID,
			Input:  input,
			Output: *output,
		})
	}
	return s, nil
}

func (h *Handler) LoadImportable(ctx context.Context, idNamer namer.Namer) (*resources.RemoteResources, error) {
	return h.loadExportable(ctx, false, idNamer)
}

// LoadManaged loads the managed SQL model sources keyed by their real externalId.
func (h *Handler) LoadManaged(ctx context.Context) (*resources.RemoteResources, error) {
	return h.loadExportable(ctx, true, nil)
}

// loadExportable lists SQL model sources with or without an externalId. Unmanaged ones
// take an id from idNamer; managed ones keep their externalId.
func (h *Handler) loadExportable(ctx context.Context, managed bool, idNamer namer.Namer) (*resources.RemoteResources, error) {
	collection := resources.NewRemoteResources()
	// Listed unfiltered: hasExternalId=false matches only NULL, and a source
	// stored with externalId "" is just as unmanaged (see
	// LoadResourcesFromRemote).
	sources, err := h.client.ListRetlSources(ctx, retlClient.WithSourceType(modelSourceTypeFilter))
	if err != nil {
		return nil, fmt.Errorf("listing RETL sources: %w", err)
	}
	resourceMap := make(map[string]*resources.RemoteResource)
	for _, source := range sources.Data {
		if (source.ExternalID != "") != managed {
			continue
		}
		externalID := source.ExternalID
		if !managed {
			externalID, err = idNamer.Name(namer.ScopeName{
				Name:  source.Name,
				Scope: ResourceType,
			})
			if err != nil {
				return nil, fmt.Errorf("generating externalID for source %s: %w", source.Name, err)
			}
		}
		resourceMap[source.ID] = &resources.RemoteResource{
			ID:         source.ID,
			ExternalID: externalID,
			Data:       &source,
			Reference:  fmt.Sprintf("#%s:%s", ResourceKind, externalID),
		}
	}
	collection.Set(ResourceType, resourceMap)
	return collection, nil
}

func (h *Handler) FormatForExport(collection *resources.RemoteResources, idNamer namer.Namer, inputResolver resolver.ReferenceResolver) ([]writer.FormattableEntity, []importmanifest.ImportEntry, error) {
	sources := collection.GetAll(ResourceType)
	if len(sources) == 0 {
		return nil, nil, nil
	}
	workspaceMetadata := specs.WorkspaceImportMetadata{
		Resources: make([]specs.ImportIds, 0),
	}
	var result []writer.FormattableEntity
	var entries []importmanifest.ImportEntry
	for _, source := range sources {
		sourceData, ok := source.Data.(*retlClient.RETLSource)
		if !ok {
			return nil, nil, fmt.Errorf("unable to cast resource to retl source")
		}
		cfg, err := retlClient.DecodeConfig[retlClient.RETLSQLModelConfig](sourceData.Config)
		if err != nil {
			return nil, nil, fmt.Errorf("decoding SQL model config for source %s: %w", sourceData.ID, err)
		}
		urn := resources.URN(source.ExternalID, ResourceType)
		entries = append(entries, importmanifest.ImportEntry{
			WorkspaceID: sourceData.WorkspaceID,
			URN:         urn,
			RemoteID:    source.ID,
		})

		// Matched models (import --merge) adopt an existing local spec:
		// manifest entry only — no spec file is written for them.
		if source.MatchedWith != nil {
			continue
		}

		workspaceMetadata.WorkspaceID = sourceData.WorkspaceID
		workspaceMetadata.Resources = []specs.ImportIds{
			{
				URN:      urn,
				RemoteID: source.ID,
			},
		}

		metadata := specs.Metadata{
			Name: source.ExternalID,
			Import: &specs.WorkspacesImportMetadata{
				Workspaces: []specs.WorkspaceImportMetadata{workspaceMetadata},
			},
		}

		metadataMap, err := metadata.ToMap()
		if err != nil {
			return nil, nil, err
		}

		accountKey, account := ExportAccount(sourceData.AccountID, inputResolver)
		spec := &specs.Spec{
			Version:  specs.SpecVersionV1,
			Kind:     ResourceKind,
			Metadata: metadataMap,
			Spec: map[string]interface{}{
				DisplayNameKey:      sourceData.Name,
				DescriptionKey:      cfg.Description,
				accountKey:          account,
				PrimaryKeyKey:       cfg.PrimaryKey,
				SQLKey:              cfg.Sql,
				SourceDefinitionKey: sourceData.SourceDefinitionName,
				EnabledKey:          sourceData.IsEnabled,
				IDKey:               source.ExternalID,
			},
		}
		result = append(result, writer.FormattableEntity{
			Content:      spec,
			RelativePath: filepath.Join(h.importDir, fmt.Sprintf("%s.yaml", source.ExternalID)),
		})
	}
	return result, entries, nil
}

func toResourceData(source *retlClient.RETLSource) (*resources.ResourceData, error) {
	cfg, err := retlClient.DecodeConfig[retlClient.RETLSQLModelConfig](source.Config)
	if err != nil {
		return nil, fmt.Errorf("decoding SQL model config for source %s: %w", source.ID, err)
	}
	result := resources.ResourceData{
		DisplayNameKey:      source.Name,
		DescriptionKey:      cfg.Description,
		AccountIDKey:        source.AccountID,
		PrimaryKeyKey:       cfg.PrimaryKey,
		SQLKey:              cfg.Sql,
		IDKey:               source.ID,
		SourceTypeKey:       source.SourceType,
		EnabledKey:          source.IsEnabled,
		SourceDefinitionKey: source.SourceDefinitionName,
	}
	if source.CreatedAt != nil {
		result[CreatedAtKey] = source.CreatedAt
	}

	if source.UpdatedAt != nil {
		result[UpdatedAtKey] = source.UpdatedAt
	}
	return &result, nil
}

func toRETLSQLModelConfig(data resources.ResourceData) retlClient.RETLSQLModelConfig {
	description, ok := data[DescriptionKey].(string)
	if !ok {
		description = data[DisplayNameKey].(string)
	}
	return retlClient.RETLSQLModelConfig{
		PrimaryKey:  data[PrimaryKeyKey].(string),
		Sql:         data[SQLKey].(string),
		Description: description,
	}
}
