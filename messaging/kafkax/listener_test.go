package kafkax_test

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/segmentio/kafka-go"

	"github.com/charmingruby/erebor/messaging/kafkax"
)

type testReader struct {
	message kafka.Message
	calls   []string
}

func (r *testReader) FetchMessage(ctx context.Context) (kafka.Message, error) {
	r.calls = append(r.calls, "fetch")
	return r.message, ctx.Err()
}

func (r *testReader) CommitMessages(_ context.Context, messages ...kafka.Message) error {
	r.calls = append(r.calls, "commit")
	if len(messages) != 1 || messages[0].Offset != r.message.Offset {
		return errors.New("unexpected committed record")
	}

	return nil
}

func (r *testReader) Close() error {
	return nil
}

func TestListenCommitsOnlyAfterHandling(t *testing.T) {
	failure := errors.New("failed to persist record")
	cases := []struct {
		name    string
		failure error
		calls   []string
	}{
		{name: "success", calls: []string{"fetch", "handle", "commit", "fetch"}},
		{name: "handler failure", failure: failure, calls: []string{"fetch", "handle"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()

			reader := &testReader{message: kafka.Message{Topic: "ledger", Partition: 2, Offset: 7, HighWaterMark: 10}}
			listener := kafkax.NewTestListener(reader)
			err := listener.Listen(ctx, func(_ context.Context, record kafkax.Record) error {
				reader.calls = append(reader.calls, "handle")
				if record.Topic != "ledger" || record.Partition != 2 || record.Offset != 7 ||
					record.HighWaterMark != 10 {
					t.Fatalf("unexpected record: %+v", record)
				}
				if tc.failure != nil {
					return tc.failure
				}

				cancel()
				return nil
			})

			expectedError := tc.failure
			if expectedError == nil {
				expectedError = context.Canceled
			}
			if !errors.Is(err, expectedError) {
				t.Fatalf("Listen error = %v, want %v", err, expectedError)
			}
			if !reflect.DeepEqual(reader.calls, tc.calls) {
				t.Fatalf("calls = %v, want %v", reader.calls, tc.calls)
			}
		})
	}
}
