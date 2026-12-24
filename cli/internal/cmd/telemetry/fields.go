package telemetry

// collected is every property a command event may carry. eventProps drops any
// other key, so a caller that passes a new one sends nothing until the key is
// added here, and TestEveryReportedKeyIsCollected fails until it is. Adding a
// key is a decision to collect it: list it in README.md's Telemetry section and
// in the telemetry command's help text too.
//
// Values are flags, counts, booleans, catalog names such as an account
// definition, and the ids below. None is text a user wrote into a spec.
var collected = map[string]bool{
	// Set by eventProps for every command.
	"command":              true,
	"errored":              true,
	"stage":                true, // pre_run or invalid_input
	"failure_class":        true, // validation, auth, conflict, upstream or other
	"rule_ids":             true, // ids of the validation rules that failed
	"interface":            true, // human, agent, ci or unknown
	"session_id":           true, // random, see correlation.go
	"project_id":           true, // keyed hash, see correlation.go
	"experimental":         true, // the experimental flags in effect
	"ci_platform":          true,
	"cli_workflow_version": true,
	"agent":                true,
	"skill":                true,
	"workspace_id":         true,

	// Passed by single commands. Each is a flag value, a boolean or a count.
	"all":          true,
	"category":     true,
	"confirm":      true,
	"definition":   true,
	"dryRun":       true,
	"fixedPort":    true,
	"format":       true,
	"from_version": true,
	"has_id":       true,
	"interactive":  true,
	"json":         true,
	"limit":        true,
	"listing":      true,
	"local":        true,
	"loopbackBind": true,
	"modified":     true,
	"noBrowser":    true,
	"platform":     true,
	"snapshot":     true,
	"source":       true,
	"store":        true,
	"to_version":   true,
	"type":         true,
	"verbose":      true,
	"writeSpec":    true,
}

// neverSend is DEX-907's list of what CLI telemetry must not carry: diagnostic
// messages, file paths, spec content, resource names and workspace names. It
// names the keys such data has had or would most likely get. collected is what
// enforces the rule; TestNeverSendIsNotCollected keeps the two lists apart.
var neverSend = []string{
	// Diagnostic messages: an error's text can quote spec content and names.
	"error", "error_message", "errorMessage", "message", "diagnostic", "diagnostics",
	// File paths. location and sqlLocation were sent before DEX-907.
	"location", "sqlLocation", "path", "file", "filename", "dir", "directory", "cwd",
	// Spec content.
	"spec", "specs", "content", "yaml", "sql", "query",
	// Resource names. localID and remoteID were sent by import retl-sources.
	"name", "localID", "remoteID", "local_id", "remote_id", "resource", "resource_id", "resource_name", "urn",
	// Workspace names, and anything that names the person.
	"workspace_name", "workspaceName", "user_id", "userId", "email",
	// Credentials.
	"token", "access_token", "secret", "password",
}
