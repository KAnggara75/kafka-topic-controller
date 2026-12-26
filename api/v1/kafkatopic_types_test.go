package v1

import (
	"testing"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
)

func TestAddToScheme(t *testing.T) {
	scheme := runtime.NewScheme()
	if err := AddToScheme(scheme); err != nil {
		t.Fatalf("AddToScheme failed: %v", err)
	}
	if !scheme.Recognizes(GroupVersion.WithKind("KafkaTopic")) {
		t.Error("scheme does not recognize KafkaTopic")
	}
	if !scheme.Recognizes(GroupVersion.WithKind("KafkaTopicList")) {
		t.Error("scheme does not recognize KafkaTopicList")
	}
}

func TestKafkaTopic_DeepCopyObject(t *testing.T) {
	var nilTopic *KafkaTopic
	if got := nilTopic.DeepCopyObject(); got != nil {
		t.Errorf("expected nil, got %v", got)
	}

	now := metav1.Now()
	orig := &KafkaTopic{
		ObjectMeta: metav1.ObjectMeta{Name: "t1", Namespace: "default"},
		Spec: KafkaTopicSpec{
			Cluster:           "c1",
			Partitions:        3,
			ReplicationFactor: 2,
			Config:            map[string]string{"retention.ms": "3600"},
		},
		Status: KafkaTopicStatus{
			ObservedGeneration: 1,
			LastSyncTime:       &now,
			Conditions: []metav1.Condition{
				{Type: "Ready", Status: metav1.ConditionTrue, Reason: "Synced"},
			},
		},
	}

	copiedObj := orig.DeepCopyObject()
	copied, ok := copiedObj.(*KafkaTopic)
	if !ok {
		t.Fatalf("expected *KafkaTopic, got %T", copiedObj)
	}
	copied.Spec.Config["retention.ms"] = "9999"
	if orig.Spec.Config["retention.ms"] != "3600" {
		t.Error("modifying copied Config mutated original")
	}
	copied.Status.Conditions[0].Reason = "Modified"
	if orig.Status.Conditions[0].Reason != "Synced" {
		t.Error("modifying copied Status.Conditions mutated original")
	}
}

func TestKafkaTopicList_DeepCopyObject(t *testing.T) {
	var nilList *KafkaTopicList
	if got := nilList.DeepCopyObject(); got != nil {
		t.Errorf("expected nil, got %v", got)
	}

	orig := &KafkaTopicList{
		Items: []KafkaTopic{
			{ObjectMeta: metav1.ObjectMeta{Name: "t1"}},
		},
	}

	copiedObj := orig.DeepCopyObject()
	copied, ok := copiedObj.(*KafkaTopicList)
	if !ok {
		t.Fatalf("expected *KafkaTopicList, got %T", copiedObj)
	}
	copied.Items[0].Name = "modified"
	if orig.Items[0].Name != "t1" {
		t.Error("modifying copied Items mutated original")
	}
}
