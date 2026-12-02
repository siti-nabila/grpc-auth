package test_scenarios

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/siti-nabila/grpc-auth/internal/features/common"
	"github.com/siti-nabila/grpc-auth/tests/shared/testutils"
)

func CredentialWork() []testutils.Scenario {
	return []testutils.Scenario{{Name: "credential permits reject busy transactions and release on panic or cancellation", Run: credentialWork}}
}

func credentialWork(t *testing.T) {
	slots := make(chan struct{}, 1)
	slots <- struct{}{}
	busy := errors.New("busy")
	unexpected := func() (bool, error) { return false, errors.New("work started without capacity") }
	if _, err := common.CredentialWork(context.Background(), slots, busy, unexpected); !errors.Is(err, busy) {
		t.Fatal("nonblocking acquisition did not report busy")
	}
	ctx, cancel := context.WithCancel(context.Background())
	result := make(chan error, 1)
	go func() {
		_, err := common.CredentialWork(ctx, slots, nil, unexpected)
		result <- err
	}()
	cancel()
	select {
	case err := <-result:
		if !errors.Is(err, context.Canceled) {
			t.Fatal("queued work did not preserve cancellation", err)
		}
	case <-time.After(time.Second):
		t.Fatal("queued work did not return")
	}
	<-slots
	func() {
		defer func() {
			if recover() != "fixture" {
				t.Error("work panic did not propagate")
			}
		}()
		_, _ = common.CredentialWork(context.Background(), slots, nil, func() (bool, error) { panic("fixture") })
	}()
	if ok, err := common.CredentialWork(context.Background(), slots, busy, func() (bool, error) { return true, nil }); !ok || err != nil {
		t.Fatal("permit leaked during panic", err)
	}
}
