package controllers

import (
	"context"
	"errors"
	"testing"
	"time"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/log"

	kafkav1 "github.com/KAnggara75/kafka-topic-controller/api/v1"
	"github.com/KAnggara75/kafka-topic-controller/kafka"
)

type MockKafkaClient struct {
	GetTopicFn    func(name string) (any, error)
	CreateTopicFn func(name string, spec kafkav1.KafkaTopicSpec) error
	UpdateTopicFn func(name string, spec kafkav1.KafkaTopicSpec) error
	NeedsUpdateFn func(actual any, desired kafkav1.KafkaTopicSpec) bool
}

func (m *MockKafkaClient) GetTopic(name string) (any, error) { return m.GetTopicFn(name) }
func (m *MockKafkaClient) CreateTopic(name string, spec kafkav1.KafkaTopicSpec) error {
	return m.CreateTopicFn(name, spec)
}
func (m *MockKafkaClient) UpdateTopic(name string, spec kafkav1.KafkaTopicSpec) error {
	return m.UpdateTopicFn(name, spec)
}
func (m *MockKafkaClient) NeedsUpdate(actual any, desired kafkav1.KafkaTopicSpec) bool {
	return m.NeedsUpdateFn(actual, desired)
}

func TestKafkaTopicReconciler_Reconcile_Create(t *testing.T) {
	scheme := runtime.NewScheme()
	_ = kafkav1.AddToScheme(scheme)

	topic := &kafkav1.KafkaTopic{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "test-topic",
			Namespace: "default",
		},
		Spec: kafkav1.KafkaTopicSpec{
			Cluster:           "localhost:9092",
			Partitions:        3,
			ReplicationFactor: 1,
		},
	}

	cl := fake.NewClientBuilder().WithScheme(scheme).WithRuntimeObjects(topic).Build()

	created := false
	mockKafka := &MockKafkaClient{
		GetTopicFn: func(name string) (any, error) {
			return nil, kafka.ErrNotFound
		},
		CreateTopicFn: func(name string, spec kafkav1.KafkaTopicSpec) error {
			created = true
			return nil
		},
	}

	r := &KafkaTopicReconciler{
		Client: cl,
		Scheme: scheme,
		clients: map[string]kafka.KafkaClient{
			"localhost:9092": mockKafka,
		},
	}

	req := ctrl.Request{
		NamespacedName: types.NamespacedName{
			Name:      "test-topic",
			Namespace: "default",
		},
	}

	_, err := r.Reconcile(context.Background(), req)
	if err != nil {
		t.Fatalf("reconcile failed: %v", err)
	}

	if !created {
		t.Error("expected topic to be created, but it wasn't")
	}
}

func TestKafkaTopicReconciler_Reconcile_Update(t *testing.T) {
	scheme := runtime.NewScheme()
	_ = kafkav1.AddToScheme(scheme)

	topic := &kafkav1.KafkaTopic{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "test-topic",
			Namespace: "default",
		},
		Spec: kafkav1.KafkaTopicSpec{
			Cluster:           "localhost:9092",
			Partitions:        3,
			ReplicationFactor: 1,
		},
	}

	cl := fake.NewClientBuilder().WithScheme(scheme).WithRuntimeObjects(topic).Build()

	updated := false
	mockKafka := &MockKafkaClient{
		GetTopicFn: func(name string) (any, error) {
			return "existing-topic", nil
		},
		NeedsUpdateFn: func(actual any, desired kafkav1.KafkaTopicSpec) bool {
			return true
		},
		UpdateTopicFn: func(name string, spec kafkav1.KafkaTopicSpec) error {
			updated = true
			return nil
		},
	}

	r := &KafkaTopicReconciler{
		Client: cl,
		Scheme: scheme,
		clients: map[string]kafka.KafkaClient{
			"localhost:9092": mockKafka,
		},
	}

	req := ctrl.Request{
		NamespacedName: types.NamespacedName{
			Name:      "test-topic",
			Namespace: "default",
		},
	}

	_, err := r.Reconcile(context.Background(), req)
	if err != nil {
		t.Fatalf("reconcile failed: %v", err)
	}

	if !updated {
		t.Error("expected topic to be updated, but it wasn't")
	}
}

func TestKafkaTopicReconciler_Reconcile_Branches(t *testing.T) {
	scheme := runtime.NewScheme()
	_ = kafkav1.AddToScheme(scheme)
	logger := log.Log.WithName("test")

	req := ctrl.Request{
		NamespacedName: types.NamespacedName{Name: "test-topic", Namespace: "default"},
	}

	t.Run("not found CR is ignored", func(t *testing.T) {
		cl := fake.NewClientBuilder().WithScheme(scheme).Build()
		r := &KafkaTopicReconciler{Client: cl, Scheme: scheme, Log: logger}
		res, err := r.Reconcile(context.Background(), req)
		if err != nil {
			t.Fatalf("expected nil error, got %v", err)
		}
		if res.RequeueAfter != 10*time.Second {
			t.Errorf("expected 10s requeue, got %v", res.RequeueAfter)
		}
	})

	topic := &kafkav1.KafkaTopic{
		ObjectMeta: metav1.ObjectMeta{Name: "test-topic", Namespace: "default"},
		Spec:       kafkav1.KafkaTopicSpec{Cluster: "localhost:9092", Partitions: 3, ReplicationFactor: 1},
	}

	t.Run("get topic error", func(t *testing.T) {
		cl := fake.NewClientBuilder().WithScheme(scheme).WithRuntimeObjects(topic).Build()
		r := &KafkaTopicReconciler{
			Client: cl, Scheme: scheme, Log: logger,
			clients: map[string]kafka.KafkaClient{
				"localhost:9092": &MockKafkaClient{
					GetTopicFn: func(name string) (any, error) { return nil, errors.New("broker down") },
				},
			},
		}
		if _, err := r.Reconcile(context.Background(), req); err == nil {
			t.Fatal("expected error, got nil")
		}
	})

	t.Run("create topic error", func(t *testing.T) {
		cl := fake.NewClientBuilder().WithScheme(scheme).WithRuntimeObjects(topic).Build()
		r := &KafkaTopicReconciler{
			Client: cl, Scheme: scheme, Log: logger,
			clients: map[string]kafka.KafkaClient{
				"localhost:9092": &MockKafkaClient{
					GetTopicFn:    func(name string) (any, error) { return nil, kafka.ErrNotFound },
					CreateTopicFn: func(name string, spec kafkav1.KafkaTopicSpec) error { return errors.New("create failed") },
				},
			},
		}
		if _, err := r.Reconcile(context.Background(), req); err == nil {
			t.Fatal("expected error, got nil")
		}
	})

	t.Run("update topic error", func(t *testing.T) {
		cl := fake.NewClientBuilder().WithScheme(scheme).WithRuntimeObjects(topic).Build()
		r := &KafkaTopicReconciler{
			Client: cl, Scheme: scheme, Log: logger,
			clients: map[string]kafka.KafkaClient{
				"localhost:9092": &MockKafkaClient{
					GetTopicFn:    func(name string) (any, error) { return "existing", nil },
					NeedsUpdateFn: func(actual any, desired kafkav1.KafkaTopicSpec) bool { return true },
					UpdateTopicFn: func(name string, spec kafkav1.KafkaTopicSpec) error { return errors.New("update failed") },
				},
			},
		}
		if _, err := r.Reconcile(context.Background(), req); err == nil {
			t.Fatal("expected error, got nil")
		}
	})

	t.Run("in sync requeues after 5m", func(t *testing.T) {
		cl := fake.NewClientBuilder().WithScheme(scheme).WithRuntimeObjects(topic).Build()
		r := &KafkaTopicReconciler{
			Client: cl, Scheme: scheme, Log: logger,
			clients: map[string]kafka.KafkaClient{
				"localhost:9092": &MockKafkaClient{
					GetTopicFn:    func(name string) (any, error) { return "existing", nil },
					NeedsUpdateFn: func(actual any, desired kafkav1.KafkaTopicSpec) bool { return false },
				},
			},
		}
		res, err := r.Reconcile(context.Background(), req)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if res.RequeueAfter != 5*time.Minute {
			t.Errorf("expected 5m requeue, got %v", res.RequeueAfter)
		}
	})

	t.Run("cache miss with unreachable broker requeues after 1m", func(t *testing.T) {
		cl := fake.NewClientBuilder().WithScheme(scheme).WithRuntimeObjects(topic).Build()
		r := &KafkaTopicReconciler{
			Client: cl, Scheme: scheme, Log: logger,
		}
		res, err := r.Reconcile(context.Background(), req)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if res.RequeueAfter != time.Minute {
			t.Errorf("expected 1m requeue, got %v", res.RequeueAfter)
		}
	})

	t.Run("cross-namespace topic conflict returns error", func(t *testing.T) {
		cl := fake.NewClientBuilder().WithScheme(scheme).WithRuntimeObjects(topic).Build()
		r := &KafkaTopicReconciler{
			Client: cl, Scheme: scheme, Log: logger,
			owners: map[string]string{
				"localhost:9092/test-topic": "other-ns/test-topic",
			},
		}
		_, err := r.Reconcile(context.Background(), req)
		if err == nil {
			t.Fatal("expected cross-namespace conflict error, got nil")
		}
	})

	t.Run("cache limit reached returns nil client", func(t *testing.T) {
		clients := make(map[string]kafka.KafkaClient, maxCachedClients)
		for i := 0; i < maxCachedClients; i++ {
			clients[string(rune('a'+i))] = &MockKafkaClient{}
		}
		r := &KafkaTopicReconciler{
			Log:     logger,
			clients: clients,
		}
		if got := r.getKafkaClient("http://new-cluster:9092"); got != nil {
			t.Fatalf("expected nil client when cache limit reached, got %v", got)
		}
	})

	t.Run("nil admin client returns nil", func(t *testing.T) {
		r := &KafkaTopicReconciler{
			Log: logger,
		}
		if got := r.getKafkaClient(""); got != nil {
			t.Fatalf("expected nil client for empty cluster URL, got %v", got)
		}
	})
}
