package telemetry

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/rudderlabs/rudder-iac/cli/internal/config"
)

// useTempState keeps the state file out of the real config directory, which
// building an event's properties would otherwise write to.
func useTempState(t *testing.T) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "telemetry.json")
	original := stateFile
	stateFile = func() string { return path }
	// A session pinned by an earlier test would otherwise carry over, since
	// the run's session lasts for the whole process.
	run.sessionID = ""
	t.Cleanup(func() {
		stateFile = original
		run.sessionID = ""
	})

	return path
}

// useReady stands in for telemetry that Initialise turned on, or off.
func useReady(t *testing.T, ready bool) {
	t.Helper()

	original := telemetryReady
	telemetryReady = func() bool { return ready }
	t.Cleanup(func() { telemetryReady = original })
}

// TestRunSession covers the session the API client sends as a header: it has
// to be the one the command's event reports, or the warehouse cannot join them.
func TestRunSession(t *testing.T) {
	t.Run("the header and the event carry the same session", func(t *testing.T) {
		useTempState(t)
		useReady(t, true)

		header := SessionID()
		props := eventProps("apply", nil)

		require.NotEmpty(t, header)
		assert.Equal(t, header, props["session_id"])
	})

	t.Run("the run keeps its session when another command moves the state on", func(t *testing.T) {
		path := useTempState(t)
		useReady(t, true)

		header := SessionID()
		// Another terminal signs in while this command runs.
		require.NoError(t, writeState(path, localState{Salt: "s", SessionID: "other", LastSeen: time.Now()}))

		assert.Equal(t, header, eventProps("apply", nil)["session_id"])
	})

	t.Run("a later command in the same login reuses the session", func(t *testing.T) {
		useTempState(t)
		useReady(t, true)

		first := SessionID()
		run.sessionID = "" // the next process starts with nothing pinned

		assert.Equal(t, first, SessionID())
	})

	t.Run("telemetry off sends no header and writes no state", func(t *testing.T) {
		path := useTempState(t)
		useReady(t, false)

		assert.Empty(t, SessionID())

		_, err := os.Stat(path)
		assert.True(t, os.IsNotExist(err), "a disabled run wrote %s", path)
	})

	t.Run("a login starts a new session", func(t *testing.T) {
		useTempState(t)
		useReady(t, true)

		before := SessionID()
		ResetSession()
		after := SessionID()

		require.NotEmpty(t, after)
		assert.NotEqual(t, before, after)

		run.sessionID = "" // the next command after the login keeps it
		assert.Equal(t, after, SessionID())
	})

	t.Run("a logout ends the session for the next command", func(t *testing.T) {
		path := useTempState(t)
		useReady(t, true)

		before := SessionID()
		ResetSession()

		assert.Empty(t, readState(path).SessionID)
		assert.NotEmpty(t, readState(path).Salt, "a reset keeps the project key")
		run.sessionID = ""
		assert.NotEqual(t, before, SessionID())
	})

	t.Run("a reset with telemetry off still clears the session", func(t *testing.T) {
		path := useTempState(t)
		require.NoError(t, writeState(path, localState{Salt: "s", SessionID: "kept", LastSeen: time.Now()}))
		useReady(t, false)

		ResetSession()

		assert.Empty(t, readState(path).SessionID)
	})

	t.Run("a command that pinned an older session does not write it back", func(t *testing.T) {
		path := useTempState(t)
		now := time.Now()
		require.NoError(t, writeState(path, localState{Salt: "s", SessionID: "s2", LastSeen: now}))

		got, _ := correlationIDs(path, now.Add(time.Minute), now.Add(time.Minute), "s1")

		assert.Equal(t, "s1", got)
		after := readState(path)
		assert.Equal(t, "s2", after.SessionID)
		assert.True(t, after.LastSeen.Equal(now), "the file is left as it was")
	})

	t.Run("a command that pinned a session cleared by logout does not revive it", func(t *testing.T) {
		path := useTempState(t)
		now := time.Now()
		require.NoError(t, writeState(path, localState{Salt: "s", LastSeen: now}))

		got, _ := correlationIDs(path, now.Add(time.Minute), now.Add(time.Minute), "s1")

		assert.Equal(t, "s1", got)
		after := readState(path)
		assert.Empty(t, after.SessionID)
		assert.True(t, after.LastSeen.Equal(now), "the file is left as it was")
	})
}

func TestSessionID(t *testing.T) {
	start := time.Date(2026, 11, 21, 10, 0, 0, 0, time.UTC)

	tests := []struct {
		name     string
		gap      time.Duration
		wantSame bool
	}{
		{name: "the next command a second later", gap: time.Second, wantSame: true},
		{name: "a command at the idle limit", gap: sessionIdle, wantSame: true},
		{name: "a command after the idle limit", gap: sessionIdle + time.Second, wantSame: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "telemetry.json")

			first, _ := correlationIDs(path, start, start, "")
			second, _ := correlationIDs(path, start.Add(tt.gap), start.Add(tt.gap), "")

			require.NotEmpty(t, first)
			assert.Equal(t, tt.wantSame, first == second)
		})
	}

	t.Run("every command extends the session", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "telemetry.json")

		first, _ := correlationIDs(path, start, start, "")
		correlationIDs(path, start.Add(20*time.Minute), start.Add(20*time.Minute), "")
		third, _ := correlationIDs(path, start.Add(40*time.Minute), start.Add(40*time.Minute), "")

		assert.Equal(t, first, third)
	})

	// The tracking call is deferred to the end of the command, so the session
	// has to expire on when the command started, not on when it reported.
	t.Run("a command that runs longer than the idle limit keeps its session", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "telemetry.json")

		validate, _ := correlationIDs(path, start, start, "")
		apply, _ := correlationIDs(path, start.Add(time.Minute), start.Add(time.Minute+time.Hour), "")

		assert.Equal(t, validate, apply)
	})

	t.Run("a damaged state file starts a new session", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "telemetry.json")

		first, _ := correlationIDs(path, start, start, "")
		require.NoError(t, os.WriteFile(path, []byte("{"), 0o600))
		second, _ := correlationIDs(path, start.Add(time.Second), start.Add(time.Second), "")

		assert.NotEmpty(t, second)
		assert.NotEqual(t, first, second)
	})
}

func TestProjectID(t *testing.T) {
	// repo is a git checkout with specs in a subdirectory; bare has no checkout
	// around it.
	repo, other, bare := t.TempDir(), t.TempDir(), t.TempDir()
	for _, dir := range []string{repo, other} {
		require.NoError(t, os.MkdirAll(filepath.Join(dir, ".git"), 0o755))
	}
	require.NoError(t, os.MkdirAll(filepath.Join(repo, "specs", "prod"), 0o755))
	require.NoError(t, os.MkdirAll(filepath.Join(bare, "specs"), 0o755))

	// idFrom runs a command from cwd against one state file, so two calls share
	// a salt and only the directory differs.
	idFrom := func(t *testing.T, path, cwd string) string {
		t.Helper()

		t.Chdir(cwd)
		now := time.Now()
		_, projectID := correlationIDs(path, now, now, "")
		require.Len(t, projectID, 64)

		return projectID
	}

	tests := []struct {
		name     string
		a, b     string
		wantSame bool
	}{
		{
			name:     "a subdirectory of a checkout is the checkout",
			a:        repo,
			b:        filepath.Join(repo, "specs", "prod"),
			wantSame: true,
		},
		{name: "two checkouts", a: repo, b: other, wantSame: false},
		{
			name:     "outside a checkout a subdirectory is its own project",
			a:        bare,
			b:        filepath.Join(bare, "specs"),
			wantSame: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "telemetry.json")

			assert.Equal(t, tt.wantSame, idFrom(t, path, tt.a) == idFrom(t, path, tt.b))
		})
	}

	t.Run("another machine hashes the same directory to another id", func(t *testing.T) {
		here := idFrom(t, filepath.Join(t.TempDir(), "telemetry.json"), repo)
		there := idFrom(t, filepath.Join(t.TempDir(), "telemetry.json"), repo)

		assert.NotEqual(t, here, there)
	})

	// A salt that cannot be saved is new on every command, so its hash never
	// repeats and every run would count as its own project. Reporting no
	// project_id counts the run once instead.
	t.Run("a salt that could not be saved reports no project", func(t *testing.T) {
		dir := readOnlyDir(t)
		now := time.Now()

		sessionID, projectID := correlationIDs(filepath.Join(dir, "telemetry.json"), now, now, "")

		assert.NotEmpty(t, sessionID)
		assert.Empty(t, projectID)
	})

	t.Run("a salt saved earlier still reports a project when the write fails", func(t *testing.T) {
		dir := readOnlyDir(t)
		path := filepath.Join(dir, "telemetry.json")
		require.NoError(t, os.Chmod(dir, 0o700))
		require.NoError(t, os.WriteFile(path, []byte(`{"salt":"kept"}`), 0o600))
		require.NoError(t, os.Chmod(dir, 0o500))

		now := time.Now()
		_, projectID := correlationIDs(path, now, now, "")

		assert.Len(t, projectID, 64)
	})
}

// readOnlyDir returns a directory no file can be created in, which is how the
// state file fails to save. It skips when the test user writes to it anyway, as
// root does.
func readOnlyDir(t *testing.T) string {
	t.Helper()

	dir := t.TempDir()
	require.NoError(t, os.Chmod(dir, 0o500))
	t.Cleanup(func() { _ = os.Chmod(dir, 0o700) })

	probe, err := os.CreateTemp(dir, "probe-*")
	if err == nil {
		probe.Close()
		t.Skip("this user can write to a read-only directory, so the save cannot be made to fail")
	}

	return dir
}

// TestEventPropsCarryNoPath fails if a path a command passes reaches the event.
// It compares the whole map rather than looking for words, so a key that slips
// through fails it whatever the key holds.
func TestEventPropsCarryNoPath(t *testing.T) {
	clearCIEnv(t)
	// Agent and Skill read these two before anything they detect, so the agent
	// properties are the same from a coding agent's shell as from a person's.
	t.Setenv("RUDDERSTACK_CLI_AGENT", "test-agent")
	t.Setenv("RUDDERSTACK_CLI_SKILL", "")
	config.InitConfig(filepath.Join(t.TempDir(), "config.json"))
	workspaceID.Store("")
	t.Cleanup(func() { workspaceID.Store("") })

	project := filepath.Join(t.TempDir(), "acme-tracking")
	require.NoError(t, os.MkdirAll(filepath.Join(project, "models"), 0o755))
	t.Chdir(project)

	// Every experimental flag is off under a fresh config, so this is the value
	// eventProps reports without restating the flag names.
	var experimental map[string]any
	flags, err := json.Marshal(config.ExperimentalConfig{})
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal(flags, &experimental))

	for _, tt := range []struct {
		name   string
		extras []KV
	}{
		{name: "an absolute location", extras: []KV{{K: "location", V: project}}},
		{name: "a relative location", extras: []KV{{K: "location", V: "./models"}}},
		{name: "no location"},
		{
			name:   "a location and a SQL location",
			extras: []KV{{K: "location", V: "."}, {K: "sqlLocation", V: "models/orders.sql"}},
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			useTempState(t)

			props := eventProps("apply", nil, append(tt.extras, KV{K: "dryRun", V: true})...)

			assert.NotEmpty(t, props["session_id"])
			assert.Len(t, props["project_id"], 64)
			delete(props, "session_id")
			delete(props, "project_id")

			assert.Equal(t, map[string]interface{}{
				"command":      "apply",
				"errored":      false,
				"interface":    "agent",
				"dryRun":       true,
				"agent":        "test-agent",
				"experimental": experimental,
			}, props)
		})
	}
}

// A run that sends nothing must not leave a state file behind: a user who
// opted out should see no telemetry.json at all.
func TestTrackCommandWritesNoStateWhenTelemetryIsNotReady(t *testing.T) {
	state := useTempState(t)

	originalReady := telemetryReady
	telemetryReady = func() bool { return false }
	reported.Store(false)
	t.Cleanup(func() {
		telemetryReady = originalReady
		reported.Store(false)
	})

	trackCommand("apply", nil)

	_, err := os.Stat(state)
	assert.True(t, os.IsNotExist(err), "a disabled run wrote %s", state)
}
