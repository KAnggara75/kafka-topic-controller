package main

import (
	"context"
	"os"

	"k8s.io/apimachinery/pkg/runtime"
	utilruntime "k8s.io/apimachinery/pkg/util/runtime"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"k8s.io/client-go/rest"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/healthz"
	"sigs.k8s.io/controller-runtime/pkg/log/zap"

	"github.com/KAnggara75/scc2go"
	metricsserver "sigs.k8s.io/controller-runtime/pkg/metrics/server"

	kafkav1 "github.com/KAnggara75/kafka-topic-controller/api/v1"
	"github.com/KAnggara75/kafka-topic-controller/controllers"
)

var (
	scheme   = runtime.NewScheme()
	setupLog = ctrl.Log.WithName("setup")
)

func init() {
	utilruntime.Must(clientgoscheme.AddToScheme(scheme))
	utilruntime.Must(kafkav1.AddToScheme(scheme))
}

type runDeps struct {
	loadEnv         func(url, auth string)
	getConfig       func() *rest.Config
	newManager      func(cfg *rest.Config, opts ctrl.Options) (ctrl.Manager, error)
	setupController func(r *controllers.KafkaTopicReconciler, mgr ctrl.Manager) error
	addHealthz      func(mgr ctrl.Manager, name string, check healthz.Checker) error
	addReadyz       func(mgr ctrl.Manager, name string, check healthz.Checker) error
	startManager    func(mgr ctrl.Manager, ctx context.Context) error
}

func defaultRunDeps() runDeps {
	return runDeps{
		loadEnv:         func(url, auth string) { scc2go.GetEnv(url, auth) },
		getConfig:       ctrl.GetConfigOrDie,
		newManager:      ctrl.NewManager,
		setupController: func(r *controllers.KafkaTopicReconciler, mgr ctrl.Manager) error { return r.SetupWithManager(mgr) },
		addHealthz: func(mgr ctrl.Manager, name string, check healthz.Checker) error {
			return mgr.AddHealthzCheck(name, check)
		},
		addReadyz: func(mgr ctrl.Manager, name string, check healthz.Checker) error {
			return mgr.AddReadyzCheck(name, check)
		},
		startManager: func(mgr ctrl.Manager, ctx context.Context) error { return mgr.Start(ctx) },
	}
}

func run(ctx context.Context, deps runDeps) error {
	var metricsAddr string

	// ✅ SET LOGGER PALING AWAL
	ctrl.SetLogger(zap.New(
		zap.UseDevMode(true),
		zap.WriteTo(os.Stdout),
	))

	setupLog.Info("starting app")

	// load config
	deps.loadEnv(os.Getenv("SCC_URL"), os.Getenv("AUTH"))

	setupLog.Info("config loaded")

	mgr, err := deps.newManager(deps.getConfig(), ctrl.Options{
		Scheme:                 scheme,
		Metrics:                metricsserver.Options{BindAddress: metricsAddr},
		HealthProbeBindAddress: ":8081",
	})
	if err != nil {
		setupLog.Error(err, "unable to start manager")
		return err
	}

	reconciler := &controllers.KafkaTopicReconciler{
		Client: mgr.GetClient(),
		Scheme: mgr.GetScheme(),
		Log:    ctrl.Log.WithName("controllers").WithName("KafkaTopic"),
	}

	if err = deps.setupController(reconciler, mgr); err != nil {
		setupLog.Error(err, "unable to setup controller")
		return err
	}

	if err := deps.addHealthz(mgr, "healthz", healthz.Ping); err != nil {
		setupLog.Error(err, "unable to set up health check")
		return err
	}

	if err := deps.addReadyz(mgr, "readyz", healthz.Ping); err != nil {
		setupLog.Error(err, "unable to set up ready check")
		return err
	}

	setupLog.Info("starting manager")

	if err := deps.startManager(mgr, ctx); err != nil {
		setupLog.Error(err, "problem running manager")
		return err
	}

	setupLog.Info("manager shut down gracefully")
	return nil
}

func main() {
	if err := run(ctrl.SetupSignalHandler(), defaultRunDeps()); err != nil {
		os.Exit(1)
	}
}
