package sqlmodel

import (
	"github.com/rudderlabs/rudder-iac/cli/internal/resources"
)

type SourceDefinition string

// ResourceType is the type identifier for SQL Model resources
const (
	ResourceType = "retl-source-sql-model"
	ResourceKind = "retl-source-sql-model"
	MetadataName = "retl-source-sql-model"
	ImportPath   = "sql-models"

	LocalIDKey          = "local_id"
	DisplayNameKey      = "display_name"
	DescriptionKey      = "description"
	AccountIDKey        = "account_id"
	PrimaryKeyKey       = "primary_key"
	SourceDefinitionKey = "source_definition"
	EnabledKey          = "enabled"
	SQLKey              = "sql"
	FileKey             = "file"
	IDKey               = "id"
	// ExternalIDKey marks CLI-managed rows in List output and is how an
	// author addresses a source in a spec.
	ExternalIDKey = "externalId"
	SourceTypeKey = "source_type"
	CreatedAtKey  = "createdAt"
	UpdatedAtKey  = "updatedAt"

	SourceDefinitionPostgres   SourceDefinition = "postgres"
	SourceDefinitionRedshift   SourceDefinition = "redshift"
	SourceDefinitionSnowflake  SourceDefinition = "snowflake"
	SourceDefinitionBigQuery   SourceDefinition = "bigquery"
	SourceDefinitionMySQL      SourceDefinition = "mysql"
	SourceDefinitionDatabricks SourceDefinition = "databricks"
	SourceDefinitionTrino      SourceDefinition = "trino"
	SourceDefinitionMaxCompute SourceDefinition = "maxcompute"
)

// validSourceDefinitions contains all valid source definition values
var validSourceDefinitions = map[SourceDefinition]bool{
	SourceDefinitionPostgres:   true,
	SourceDefinitionRedshift:   true,
	SourceDefinitionSnowflake:  true,
	SourceDefinitionBigQuery:   true,
	SourceDefinitionMySQL:      true,
	SourceDefinitionDatabricks: true,
	SourceDefinitionTrino:      true,
	SourceDefinitionMaxCompute: true,
}

type ImportResourceInfo struct {
	WorkspaceId string
	RemoteId    string
}

var importMetadata = map[string]*ImportResourceInfo{}

// isValidSourceDefinition checks if the given source definition is valid
func isValidSourceDefinition(sd SourceDefinition) bool {
	v, ok := validSourceDefinitions[sd]
	return ok && v
}

// SQLModelSpec represents the YAML specification for a SQL Model resource.
// JSON tags enable the typed rule engine's json.Marshal/Unmarshal round-trip;
// validate tags drive go-playground/validator checks.
type SQLModelSpec struct {
	ID               string           `json:"id"                mapstructure:"id"                validate:"required"`
	DisplayName      string           `json:"display_name"      mapstructure:"display_name"      validate:"required"`
	Description      string           `json:"description"       mapstructure:"description"`
	File             *string          `json:"file"              mapstructure:"file"`
	SQL              *string          `json:"sql"               mapstructure:"sql"               validate:"required_without=File,excluded_with=File"`
	AccountID        string           `json:"account_id"        mapstructure:"account_id"        validate:"required_without=Account,excluded_with=Account"`
	Account          string           `json:"account"           mapstructure:"account"           validate:"omitempty,pattern=account_ref"`
	PrimaryKey       string           `json:"primary_key"       mapstructure:"primary_key"       validate:"required"`
	SourceDefinition SourceDefinition `json:"source_definition" mapstructure:"source_definition" validate:"required,oneof=postgres redshift snowflake bigquery mysql databricks trino maxcompute"`
	Enabled          *bool            `json:"enabled"           mapstructure:"enabled"`
}

// SQLModelResource represents a processed SQL Model resource ready for API operations
type SQLModelResource struct {
	ID               string `json:"id"`
	DisplayName      string `json:"display_name"`
	Description      string `json:"description"`
	SQL              string `json:"sql"`
	AccountID        string `json:"account_id"`
	PrimaryKey       string `json:"primary_key"`
	SourceDefinition string `json:"source_definition"`
	Enabled          bool   `json:"enabled"`
	// AccountLocalID is the local id of the account the spec references, parsed
	// out of its "#account:<id>" form, and empty when the spec sets account_id.
	// Only loaded specs carry it: remote sources and dereferenced data hold the
	// resolved AccountID. Named for the parsed id because table.TableSpec's
	// Account field holds the raw reference instead.
	AccountLocalID string `json:"account"`
}

// accountValue is the resource's graph value under AccountIDKey: the raw id, or
// a reference that resolves to it.
func (s *SQLModelResource) accountValue() any {
	if s.AccountLocalID != "" {
		return AccountRef(s.AccountLocalID)
	}
	return s.AccountID
}

func (s *SQLModelResource) FromResourceData(data resources.ResourceData) {
	s.DisplayName = data[DisplayNameKey].(string)
	s.Description = data[DescriptionKey].(string)
	s.SQL = data[SQLKey].(string)
	s.AccountID = data[AccountIDKey].(string)
	s.PrimaryKey = data[PrimaryKeyKey].(string)
	s.SourceDefinition = data[SourceDefinitionKey].(string)
	s.Enabled = data[EnabledKey].(bool)
}

func (s *SQLModelResource) DiffUpstream(upstream *SQLModelResource) bool {
	if s.DisplayName != upstream.DisplayName {
		return true
	}
	if s.Description != upstream.Description {
		return true
	}
	if s.AccountID != upstream.AccountID {
		return true
	}
	if s.PrimaryKey != upstream.PrimaryKey {
		return true
	}
	if s.Enabled != upstream.Enabled {
		return true
	}
	return s.SQL != upstream.SQL
}
