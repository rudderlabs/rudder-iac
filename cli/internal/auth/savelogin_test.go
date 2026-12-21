package auth

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type memStore struct {
	tokens  map[string]string
	setErr  error
	deleted []string
}

func (m *memStore) Get(account string) (string, error) {
	if t, ok := m.tokens[account]; ok {
		return t, nil
	}
	return "", ErrTokenNotFound
}

func (m *memStore) Set(account, token string) error {
	if m.setErr != nil {
		return m.setErr
	}
	m.tokens[account] = token
	return nil
}

func (m *memStore) Delete(account string) error {
	m.deleted = append(m.deleted, account)
	delete(m.tokens, account)
	return nil
}

func TestSaveLogin(t *testing.T) {
	t.Parallel()

	grant := &TokenGrant{AccessToken: "new-pat"}
	failConfig := func(*TokenGrant) error { return errors.New("disk full") }

	t.Run("stores the token and records the login", func(t *testing.T) {
		t.Parallel()

		store := &memStore{tokens: map[string]string{}}
		var recorded *TokenGrant

		err := saveLogin(store, "acct", grant, nil, func(g *TokenGrant) error { recorded = g; return nil })

		require.NoError(t, err)
		assert.Equal(t, "new-pat", store.tokens["acct"])
		assert.Same(t, grant, recorded)
	})

	t.Run("a keychain failure records nothing", func(t *testing.T) {
		t.Parallel()

		store := &memStore{tokens: map[string]string{}, setErr: errors.New("no keychain")}
		called := false

		err := saveLogin(store, "acct", grant, nil, func(*TokenGrant) error { called = true; return nil })

		require.ErrorContains(t, err, "storing token in keychain")
		assert.False(t, called)
	})

	t.Run("a config failure removes the new token when there was no login before", func(t *testing.T) {
		t.Parallel()

		store := &memStore{tokens: map[string]string{}}

		err := saveLogin(store, "acct", grant, nil, failConfig)

		require.ErrorContains(t, err, "recording the login in the config file")
		assert.NotContains(t, store.tokens, "acct")
	})

	t.Run("a config failure puts the previous token back", func(t *testing.T) {
		t.Parallel()

		store := &memStore{tokens: map[string]string{"acct": "old-pat"}}

		err := saveLogin(store, "acct", grant, &storedLogin{token: "old-pat"}, failConfig)

		require.Error(t, err)
		assert.Equal(t, "old-pat", store.tokens["acct"], "the config still names the old token, so the keychain must hold it")
	})

}
