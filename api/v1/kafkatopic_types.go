package v1

import (
	"maps"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
)

type KafkaTopicSpec struct {
	// +kubebuilder:validation:Required
	Cluster           string            `json:"cluster"`
	Partitions        int32             `json:"partitions"`
	ReplicationFactor int32             `json:"replicationFactor"`
	Config            map[string]string `json:"config,omitempty"`
}

type KafkaTopicStatus struct {
	ObservedGeneration int64              `json:"observedGeneration,omitempty"`
	LastSyncTime       *metav1.Time       `json:"lastSyncTime,omitempty"`
	Conditions         []metav1.Condition `json:"conditions,omitempty"`
}

type KafkaTopic struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   KafkaTopicSpec   `json:"spec,omitempty"`
	Status KafkaTopicStatus `json:"status,omitempty"`
}

type KafkaTopicList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []KafkaTopic `json:"items"`
}

func (in *KafkaTopic) DeepCopyObject() runtime.Object {
	if in == nil {
		return nil
	}
	out := new(KafkaTopic)
	*out = *in

	// deep copy map
	if in.Spec.Config != nil {
		out.Spec.Config = make(map[string]string, len(in.Spec.Config))
		maps.Copy(out.Spec.Config, in.Spec.Config)
	}
	if in.Status.LastSyncTime != nil {
		t := *in.Status.LastSyncTime
		out.Status.LastSyncTime = &t
	}
	if in.Status.Conditions != nil {
		out.Status.Conditions = make([]metav1.Condition, len(in.Status.Conditions))
		copy(out.Status.Conditions, in.Status.Conditions)
	}

	return out
}

func (in *KafkaTopicList) DeepCopyObject() runtime.Object {
	if in == nil {
		return nil
	}
	out := new(KafkaTopicList)
	*out = *in

	if in.Items != nil {
		out.Items = make([]KafkaTopic, len(in.Items))
		copy(out.Items, in.Items)
	}

	return out
}
