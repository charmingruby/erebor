// Package kafkax provides Kafka consumer-group listeners and publishers.
package kafkax

import (
	"context"
	"errors"
	"fmt"
	"sync/atomic"
	"time"

	"github.com/segmentio/kafka-go"
)

// Record contains the Kafka message and its position in the partition.
type Record struct {
	Time          time.Time
	Topic         string
	Key           []byte
	Value         []byte
	Partition     int
	Offset        int64
	HighWaterMark int64
}

type reader interface {
	FetchMessage(context.Context) (kafka.Message, error)
	CommitMessages(context.Context, ...kafka.Message) error
	Close() error
}

// Listener handles records and commits their offsets after successful handling.
type Listener struct {
	reader  reader
	started atomic.Bool
}

// NewListener joins a consumer group and starts new groups at the earliest offset.
func NewListener(brokers, topics []string, groupID string) *Listener {
	return &Listener{reader: kafka.NewReader(kafka.ReaderConfig{
		Brokers:     brokers,
		GroupTopics: topics,
		GroupID:     groupID,
		StartOffset: kafka.FirstOffset,
	})}
}

// Listen handles records sequentially and commits each offset synchronously
// after the handler succeeds. The handler must tolerate redelivery when a
// commit is unconfirmed.
//
// A Listener can run Listen only once. After Listen returns, call Close and
// create a new Listener to resume from the group's committed offsets.
func (l *Listener) Listen(ctx context.Context, handle func(context.Context, Record) error) error {
	if !l.started.CompareAndSwap(false, true) {
		return errors.New("listener has already started")
	}

	for {
		message, err := l.reader.FetchMessage(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}

			return fmt.Errorf("fetch Kafka record: %w", err)
		}

		record := Record{
			Topic: message.Topic, Partition: message.Partition, Offset: message.Offset,
			HighWaterMark: message.HighWaterMark, Time: message.Time, Key: message.Key, Value: message.Value,
		}
		if err := handle(ctx, record); err != nil {
			return fmt.Errorf("handle Kafka record %s/%d/%d: %w", record.Topic, record.Partition, record.Offset, err)
		}

		if err := l.reader.CommitMessages(ctx, message); err != nil {
			return fmt.Errorf("commit Kafka offset %s/%d/%d: %w", record.Topic, record.Partition, record.Offset, err)
		}
	}
}

// Close releases the Kafka reader and leaves the consumer group.
func (l *Listener) Close() error {
	return l.reader.Close()
}
