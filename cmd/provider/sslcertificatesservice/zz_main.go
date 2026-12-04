/*
Copyright 2021 Upbound Inc.
*/

package main

import (
	"context"
	"os"
	"path/filepath"
	"time"

	"github.com/alecthomas/kingpin/v2"
	apisCluster "github.com/crossplane-contrib/provider-alibabacloud/apis/cluster"
	apisNamespaced "github.com/crossplane-contrib/provider-alibabacloud/apis/namespaced"
	"github.com/crossplane-contrib/provider-alibabacloud/config"
	"github.com/crossplane-contrib/provider-alibabacloud/internal/clients"
	controllerCluster "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/cluster"
	controllerNamespaced "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/namespaced"
	"github.com/crossplane-contrib/provider-alibabacloud/internal/features"
	xpcontroller "github.com/crossplane/crossplane-runtime/v2/pkg/controller"
	"github.com/crossplane/crossplane-runtime/v2/pkg/feature"
	"github.com/crossplane/crossplane-runtime/v2/pkg/gate"
	"github.com/crossplane/crossplane-runtime/v2/pkg/logging"
	"github.com/crossplane/crossplane-runtime/v2/pkg/ratelimiter"
	"github.com/crossplane/crossplane-runtime/v2/pkg/reconciler/customresourcesgate"
	"github.com/crossplane/crossplane-runtime/v2/pkg/reconciler/managed"
	"github.com/crossplane/crossplane-runtime/v2/pkg/statemetrics"
	tjcontroller "github.com/crossplane/upjet/v2/pkg/controller"
	"github.com/crossplane/upjet/v2/pkg/diffserver"
	"github.com/pkg/errors"
	authv1 "k8s.io/api/authorization/v1"
	apiextensionsv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	corev1 "k8s.io/client-go/kubernetes/scheme"
	"k8s.io/client-go/tools/leaderelection/resourcelock"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/cache"
	"sigs.k8s.io/controller-runtime/pkg/healthz"
	"sigs.k8s.io/controller-runtime/pkg/log/zap"
	"sigs.k8s.io/controller-runtime/pkg/manager"
	"sigs.k8s.io/controller-runtime/pkg/metrics"
)

func main() {
	var (
		app                     = kingpin.New(filepath.Base(os.Args[0]), "Terraform based Crossplane provider for AlibabaCloud sslcertificatesservice").DefaultEnvars()
		debug                   = app.Flag("debug", "Run with debug logging.").Short('d').Bool()
		syncPeriod              = app.Flag("sync", "Controller manager sync period such as 300ms, 1.5h, or 2h45m").Short('s').Default("1h").Duration()
		pollInterval            = app.Flag("poll", "Poll interval controls how often an individual resource should be checked for drift.").Default("10m").Duration()
		pollStateMetricInterval = app.Flag("poll-state-metric", "State metric recording interval").Default("5s").Duration()
		leaderElection          = app.Flag("leader-election", "Use leader election for the controller manager.").Short('l').Default("false").OverrideDefaultFromEnvar("LEADER_ELECTION").Bool()
		maxReconcileRate        = app.Flag("max-reconcile-rate", "The global maximum rate per second at which resources may be checked for drift from the desired state.").Default("10").Int()
		healthProbeBindAddress  = app.Flag("health-probe-bind-addr", "The address the health/readiness probe server listens on").Default(":8081").Envar("HEALTH_PROBE_BIND_ADDRESS").String()

		enableManagementPolicies = app.Flag("enable-management-policies", "Enable support for Management Policies.").Default("true").Envar("ENABLE_MANAGEMENT_POLICIES").Bool()

		// Running the provider's controllers is the default command, so that
		// the provider keeps behaving as it did before the internal commands
		// were introduced, i.e. when it's invoked without any arguments.
		startCmd = app.Command("start", "Start the provider's controllers.").Default()

		internalCmd   = app.Command("internal", "Commands used internally by the Crossplane ecosystem. No compatibility guarantees are made for them.")
		diffServerCmd = internalCmd.Command("diff-server", "Start a gRPC server serving the provider diff services.")
		diffNetwork   = diffServerCmd.Flag("network", "The network the diff gRPC server listens on.").Default("tcp").Envar("DIFF_SERVER_NETWORK").Enum("tcp", "unix")
		diffAddress   = diffServerCmd.Flag("address", "The address the diff gRPC server listens on. A socket path when the network is unix.").Default(":9099").Envar("DIFF_SERVER_ADDRESS").String()
	)

	cmd := kingpin.MustParse(app.Parse(os.Args[1:]))

	zl := zap.New(zap.UseDevMode(*debug))
	log := logging.NewLogrLogger(zl.WithName("provider-upjet-alibabacloud-sslcertificatesservice"))
	if *debug {
		// The controller-runtime runs with a no-op logger by default. It is
		// *very* verbose even at info level, so we only provide it a real
		// logger when we're running in debug mode.
		ctrl.SetLogger(zl)
	}

	ctx := context.Background()
	providerCluster, err := config.GetProvider(ctx, false)
	kingpin.FatalIfError(err, "Cannot initialize the cluster-scoped provider configuration")
	providerNamespaced, err := config.GetNamespacedProvider(ctx, false)
	kingpin.FatalIfError(err, "Cannot initialize the namespaced provider configuration")

	switch cmd {
	case diffServerCmd.FullCommand():
		// The diff server only needs to deserialize this provider's managed
		// resources, so its scheme holds just the provider's APIs plus the
		// Kubernetes core APIs the request's object store may carry
		// (ProviderConfigs reference Secrets, which are core objects).
		diffScheme := runtime.NewScheme()
		kingpin.FatalIfError(corev1.AddToScheme(diffScheme), "Cannot add Kubernetes core APIs to the diff server scheme")
		kingpin.FatalIfError(apisCluster.AddToScheme(diffScheme), "Cannot add cluster-scoped AlibabaCloud APIs to the diff server scheme")
		kingpin.FatalIfError(apisNamespaced.AddToScheme(diffScheme), "Cannot add namespaced AlibabaCloud APIs to the diff server scheme")

		s := diffserver.NewServer(
			diffserver.WithProviderConfigurations(providerCluster, providerNamespaced),
			diffserver.WithLogger(log),
			diffserver.WithTerraformSetupFn(clients.OfflineTerraformSetupBuilder(providerCluster.TerraformProvider)),
			// The package's scheme and provider configurations cover every
			// API group, while a family package's controllers reconcile only
			// its own. Declaring the group declines plan requests for any
			// other one rather than answering them from a configuration that
			// does not run here; the monolith's name serves every group.
			diffserver.WithAPIGroups("sslcertificatesservice"),
		)
		kingpin.FatalIfError(s.Serve(ctrl.SetupSignalHandler(), *diffNetwork, *diffAddress, diffScheme), "Cannot run the diff gRPC server")
		return
	case startCmd.FullCommand():
		// The provider's controllers are started below.
	}

	log.Debug("Starting", "sync-period", syncPeriod.String(), "poll-interval", pollInterval.String(), "max-reconcile-rate", *maxReconcileRate)

	cfg, err := ctrl.GetConfig()
	kingpin.FatalIfError(err, "Cannot get API server rest config")

	mgr, err := ctrl.NewManager(cfg, ctrl.Options{
		LeaderElection:   *leaderElection,
		LeaderElectionID: "crossplane-leader-election-provider-upjet-alibabacloud-sslcertificatesservice",
		Cache: cache.Options{
			SyncPeriod: syncPeriod,
		},
		LeaderElectionResourceLock: resourcelock.LeasesResourceLock,
		LeaseDuration:              func() *time.Duration { d := 60 * time.Second; return &d }(),
		RenewDeadline:              func() *time.Duration { d := 50 * time.Second; return &d }(),
		HealthProbeBindAddress:     *healthProbeBindAddress,
	})
	kingpin.FatalIfError(err, "Cannot create controller manager")
	kingpin.FatalIfError(mgr.AddReadyzCheck("readyz", healthz.Ping), "Cannot add readyz check to controller manager")
	kingpin.FatalIfError(mgr.AddHealthzCheck("healthz", healthz.Ping), "Cannot add healthz check to controller manager")
	kingpin.FatalIfError(apisCluster.AddToScheme(mgr.GetScheme()), "Cannot add cluster-scoped AlibabaCloud APIs to scheme")
	kingpin.FatalIfError(apisNamespaced.AddToScheme(mgr.GetScheme()), "Cannot add namespaced AlibabaCloud APIs to scheme")
	kingpin.FatalIfError(authv1.AddToScheme(mgr.GetScheme()), "Cannot add Kubernetes authorization APIs to scheme")
	// customresourcesgate watches CustomResourceDefinitions for SafeStart.
	kingpin.FatalIfError(apiextensionsv1.AddToScheme(mgr.GetScheme()), "Cannot add API extensions APIs to scheme")

	metricRecorder := managed.NewMRMetricRecorder()
	stateMetrics := statemetrics.NewMRStateMetrics()

	metrics.Registry.MustRegister(metricRecorder)
	metrics.Registry.MustRegister(stateMetrics)

	xpOpts := xpcontroller.Options{
		Logger:                  log,
		GlobalRateLimiter:       ratelimiter.NewGlobal(*maxReconcileRate),
		PollInterval:            *pollInterval,
		MaxConcurrentReconciles: *maxReconcileRate,
		Features:                &feature.Flags{},
		MetricOptions: &xpcontroller.MetricOptions{
			PollStateMetricInterval: *pollStateMetricInterval,
			MRMetrics:               metricRecorder,
			MRStateMetrics:          stateMetrics,
		},
	}

	clusterOpts := tjcontroller.Options{
		Options:               xpOpts,
		Provider:              providerCluster,
		SetupFn:               clients.TerraformSetupBuilder(providerCluster.TerraformProvider),
		OperationTrackerStore: tjcontroller.NewOperationStore(log),
	}

	namespacedOpts := tjcontroller.Options{
		Options:               xpOpts,
		Provider:              providerNamespaced,
		SetupFn:               clients.TerraformSetupBuilder(providerNamespaced.TerraformProvider),
		OperationTrackerStore: tjcontroller.NewOperationStore(log),
	}
	// Options embeds xpcontroller.Options by value, so each copy needs its own
	// Features: enabling a flag on one must not enable it on the other.
	clusterOpts.Features = &feature.Flags{}
	namespacedOpts.Features = &feature.Flags{}

	if *enableManagementPolicies {
		clusterOpts.Features.Enable(features.EnableBetaManagementPolicies)
		namespacedOpts.Features.Enable(features.EnableBetaManagementPolicies)
		log.Info("Beta feature enabled", "flag", features.EnableBetaManagementPolicies)
	}

	// SafeStart defers controller setup until the CRDs they watch exist, which
	// needs permission to watch CRDs. Without it the controllers are started
	// eagerly, as they were before, so a provider lacking the RBAC still runs.
	canSafeStart, err := canWatchCRD(ctx, mgr)
	kingpin.FatalIfError(err, "SafeStart precheck failed")
	if canSafeStart {
		crdGate := new(gate.Gate[schema.GroupVersionKind])
		clusterOpts.Gate = crdGate
		namespacedOpts.Gate = crdGate
		kingpin.FatalIfError(customresourcesgate.Setup(mgr, xpcontroller.Options{
			Logger:                  log,
			Gate:                    crdGate,
			MaxConcurrentReconciles: 1,
		}), "Cannot setup CRD gate")
		kingpin.FatalIfError(controllerCluster.SetupGated_sslcertificatesservice(mgr, clusterOpts), "Cannot setup cluster-scoped AlibabaCloud sslcertificatesservice controllers")
		kingpin.FatalIfError(controllerNamespaced.SetupGated_sslcertificatesservice(mgr, namespacedOpts), "Cannot setup namespaced AlibabaCloud sslcertificatesservice controllers")
	} else {
		log.Info("Provider has missing RBAC permissions for watching CRDs, controller SafeStart capability will be disabled")
		kingpin.FatalIfError(controllerCluster.Setup_sslcertificatesservice(mgr, clusterOpts), "Cannot setup cluster-scoped AlibabaCloud sslcertificatesservice controllers")
		kingpin.FatalIfError(controllerNamespaced.Setup_sslcertificatesservice(mgr, namespacedOpts), "Cannot setup namespaced AlibabaCloud sslcertificatesservice controllers")
	}

	kingpin.FatalIfError(mgr.Start(ctrl.SetupSignalHandler()), "Cannot start controller manager")
}

// canWatchCRD reports whether the provider's service account may get, list and
// watch CustomResourceDefinitions, which the CRD gate requires.
func canWatchCRD(ctx context.Context, mgr manager.Manager) (bool, error) {
	verbs := []string{"get", "list", "watch"}
	for _, verb := range verbs {
		sar := &authv1.SelfSubjectAccessReview{
			Spec: authv1.SelfSubjectAccessReviewSpec{
				ResourceAttributes: &authv1.ResourceAttributes{
					Group:    "apiextensions.k8s.io",
					Resource: "customresourcedefinitions",
					Verb:     verb,
				},
			},
		}
		if err := mgr.GetClient().Create(ctx, sar); err != nil {
			return false, errors.Wrapf(err, "unable to perform RBAC check for verb %s on CustomResourceDefinitions", verb)
		}
		if !sar.Status.Allowed {
			return false, nil
		}
	}
	return true, nil
}
