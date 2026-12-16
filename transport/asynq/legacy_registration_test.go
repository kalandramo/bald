package asynq

import (
	"testing"

	"github.com/hibiken/asynq"
	"github.com/stretchr/testify/require"
)

func TestDeprecatedRegisterSubscriberDelegatesToContextAwareRegistration(t *testing.T) {
	t.Run("raw payload", func(t *testing.T) {
		srv := NewServer()
		var gotType string
		var gotPayload MessagePayload
		require.NoError(t, srv.RegisterSubscriber("legacy.raw", func(taskType string, payload MessagePayload) error {
			gotType, gotPayload = taskType, payload
			return nil
		}, nil))

		payload := []byte("raw")
		require.NoError(t, srv.mux.ProcessTask(t.Context(), asynq.NewTask("legacy.raw", payload)))
		require.Equal(t, "legacy.raw", gotType)
		require.Equal(t, payload, gotPayload)
	})

	t.Run("generic payload", func(t *testing.T) {
		srv := NewServer()
		var got *TaskPayload
		require.NoError(t, RegisterSubscriber[TaskPayload](srv, "legacy.generic", func(_ string, payload *TaskPayload) error {
			got = payload
			return nil
		}))

		require.NoError(t, srv.mux.ProcessTask(t.Context(), asynq.NewTask("legacy.generic", []byte("{\"message\":\"legacy\"}"))))
		require.Equal(t, &TaskPayload{Message: "legacy"}, got)
	})
}

func TestDeprecatedRegisterSubscriberKeepsStartedGuard(t *testing.T) {
	srv := NewServer()
	srv.started.Store(true)
	err := srv.RegisterSubscriber("legacy.started", func(string, MessagePayload) error { return nil }, nil)
	require.EqualError(t, err, "cannot register handler, server already started")

	err = RegisterSubscriber[TaskPayload](srv, "legacy.started.generic", func(string, *TaskPayload) error { return nil })
	require.EqualError(t, err, "cannot register handler, server already started")
}
