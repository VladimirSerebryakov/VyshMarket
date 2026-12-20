package kafka

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/twmb/franz-go/pkg/kgo"
)

const processingTimeout = 5 * time.Second

type Client struct {
	client *kgo.Client
}

func NewClient(brokers, group, topic string) (*Client, error) {
	addresses := strings.FieldsFunc(brokers, func(r rune) bool { return r == ',' || r == ' ' })
	if len(addresses) == 0 {
		addresses = []string{"localhost:9092"}
	}
	client, err := kgo.NewClient(
		kgo.SeedBrokers(addresses...),
		kgo.ConsumerGroup(group),
		kgo.ConsumeTopics(topic),
		kgo.ConsumeResetOffset(kgo.NewOffset().AtStart()),
		kgo.DisableAutoCommit(),
		kgo.BlockRebalanceOnPoll(),
		kgo.RequiredAcks(kgo.AllISRAcks()),
		kgo.RecordDeliveryTimeout(processingTimeout),
	)
	if err != nil {
		return nil, fmt.Errorf("configure Kafka: %w", err)
	}
	return &Client{client: client}, nil
}

func (c *Client) Close() {
	c.client.AllowRebalance()
	ctx, cancel := context.WithTimeout(context.Background(), processingTimeout)
	defer cancel()
	_ = c.client.LeaveGroupContext(ctx)
	c.client.Close()
}

func (c *Client) Publish(ctx context.Context, topic, key string, payload []byte) error {
	return c.client.ProduceSync(ctx, &kgo.Record{
		Topic: topic,
		Key:   []byte(key),
		Value: payload,
	}).FirstErr()
}

func (c *Client) Consume(ctx context.Context, handle func(context.Context, []byte) error) {
	for ctx.Err() == nil {
		fetches := c.client.PollRecords(ctx, 1)
		if ctx.Err() != nil {
			c.client.AllowRebalance()
			return
		}

		var retry bool
		for _, fetchErr := range fetches.Errors() {
			slog.ErrorContext(ctx, "fetch Kafka record", "topic", fetchErr.Topic, "error", fetchErr.Err)
			retry = true
		}
		iter := fetches.RecordIter()
		if !iter.Done() {
			record := iter.Next()
			if err := c.process(ctx, record, handle); err != nil && ctx.Err() == nil {
				// Reread this record before advancing the partition's committed offset.
				c.client.SetOffsets(map[string]map[int32]kgo.EpochOffset{
					record.Topic: {record.Partition: {Epoch: record.LeaderEpoch, Offset: record.Offset}},
				})
				slog.ErrorContext(ctx, "process Kafka record", "topic", record.Topic, "offset", record.Offset, "error", err)
				retry = true
			}
		}
		c.client.AllowRebalance()
		if retry {
			select {
			case <-ctx.Done():
				return
			case <-time.After(time.Second):
			}
		}
	}
}

func (c *Client) process(ctx context.Context, record *kgo.Record, handle func(context.Context, []byte) error) error {
	ctx, cancel := context.WithTimeout(ctx, processingTimeout)
	defer cancel()
	if err := handle(ctx, record.Value); err != nil {
		return err
	}
	if err := c.client.CommitRecords(ctx, record); err != nil {
		return fmt.Errorf("commit Kafka offset: %w", err)
	}
	return nil
}
