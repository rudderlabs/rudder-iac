package secret

import (
	"context"
	"strings"
)

type withoutRotationKey struct{}

// WithoutRotation marks ctx so provider updates leave remote secrets untouched.
// A bare context rotates, which keeps today's behavior for every other caller.
func WithoutRotation(ctx context.Context) context.Context {
	return context.WithValue(ctx, withoutRotationKey{}, true)
}

// RotationDisabled reports whether updates under ctx must not send secrets.
func RotationDisabled(ctx context.Context) bool {
	disabled, _ := ctx.Value(withoutRotationKey{}).(bool)
	return disabled
}

// StripSecrets returns a copy of config with every listed secret path removed,
// so an update that must not rotate secrets cannot send one by accident.
func StripSecrets(config map[string]any, secretKeys []string) map[string]any {
	if config == nil || len(secretKeys) == 0 {
		return config
	}
	out := cloneSecretConfig(config)
	remove := func(owner map[string]any, key string, _ []string) error {
		delete(owner, key)
		return nil
	}
	for _, key := range secretKeys {
		_ = walkSecretPath(out, strings.Split(key, "."), nil, remove)
	}
	return out
}
