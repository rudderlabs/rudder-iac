package telemetry

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/rudderlabs/rudder-iac/cli/internal/config"
)

// sessionIdle is how long the CLI can go unused before the next command starts
// a new session.
const sessionIdle = 30 * time.Minute

// processStart is when this run of the CLI began. Session expiry is measured
// from it, not from the moment the event is built: the tracking call is
// deferred to the end of the command, so an apply or a sources listen that runs
// longer than sessionIdle would otherwise open a new session as it finishes and
// leave the validate before it looking abandoned.
var processStart = time.Now()

// localState is kept next to the config file and never sent. Salt keys the
// project hash, so a project_id cannot be reversed by hashing common paths.
type localState struct {
	Salt      string    `json:"salt"`
	SessionID string    `json:"sessionId"`
	LastSeen  time.Time `json:"lastSeen"`
}

// stateFile is a variable so tests can keep the state out of the config directory.
var stateFile = func() string {
	return filepath.Join(config.GetConfigDir(), "telemetry.json")
}

// run holds the session this process reports. The API client sends it in a
// header before the command's event is built, and the warehouse joins the two
// on it, so both must carry the same id even when another command moves the
// state file on in between.
var run struct {
	sync.Mutex
	sessionID string
}

// SessionID returns the session this run of the CLI reports, for the API client
// to send in client.SessionIDHeader. It returns "" when telemetry is off, which
// covers DO_NOT_TRACK, so an opted-out run sends no header and stays unlinked
// on the server as it is on the client.
func SessionID() string {
	if !telemetryReady() {
		return ""
	}
	sessionID, _ := runCorrelationIDs()
	return sessionID
}

// ResetSession ends the current session, so the next id this run or the next
// command asks for is a new one. auth login calls it before it signs in and
// auth logout after it reports, so a session never spans two logins and every
// API call in it belongs to one user.
func ResetSession() {
	// No telemetryReady check: a DO_NOT_TRACK logout must still clear the
	// session a tracked run left on disk, or the next user inherits it.
	run.Lock()
	defer run.Unlock()

	run.sessionID = ""
	path := stateFile()
	state := readState(path)
	if state.SessionID == "" {
		return
	}
	state.SessionID = ""
	if err := writeState(path, state); err != nil {
		log.Debug("could not clear the telemetry session", "error", err)
	}
}

// runCorrelationIDs returns this run's ids and keeps its session for the rest
// of the run.
func runCorrelationIDs() (sessionID, projectID string) {
	run.Lock()
	defer run.Unlock()

	sessionID, projectID = correlationIDs(stateFile(), processStart, time.Now(), run.sessionID)
	run.sessionID = sessionID
	return sessionID, projectID
}

func readState(path string) localState {
	var state localState
	if data, err := os.ReadFile(path); err == nil {
		// An unreadable file leaves state empty and both ids start again.
		_ = json.Unmarshal(data, &state)
	}
	return state
}

// correlationIDs returns the session_id and project_id of a command that
// started at started and is reporting at now, and records the run in the state
// file at path. A project_id of "" means there is none to report. A non-empty
// pinned is the session the run already reported, and it is kept.
//
// A session is a run of commands on this machine with no gap longer than
// sessionIdle. A coding agent starts a new shell for every command, so the
// commands share no parent process, terminal or environment to key on; the
// time they run at is what they share.
// ponytail: two agents or terminals working at the same time on one machine
// share a session_id. Split them by project_id, or key on an id the agent
// exports if that is not enough.
func correlationIDs(path string, started, now time.Time, pinned string) (sessionID, projectID string) {
	state := readState(path)

	freshSalt := state.Salt == ""
	if freshSalt {
		state.Salt = uuid.NewString()
	}
	sessionID = state.SessionID
	switch {
	case pinned != "":
		// The event keeps the pinned session. The file only does when it still
		// holds it: a login or logout in another terminal may have replaced or
		// cleared it, and writing the old id back would link two accounts.
		sessionID = pinned
		if state.SessionID == pinned {
			state.LastSeen = now
		}
	case state.SessionID == "" || started.Sub(state.LastSeen) > sessionIdle:
		sessionID = uuid.NewString()
		state.SessionID = sessionID
		state.LastSeen = now
	default:
		state.LastSeen = now
	}

	// A pinned id that is not the stored one means another command moved the
	// session on while this one ran. Leave the file alone: writing it back, even
	// unchanged, can undo a login or logout that finished after the read above.
	// A fresh salt still needs saving.
	stale := pinned != "" && state.SessionID != pinned
	saved := true
	if !stale || freshSalt {
		// Without the write the ids last for this command only, which still sends
		// nothing it should not.
		saved = writeState(path, state) == nil
	}

	// A fresh salt that could not be saved is fresh again on the next command,
	// so its hash never repeats and every run would look like its own project.
	// No project_id counts the run once; a unique one counts it as a project.
	root := projectRoot()
	if root == "" || (freshSalt && !saved) {
		return sessionID, ""
	}

	mac := hmac.New(sha256.New, []byte(state.Salt))
	mac.Write([]byte(root))

	return sessionID, hex.EncodeToString(mac.Sum(nil))
}

// writeState replaces the file in one rename, so a command running at the same
// time never reads half a file and throws the salt away.
func writeState(path string, state localState) error {
	data, err := json.Marshal(state)
	if err != nil {
		return err
	}

	tmp, err := os.CreateTemp(filepath.Dir(path), "telemetry-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())

	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}

	return os.Rename(tmp.Name(), path)
}

// projectRoot returns the directory that stands for the project: the git
// checkout holding the working directory, or the working directory itself
// outside a checkout. It returns "" when there is no working directory to read.
//
// It reads no flag on purpose. A command that fails in PreRunE reports only its
// stage, with no flags at all, so keying on --location put the failure and the
// retry that succeeded under two different projects whenever the flag pointed
// outside the working directory, or the command ran outside a checkout.
// ponytail: `-l ../other-repo` counts under the checkout the command ran from.
// Pass the flag in from trackHook if that split is ever worth the split runs.
func projectRoot() string {
	dir, err := os.Getwd()
	if err != nil {
		return ""
	}

	for root := dir; ; root = filepath.Dir(root) {
		if _, err := os.Stat(filepath.Join(root, ".git")); err == nil {
			return root
		}
		if root == filepath.Dir(root) {
			return dir
		}
	}
}
