package kafka

import (
	"context"
	"errors"
	"testing"

	ckafka "github.com/confluentinc/confluent-kafka-go/v2/kafka"

	kafkav1 "github.com/KAnggara75/kafka-topic-controller/api/v1"
)

type fakeAdminAPI struct {
	describeTopicsFn   func(ctx context.Context, topics ckafka.TopicCollection, options ...ckafka.DescribeTopicsAdminOption) (ckafka.DescribeTopicsResult, error)
	describeConfigsFn  func(ctx context.Context, resources []ckafka.ConfigResource, options ...ckafka.DescribeConfigsAdminOption) ([]ckafka.ConfigResourceResult, error)
	createTopicsFn     func(ctx context.Context, topics []ckafka.TopicSpecification, options ...ckafka.CreateTopicsAdminOption) ([]ckafka.TopicResult, error)
	alterConfigsFn     func(ctx context.Context, resources []ckafka.ConfigResource, options ...ckafka.AlterConfigsAdminOption) ([]ckafka.ConfigResourceResult, error)
	createPartitionsFn func(ctx context.Context, partitions []ckafka.PartitionsSpecification, options ...ckafka.CreatePartitionsAdminOption) ([]ckafka.TopicResult, error)
	getMetadataFn      func(topic *string, allTopics bool, timeoutMs int) (*ckafka.Metadata, error)
}

func (f *fakeAdminAPI) DescribeTopics(ctx context.Context, topics ckafka.TopicCollection, options ...ckafka.DescribeTopicsAdminOption) (ckafka.DescribeTopicsResult, error) {
	return f.describeTopicsFn(ctx, topics, options...)
}
func (f *fakeAdminAPI) DescribeConfigs(ctx context.Context, resources []ckafka.ConfigResource, options ...ckafka.DescribeConfigsAdminOption) ([]ckafka.ConfigResourceResult, error) {
	return f.describeConfigsFn(ctx, resources, options...)
}
func (f *fakeAdminAPI) CreateTopics(ctx context.Context, topics []ckafka.TopicSpecification, options ...ckafka.CreateTopicsAdminOption) ([]ckafka.TopicResult, error) {
	return f.createTopicsFn(ctx, topics, options...)
}
func (f *fakeAdminAPI) AlterConfigs(ctx context.Context, resources []ckafka.ConfigResource, options ...ckafka.AlterConfigsAdminOption) ([]ckafka.ConfigResourceResult, error) {
	return f.alterConfigsFn(ctx, resources, options...)
}
func (f *fakeAdminAPI) IncrementalAlterConfigs(ctx context.Context, resources []ckafka.ConfigResource, options ...ckafka.AlterConfigsAdminOption) ([]ckafka.ConfigResourceResult, error) {
	return f.alterConfigsFn(ctx, resources, options...)
}
func (f *fakeAdminAPI) CreatePartitions(ctx context.Context, partitions []ckafka.PartitionsSpecification, options ...ckafka.CreatePartitionsAdminOption) ([]ckafka.TopicResult, error) {
	return f.createPartitionsFn(ctx, partitions, options...)
}
func (f *fakeAdminAPI) GetMetadata(topic *string, allTopics bool, timeoutMs int) (*ckafka.Metadata, error) {
	return f.getMetadataFn(topic, allTopics, timeoutMs)
}

func TestKafkaAdminClient_GetTopic(t *testing.T) {
	t.Run("success skips empty config", func(t *testing.T) {
		c := &KafkaAdminClient{k: &fakeAdminAPI{
			describeTopicsFn: func(ctx context.Context, topics ckafka.TopicCollection, options ...ckafka.DescribeTopicsAdminOption) (ckafka.DescribeTopicsResult, error) {
				return ckafka.DescribeTopicsResult{
					TopicDescriptions: []ckafka.TopicDescription{
						{Name: "t1", Partitions: make([]ckafka.TopicPartitionInfo, 3)},
					},
				}, nil
			},
			describeConfigsFn: func(ctx context.Context, resources []ckafka.ConfigResource, options ...ckafka.DescribeConfigsAdminOption) ([]ckafka.ConfigResourceResult, error) {
				return []ckafka.ConfigResourceResult{{
					Config: map[string]ckafka.ConfigEntryResult{
						"Retention.Ms":  {Name: "Retention.Ms", Value: "3600000"},
						"segment.bytes": {Name: "segment.bytes", Value: ""},
					},
				}}, nil
			},
		}}

		got, err := c.GetTopic("t1")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		info := got.(TopicInfo)
		if info.Partitions != 3 || info.Config["retention.ms"] != "3600000" {
			t.Errorf("unexpected TopicInfo: %+v", info)
		}
		if _, exists := info.Config["segment.bytes"]; exists {
			t.Error("expected empty segment.bytes to be skipped")
		}
	})

	t.Run("not found", func(t *testing.T) {
		c := &KafkaAdminClient{k: &fakeAdminAPI{
			describeTopicsFn: func(ctx context.Context, topics ckafka.TopicCollection, options ...ckafka.DescribeTopicsAdminOption) (ckafka.DescribeTopicsResult, error) {
				return ckafka.DescribeTopicsResult{
					TopicDescriptions: []ckafka.TopicDescription{
						{Error: ckafka.NewError(ckafka.ErrUnknownTopicOrPart, "not found", false)},
					},
				}, nil
			},
		}}
		if _, err := c.GetTopic("missing"); !errors.Is(err, ErrNotFound) {
			t.Fatalf("expected ErrNotFound, got %v", err)
		}
	})

	t.Run("describe topics empty returns ErrNotFound", func(t *testing.T) {
		c := &KafkaAdminClient{k: &fakeAdminAPI{
			describeTopicsFn: func(ctx context.Context, topics ckafka.TopicCollection, options ...ckafka.DescribeTopicsAdminOption) (ckafka.DescribeTopicsResult, error) {
				return ckafka.DescribeTopicsResult{}, nil
			},
		}}
		if _, err := c.GetTopic("missing"); !errors.Is(err, ErrNotFound) {
			t.Fatalf("expected ErrNotFound, got %v", err)
		}
	})

	t.Run("describe topics error", func(t *testing.T) {
		c := &KafkaAdminClient{k: &fakeAdminAPI{
			describeTopicsFn: func(ctx context.Context, topics ckafka.TopicCollection, options ...ckafka.DescribeTopicsAdminOption) (ckafka.DescribeTopicsResult, error) {
				return ckafka.DescribeTopicsResult{}, errors.New("boom")
			},
		}}
		if _, err := c.GetTopic("t1"); err == nil {
			t.Fatal("expected error")
		}
	})

	t.Run("describe configs error", func(t *testing.T) {
		c := &KafkaAdminClient{k: &fakeAdminAPI{
			describeTopicsFn: func(ctx context.Context, topics ckafka.TopicCollection, options ...ckafka.DescribeTopicsAdminOption) (ckafka.DescribeTopicsResult, error) {
				return ckafka.DescribeTopicsResult{
					TopicDescriptions: []ckafka.TopicDescription{{Name: "t1"}},
				}, nil
			},
			describeConfigsFn: func(ctx context.Context, resources []ckafka.ConfigResource, options ...ckafka.DescribeConfigsAdminOption) ([]ckafka.ConfigResourceResult, error) {
				return []ckafka.ConfigResourceResult{{
					Error: ckafka.NewError(ckafka.ErrBrokerNotAvailable, "err", false),
				}}, nil
			},
		}}
		if _, err := c.GetTopic("t1"); err == nil {
			t.Fatal("expected error")
		}
	})
}

func TestKafkaAdminClient_CreateTopic(t *testing.T) {
	spec := kafkav1.KafkaTopicSpec{Partitions: 3, ReplicationFactor: 1}

	t.Run("success", func(t *testing.T) {
		c := &KafkaAdminClient{k: &fakeAdminAPI{
			createTopicsFn: func(ctx context.Context, topics []ckafka.TopicSpecification, options ...ckafka.CreateTopicsAdminOption) ([]ckafka.TopicResult, error) {
				return []ckafka.TopicResult{{Topic: "t1"}}, nil
			},
		}}
		if err := c.CreateTopic("t1", spec); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("already exists is idempotent", func(t *testing.T) {
		c := &KafkaAdminClient{k: &fakeAdminAPI{
			createTopicsFn: func(ctx context.Context, topics []ckafka.TopicSpecification, options ...ckafka.CreateTopicsAdminOption) ([]ckafka.TopicResult, error) {
				return []ckafka.TopicResult{{Error: ckafka.NewError(ckafka.ErrTopicAlreadyExists, "exists", false)}}, nil
			},
		}}
		if err := c.CreateTopic("t1", spec); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("empty results error", func(t *testing.T) {
		c := &KafkaAdminClient{k: &fakeAdminAPI{
			createTopicsFn: func(ctx context.Context, topics []ckafka.TopicSpecification, options ...ckafka.CreateTopicsAdminOption) ([]ckafka.TopicResult, error) {
				return nil, nil
			},
		}}
		if err := c.CreateTopic("t1", spec); err == nil {
			t.Fatal("expected error")
		}
	})

	t.Run("broker error", func(t *testing.T) {
		c := &KafkaAdminClient{k: &fakeAdminAPI{
			createTopicsFn: func(ctx context.Context, topics []ckafka.TopicSpecification, options ...ckafka.CreateTopicsAdminOption) ([]ckafka.TopicResult, error) {
				return []ckafka.TopicResult{{Error: ckafka.NewError(ckafka.ErrInvalidConfig, "bad", false)}}, nil
			},
		}}
		if err := c.CreateTopic("t1", spec); err == nil {
			t.Fatal("expected error")
		}
	})
}

func TestKafkaAdminClient_UpdateTopic(t *testing.T) {
	spec := kafkav1.KafkaTopicSpec{
		Partitions:        6,
		ReplicationFactor: 3,
		Config:            map[string]string{"retention.ms": "3600000"},
	}

	t.Run("alter config and increase partitions", func(t *testing.T) {
		altered := false
		increased := false
		c := &KafkaAdminClient{k: &fakeAdminAPI{
			alterConfigsFn: func(ctx context.Context, resources []ckafka.ConfigResource, options ...ckafka.AlterConfigsAdminOption) ([]ckafka.ConfigResourceResult, error) {
				altered = true
				return []ckafka.ConfigResourceResult{{}}, nil
			},
			getMetadataFn: func(topic *string, allTopics bool, timeoutMs int) (*ckafka.Metadata, error) {
				return &ckafka.Metadata{
					Topics: map[string]ckafka.TopicMetadata{
						"t1": {
							Partitions: []ckafka.PartitionMetadata{
								{ID: 0, Replicas: []int32{1, 2}},
							},
						},
					},
				}, nil
			},
			createPartitionsFn: func(ctx context.Context, partitions []ckafka.PartitionsSpecification, options ...ckafka.CreatePartitionsAdminOption) ([]ckafka.TopicResult, error) {
				increased = true
				return []ckafka.TopicResult{{}}, nil
			},
		}}
		if err := c.UpdateTopic("t1", spec); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !altered || !increased {
			t.Errorf("expected altered=true and increased=true, got %v, %v", altered, increased)
		}
	})

	t.Run("topic missing in metadata", func(t *testing.T) {
		c := &KafkaAdminClient{k: &fakeAdminAPI{
			getMetadataFn: func(topic *string, allTopics bool, timeoutMs int) (*ckafka.Metadata, error) {
				return &ckafka.Metadata{Topics: map[string]ckafka.TopicMetadata{}}, nil
			},
		}}
		if err := c.UpdateTopic("t1", kafkav1.KafkaTopicSpec{Partitions: 3}); !errors.Is(err, ErrNotFound) {
			t.Fatalf("expected ErrNotFound, got %v", err)
		}
	})

	t.Run("alter configs api error", func(t *testing.T) {
		c := &KafkaAdminClient{k: &fakeAdminAPI{
			alterConfigsFn: func(ctx context.Context, resources []ckafka.ConfigResource, options ...ckafka.AlterConfigsAdminOption) ([]ckafka.ConfigResourceResult, error) {
				return nil, errors.New("alter api error")
			},
		}}
		if err := c.UpdateTopic("t1", spec); err == nil {
			t.Fatal("expected error")
		}
	})

	t.Run("alter configs broker error", func(t *testing.T) {
		c := &KafkaAdminClient{k: &fakeAdminAPI{
			alterConfigsFn: func(ctx context.Context, resources []ckafka.ConfigResource, options ...ckafka.AlterConfigsAdminOption) ([]ckafka.ConfigResourceResult, error) {
				return []ckafka.ConfigResourceResult{{Error: ckafka.NewError(ckafka.ErrInvalidConfig, "bad", false)}}, nil
			},
		}}
		if err := c.UpdateTopic("t1", spec); err == nil {
			t.Fatal("expected error")
		}
	})

	t.Run("get metadata error", func(t *testing.T) {
		c := &KafkaAdminClient{k: &fakeAdminAPI{
			getMetadataFn: func(topic *string, allTopics bool, timeoutMs int) (*ckafka.Metadata, error) {
				return nil, errors.New("metadata error")
			},
		}}
		if err := c.UpdateTopic("t1", kafkav1.KafkaTopicSpec{Partitions: 3}); err == nil {
			t.Fatal("expected error")
		}
	})

	t.Run("create partitions error", func(t *testing.T) {
		c := &KafkaAdminClient{k: &fakeAdminAPI{
			getMetadataFn: func(topic *string, allTopics bool, timeoutMs int) (*ckafka.Metadata, error) {
				return &ckafka.Metadata{
					Topics: map[string]ckafka.TopicMetadata{
						"t1": {Partitions: []ckafka.PartitionMetadata{{ID: 0, Replicas: []int32{1}}}},
					},
				}, nil
			},
			createPartitionsFn: func(ctx context.Context, partitions []ckafka.PartitionsSpecification, options ...ckafka.CreatePartitionsAdminOption) ([]ckafka.TopicResult, error) {
				return nil, errors.New("create partitions error")
			},
		}}
		if err := c.UpdateTopic("t1", kafkav1.KafkaTopicSpec{Partitions: 3}); err == nil {
			t.Fatal("expected error")
		}
	})
}

func TestKafkaAdminClient_NeedsUpdate(t *testing.T) {
	c := &KafkaAdminClient{}

	actual := TopicInfo{
		Name:       "t1",
		Partitions: 3,
		Config:     map[string]string{"retention.ms": "3600000"},
	}

	if c.NeedsUpdate(actual, kafkav1.KafkaTopicSpec{
		Partitions: 3,
		Config:     map[string]string{"RETENTION.MS": "3600000"},
	}) {
		t.Error("expected false when matching after normalization")
	}

	if !c.NeedsUpdate(actual, kafkav1.KafkaTopicSpec{Partitions: 6}) {
		t.Error("expected true when partitions increase")
	}

	if c.NeedsUpdate(actual, kafkav1.KafkaTopicSpec{Partitions: 1}) {
		t.Error("expected false when partitions decrease")
	}

	if !c.NeedsUpdate(actual, kafkav1.KafkaTopicSpec{
		Partitions: 3,
		Config:     map[string]string{"retention.ms": "7200000", "segment.bytes": "1024"},
	}) {
		t.Error("expected true on config mismatch")
	}

	// Keys returned empty by DescribeConfigs must not trigger update loops (#26)
	actualWithEmpty := TopicInfo{
		Name:            "t1",
		Partitions:      3,
		Config:          map[string]string{"retention.ms": "3600000"},
		EmptyConfigKeys: map[string]struct{}{"segment.bytes": {}},
	}
	if c.NeedsUpdate(actualWithEmpty, kafkav1.KafkaTopicSpec{
		Partitions: 3,
		Config:     map[string]string{"retention.ms": "3600000", "segment.bytes": "536870912"},
	}) {
		t.Error("expected false when mismatched key is in EmptyConfigKeys")
	}
}
