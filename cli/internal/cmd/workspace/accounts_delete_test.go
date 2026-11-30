package workspace

import (
	"bytes"
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/rudderlabs/rudder-iac/api/client"
)

type fakeAccountStore struct {
	account   *client.Account
	getErr    error
	deleteErr error
	deleted   []string
}

func (f *fakeAccountStore) Get(context.Context, string) (*client.Account, error) {
	return f.account, f.getErr
}

func (f *fakeAccountStore) Delete(_ context.Context, id string) error {
	f.deleted = append(f.deleted, id)
	return f.deleteErr
}

func newTestAccount(externalID string) *client.Account {
	a := &client.Account{ID: "acc-1", Name: "Stale Snowflake", ExternalID: externalID}
	a.Definition.Type = "snowflake"
	return a
}

func TestDeleteAccount(t *testing.T) {
	const blockedMsg = "This account can't be removed because it is being used by sources: src-1."

	tests := []struct {
		name        string
		store       *fakeAccountStore
		answer      bool
		yes         bool
		wantErr     string
		wantPrompts int
		wantDeleted []string
		wantOut     string
	}{
		{
			name:        "confirmed delete",
			store:       &fakeAccountStore{account: newTestAccount("")},
			answer:      true,
			wantPrompts: 1,
			wantDeleted: []string{"acc-1"},
			wantOut:     "Name: Stale Snowflake\nType: snowflake\nID:   acc-1\nDeleted account \"Stale Snowflake\".\n",
		},
		{
			name:        "declined prompt deletes nothing",
			store:       &fakeAccountStore{account: newTestAccount("")},
			answer:      false,
			wantPrompts: 1,
			wantOut:     "Name: Stale Snowflake\nType: snowflake\nID:   acc-1\nCancelled, nothing was deleted.\n",
		},
		{
			name:        "yes skips the prompt",
			store:       &fakeAccountStore{account: newTestAccount("")},
			yes:         true,
			wantDeleted: []string{"acc-1"},
			wantOut:     "Name: Stale Snowflake\nType: snowflake\nID:   acc-1\nDeleted account \"Stale Snowflake\".\n",
		},
		{
			name: "account in use surfaces the API message",
			store: &fakeAccountStore{
				account:   newTestAccount(""),
				deleteErr: &client.APIError{HTTPStatusCode: 409, Message: blockedMsg},
			},
			yes:         true,
			wantErr:     blockedMsg,
			wantDeleted: []string{"acc-1"},
			wantOut:     "Name: Stale Snowflake\nType: snowflake\nID:   acc-1\n",
		},
		{
			name:    "unknown account",
			store:   &fakeAccountStore{getErr: &client.APIError{HTTPStatusCode: 404, Message: "not found"}},
			yes:     true,
			wantErr: `account "acc-1" not found`,
		},
		{
			name:    "managed account is refused",
			store:   &fakeAccountStore{account: newTestAccount("snowflake-prod")},
			yes:     true,
			wantErr: "remove it from the spec and run 'rudder-cli apply'",
		},
		{
			name:    "lookup failure",
			store:   &fakeAccountStore{getErr: errors.New("boom")},
			yes:     true,
			wantErr: "getting account",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var (
				out     bytes.Buffer
				prompts int
			)
			confirm := func(string) (bool, error) {
				prompts++
				return tt.answer, nil
			}

			err := deleteAccount(context.Background(), tt.store, &out, confirm, "acc-1", tt.yes)

			if tt.wantErr != "" {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.wantErr)
			} else {
				require.NoError(t, err)
			}
			assert.Equal(t, tt.wantPrompts, prompts)
			assert.Equal(t, tt.wantDeleted, tt.store.deleted)
			assert.Equal(t, tt.wantOut, out.String())
		})
	}
}

func TestDeleteAccount_InUseErrorKeepsRemedy(t *testing.T) {
	store := &fakeAccountStore{
		account:   newTestAccount(""),
		deleteErr: &client.APIError{HTTPStatusCode: 409, Message: "This account can't be removed because it is being used by sources: src-1."},
	}

	err := deleteAccount(context.Background(), store, &bytes.Buffer{}, nil, "acc-1", true)

	assert.ErrorContains(t, err, "Point them at another account or remove them from the project")
}
