package kafkax

import (
	"bytes"
	"context"
	"fmt"

	"github.com/segmentio/kafka-go"
)

// Publisher sends records to Kafka topics.
type Publisher struct {
	writer *kafka.Writer
}

// NewPublisher creates a synchronous publisher for the given brokers.
// Non-nil keys are hashed to select a partition within the topic.
func NewPublisher(brokers []string) *Publisher {
	return &Publisher{writer: &kafka.Writer{
		Addr:         kafka.TCP(brokers...),
		Balancer:     &kafka.Hash{},
		BatchSize:    1,
		RequiredAcks: kafka.RequireAll,
	}}
}

// Publish sends a single record and waits for broker acknowledgment.
// If the context is canceled, Kafka may still receive the record.
func (p *Publisher) Publish(ctx context.Context, topic string, key, value []byte) error {
	// The writer may continue using these bytes after cancellation.
	err := p.writer.WriteMessages(ctx, kafka.Message{
		Topic: topic,
		Key:   bytes.Clone(key),
		Value: bytes.Clone(value),
	})
	if err != nil {
		return fmt.Errorf("publish Kafka record to %q: %w", topic, err)
	}

	return nil
}

// Close waits for pending writes and releases the publisher's resources.
func (p *Publisher) Close() error {
	return p.writer.Close()
}
