package common

import "context"

// CredentialWork limits concurrent hashing and verification across auth flows.
func CredentialWork[T any](ctx context.Context, slots chan struct{}, busy error, work func() (T, error)) (T, error) {
	var zero T
	if err := ctx.Err(); err != nil {
		return zero, err
	}
	if slots != nil {
		if busy != nil {
			select {
			case slots <- struct{}{}:
			default:
				return zero, busy
			}
		} else {
			select {
			case slots <- struct{}{}:
			case <-ctx.Done():
				return zero, ctx.Err()
			}
		}
		defer func() { <-slots }()
		if err := ctx.Err(); err != nil {
			return zero, err
		}
	}
	return work()
}
