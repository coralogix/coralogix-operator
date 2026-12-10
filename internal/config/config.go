// Copyright 2024 Coralogix Ltd.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package config

import (
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/go-logr/logr"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/utils/strings/slices"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/log/zap"

	openapicxsdk "github.com/coralogix/coralogix-management-sdk/go/openapi/cxsdk"

	"github.com/coralogix/coralogix-operator/v2/internal/utils"
)

var (
	cfg          = &Config{}
	CrClient     client.Client
	scheme       *runtime.Scheme
	once         sync.Once
	validRegions = []string{"AP1", "AP2", "AP3", "EU1", "EU2", "US1", "US2", "US3"}
)

type Config struct {
	CoralogixApiKey             string
	CoralogixOpenApiUrl         string
	Selector                    Selector
	SecretAccess                SecretAccess
	ReconcileIntervals          map[string]time.Duration
	PrometheusRuleController    bool
	RecordingRuleGroupSetSuffix string
	MetricsAddr                 string
	ProbeAddr                   string
	EnableLeaderElection        bool
	LeaderElectionID            string
	SecureMetrics               bool
	EnableHTTP2                 bool
	// APIErrorDetails adds the message of an API error to the reconcile error and the RemoteSynced
	// condition. It is off by default: an API error can repeat a request value.
	APIErrorDetails bool
	// ValidationWebhook runs the validating admission webhook (internal/validateonly). It is off by
	// default.
	ValidationWebhook ValidationWebhook
}

// ValidationWebhookAvailable turns the validation webhook on for -validation-webhook. The webhook is
// not available in this release: the operator ignores the flag, and the chart renders none of its
// objects. Set it to true together with the chart helper
// coralogixOperator.validationWebhookEnabled.
const ValidationWebhookAvailable = false

// ValidationWebhook is the configuration of the validating admission webhook.
type ValidationWebhook struct {
	Enabled bool
	// Name names the Service and the ValidatingWebhookConfiguration of the webhook. Its Secret is
	// <Name>-cert.
	Name string
	// Namespace is the namespace of the operator, from POD_NAMESPACE.
	Namespace string
}

func InitConfig(setupLog logr.Logger) *Config {
	once.Do(func() {
		flag.StringVar(&cfg.MetricsAddr, "metrics-bind-address", ":8080", "The address the metric endpoint binds to.")
		flag.StringVar(&cfg.ProbeAddr, "health-probe-bind-address", ":8081", "The address the probe endpoint binds to.")
		flag.BoolVar(&cfg.EnableLeaderElection, "leader-elect", true,
			"Enable leader election for controller manager. "+
				"Enabling this will ensure there is only one active controller manager.")
		flag.StringVar(&cfg.LeaderElectionID, "leader-election-id", "coralogix-operator",
			"Name of the leader election lease. Used to manage the leader election process.")
		flag.BoolVar(&cfg.SecureMetrics, "metrics-secure", false,
			"If set, the metrics endpoint is served securely via HTTPS. Use --metrics-secure=false to use HTTP instead.")
		flag.BoolVar(&cfg.EnableHTTP2, "enable-http2", false,
			"If set, HTTP/2 will be enabled for the metrics and webhook servers")
		flag.BoolVar(&cfg.APIErrorDetails, "api-error-details", false,
			"If set, the reconcile error log and the RemoteSynced condition include the message of an API error. "+
				"An API error can repeat a request value, so enable it only where the readers of the logs and of the resources may see those values.")
		flag.BoolVar(&cfg.ValidationWebhook.Enabled, "validation-webhook", false,
			"If set, a validating admission webhook sends each create or update of a resource to the Coralogix API with validate_only=true, "+
				"and rejects the resource when the API rejects the write. Needs the Service, the Secret, and the ValidatingWebhookConfiguration of the Helm chart.")
		flag.StringVar(&cfg.ValidationWebhook.Name, "validation-webhook-name", "coralogix-operator-validation",
			"The name of the Service and of the ValidatingWebhookConfiguration of the validation webhook. Its certificate Secret is <name>-cert.")
		flag.BoolVar(&cfg.PrometheusRuleController, "prometheus-rule-controller", true,
			"Determine if the prometheus rule controller should be started. Default is true.")
		flag.StringVar(&cfg.RecordingRuleGroupSetSuffix, "recording-rule-group-set-suffix", "",
			"Suffix to be added to the RecordingRuleGroupSet")

		region := os.Getenv("CORALOGIX_REGION")
		flag.StringVar(&region, "region", region, fmt.Sprintf("The region of your Coralogix cluster. Can be one of %q. Conflicts with 'domain'.", validRegions))

		domain := os.Getenv("CORALOGIX_DOMAIN")
		flag.StringVar(&domain, "domain", domain, "The domain of your Coralogix cluster. Conflicts with 'region'.")

		apiKey := os.Getenv("CORALOGIX_API_KEY")
		flag.StringVar(&cfg.CoralogixApiKey, "api-key", apiKey, "The proper api-key based on your Coralogix cluster's region.")

		labelSelector := os.Getenv("LABEL_SELECTOR")
		flag.StringVar(&labelSelector, "label-selector", labelSelector, "A labelsSelector structure to filter resources by their labels.")

		namespaceSelector := os.Getenv("NAMESPACE_SELECTOR")
		flag.StringVar(&namespaceSelector, "namespace-selector", namespaceSelector, "A labelsSelector structure to filter resources by their namespaces' labels.")

		secretAccess := os.Getenv("SECRET_ACCESS")
		flag.StringVar(&secretAccess, "secret-access", secretAccess,
			fmt.Sprintf("Where the operator may use Secrets: %q (default), %q, or %q. With %q the Secret watch lists only the "+
				"namespaces of -secret-namespaces; with %q no controller watches Secrets, and a resource that reads or writes one fails.",
				SecretAccessAll, SecretAccessNamespaces, SecretAccessNone, SecretAccessNamespaces, SecretAccessNone))

		secretNamespaces := os.Getenv("SECRET_NAMESPACES")
		flag.StringVar(&secretNamespaces, "secret-namespaces", secretNamespaces,
			"Comma separated namespaces whose Secrets the operator may use. Needs -secret-access=namespaces.")

		reconcileIntervals := getReconcileIntervals()

		opts := zap.Options{}
		opts.BindFlags(flag.CommandLine)
		flag.Parse()

		ctrl.SetLogger(zap.New(zap.UseFlagOptions(&opts)))

		var err error
		cfg.CoralogixOpenApiUrl, err = getCoralogixOpenApiUrl(strings.ToUpper(region), domain)
		if err != nil {
			setupLog.Info("invalid arguments for running operator")
			os.Exit(1)
		}

		if cfg.CoralogixApiKey == "" {
			setupLog.Info("required credential is empty")
			os.Exit(1)
		}

		selector, err := parseSelector(labelSelector, namespaceSelector)
		if err != nil {
			setupLog.Info("invalid arguments for running operator")
			os.Exit(1)
		}
		cfg.Selector = *selector

		cfg.SecretAccess, err = ParseSecretAccess(secretAccess, secretNamespaces)
		if err != nil {
			setupLog.Info("invalid arguments for running operator", "reason", err.Error())
			os.Exit(1)
		}

		if cfg.ValidationWebhook.Enabled && !ValidationWebhookAvailable {
			setupLog.Info("the validation webhook is not available in this release, so -validation-webhook is ignored")
		}
		cfg.ValidationWebhook = cfg.ValidationWebhook.available(ValidationWebhookAvailable)
		cfg.ValidationWebhook.Namespace = os.Getenv("POD_NAMESPACE")
		if err := cfg.ValidationWebhook.validate(); err != nil {
			setupLog.Info("invalid arguments for running operator", "reason", err.Error())
			os.Exit(1)
		}

		cfg.ReconcileIntervals, err = parseReconcileIntervals(reconcileIntervals)
		if err != nil {
			setupLog.Info("invalid arguments for running operator")
			os.Exit(1)
		}
	})

	return cfg
}

// available turns the webhook off when it is not available, whatever the flag says.
func (w ValidationWebhook) available(available bool) ValidationWebhook {
	if !available {
		w.Enabled = false
	}
	return w
}

// validate checks that an enabled webhook knows its names.
func (w ValidationWebhook) validate() error {
	if !w.Enabled {
		return nil
	}
	if w.Name == "" {
		return fmt.Errorf("-validation-webhook needs -validation-webhook-name")
	}
	if w.Namespace == "" {
		return fmt.Errorf("-validation-webhook needs the POD_NAMESPACE environment variable")
	}
	return nil
}

func GetConfig() *Config {
	return cfg
}

func getReconcileIntervals() map[string]*string {
	result := make(map[string]*string)
	gvks := utils.GetGVKs(GetScheme())
	for _, gvk := range gvks {
		interval := os.Getenv(fmt.Sprintf("%s_RECONCILE_INTERVAL_SECONDS", strings.ToUpper(gvk.Kind)))
		flag.StringVar(
			&interval,
			fmt.Sprintf("%s-reconcile-interval-seconds", strings.ToLower(gvk.Kind)),
			interval,
			fmt.Sprintf("The interval in seconds between succeding reconciliations for %s. "+
				"Should be at least 30 seconds.", gvk.Kind),
		)
		result[gvk.Kind] = &interval
	}

	return result
}

func parseReconcileIntervals(intervals map[string]*string) (map[string]time.Duration, error) {
	result := make(map[string]time.Duration)
	for crd, interval := range intervals {
		// Default to 0 if not set, which means no custom interval for the CRD.
		// Leaving the operator to reconcile every 10 hours, according to the default manager settings.
		// More info: https://pkg.go.dev/sigs.k8s.io/controller-runtime@v0.20.3/pkg/cache#Options
		if *interval == "" {
			*interval = "0"
		}

		numericInterval, err := strconv.Atoi(*interval)
		if err != nil {
			return nil, fmt.Errorf("invalid interval value for %s: %w", crd, err)
		}

		if numericInterval != 0 && numericInterval < 30 {
			return nil, fmt.Errorf("interval value should be at least 30 seconds")
		}

		result[crd] = time.Second * time.Duration(numericInterval)
	}
	return result, nil
}

func getCoralogixOpenApiUrl(region, domain string) (string, error) {
	if err := validateRegionAndDomain(region, domain); err != nil {
		return "", err
	}

	if region != "" {
		if !slices.Contains(validRegions, region) {
			return "", fmt.Errorf("region value is '%s', but can be one of %q", region, validRegions)
		}
		url, ok := openapicxsdk.URLFromRegion(strings.ToLower(region))
		if !ok {
			return "", fmt.Errorf("unable to get OpenAPI URL from region '%s'", region)
		}
		return url, nil
	}

	return openapicxsdk.URLFromDomain(domain), nil
}

func validateRegionAndDomain(region, domain string) error {
	if region != "" && domain != "" {
		return fmt.Errorf("region and domain flags are mutually exclusive")
	}

	if region == "" && domain == "" {
		return fmt.Errorf("region or domain must be set")
	}

	return nil
}

func InitClient(c client.Client) {
	CrClient = c
}

func InitScheme(s *runtime.Scheme) {
	scheme = s
}

// UncachedObjects lists the types that the client of the manager reads from the API server. A cached
// read of a Secret would start an informer that holds every Secret of the cluster with its data. The
// controllers watch Secret metadata only, and a write reads the value that it needs directly.
func UncachedObjects() []client.Object {
	return []client.Object{&corev1.Secret{}}
}

func GetClient() client.Client {
	return CrClient
}

func GetScheme() *runtime.Scheme {
	return scheme
}
