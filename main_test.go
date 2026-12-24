package main

import (
	"context"
	"errors"
	"testing"

	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/rest"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/healthz"

	kafkav1 "github.com/KAnggara75/kafka-topic-controller/api/v1"
	"github.com/KAnggara75/kafka-topic-controller/controllers"
)

type fakeManager struct {
	ctrl.Manager
}

func (f *fakeManager) GetClient() client.Client   { return nil }
func (f *fakeManager) GetScheme() *runtime.Scheme { return scheme }

func TestInitRegistersScheme(t *testing.T) {
	if !scheme.Recognizes(kafkav1.GroupVersion.WithKind("KafkaTopic")) {
		t.Error("expected scheme to recognize KafkaTopic")
	}
	if !scheme.Recognizes(kafkav1.GroupVersion.WithKind("KafkaTopicList")) {
		t.Error("expected scheme to recognize KafkaTopicList")
	}
}

func baseDeps() runDeps {
	return runDeps{
		loadEnv:         func(url, auth string) {},
		getConfig:       func() *rest.Config { return &rest.Config{} },
		newManager:      func(cfg *rest.Config, opts ctrl.Options) (ctrl.Manager, error) { return &fakeManager{}, nil },
		setupController: func(r *controllers.KafkaTopicReconciler, mgr ctrl.Manager) error { return nil },
		addHealthz:      func(mgr ctrl.Manager, name string, check healthz.Checker) error { return nil },
		addReadyz:       func(mgr ctrl.Manager, name string, check healthz.Checker) error { return nil },
		startManager:    func(mgr ctrl.Manager, ctx context.Context) error { return nil },
	}
}

func TestRun_SuccessAndErrors(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		if err := run(context.Background(), baseDeps()); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("newManager error", func(t *testing.T) {
		d := baseDeps()
		d.newManager = func(cfg *rest.Config, opts ctrl.Options) (ctrl.Manager, error) { return nil, errors.New("mgr fail") }
		if err := run(context.Background(), d); err == nil {
			t.Fatal("expected error")
		}
	})

	t.Run("setupController error", func(t *testing.T) {
		d := baseDeps()
		d.setupController = func(r *controllers.KafkaTopicReconciler, mgr ctrl.Manager) error { return errors.New("setup fail") }
		if err := run(context.Background(), d); err == nil {
			t.Fatal("expected error")
		}
	})

	t.Run("addHealthz error", func(t *testing.T) {
		d := baseDeps()
		d.addHealthz = func(mgr ctrl.Manager, name string, check healthz.Checker) error { return errors.New("healthz fail") }
		if err := run(context.Background(), d); err == nil {
			t.Fatal("expected error")
		}
	})

	t.Run("addReadyz error", func(t *testing.T) {
		d := baseDeps()
		d.addReadyz = func(mgr ctrl.Manager, name string, check healthz.Checker) error { return errors.New("readyz fail") }
		if err := run(context.Background(), d); err == nil {
			t.Fatal("expected error")
		}
	})

	t.Run("startManager error", func(t *testing.T) {
		d := baseDeps()
		d.startManager = func(mgr ctrl.Manager, ctx context.Context) error { return errors.New("start fail") }
		if err := run(context.Background(), d); err == nil {
			t.Fatal("expected error")
		}
	})
}
