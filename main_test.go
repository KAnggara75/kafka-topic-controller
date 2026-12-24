package main

import (
	"testing"

	kafkav1 "github.com/KAnggara75/kafka-topic-controller/api/v1"
)

func TestInitRegistersScheme(t *testing.T) {
	if !scheme.Recognizes(kafkav1.GroupVersion.WithKind("KafkaTopic")) {
		t.Error("expected scheme to recognize KafkaTopic")
	}
	if !scheme.Recognizes(kafkav1.GroupVersion.WithKind("KafkaTopicList")) {
		t.Error("expected scheme to recognize KafkaTopicList")
	}
}
