// Copyright 2026 Coralogix Ltd.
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

// Package baseline records what a kind does today: the API requests, the CR status after each
// step, the CRD, the RBAC rules, and the finalizer. The goldens are recorded on the handwritten
// kind. A later change to the kind, such as a switch to generated code, shows each behavior
// change as a golden diff.
//
//	UPDATE_GOLDEN=1 go test ./internal/controller/coralogix/baseline
//
// The scenario tests need envtest. `make unit-tests` sets KUBEBUILDER_ASSETS.
package baseline

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/go-logr/logr"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/types"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"k8s.io/utils/ptr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/cache"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/apiutil"
	ctrlconfig "sigs.k8s.io/controller-runtime/pkg/config"
	"sigs.k8s.io/controller-runtime/pkg/envtest"
	logf "sigs.k8s.io/controller-runtime/pkg/log"
	metricsserver "sigs.k8s.io/controller-runtime/pkg/metrics/server"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"
	"sigs.k8s.io/yaml"

	openapicxsdk "github.com/coralogix/coralogix-management-sdk/go/openapi/cxsdk"

	coralogixv1alpha1 "github.com/coralogix/coralogix-operator/v2/api/coralogix/v1alpha1"
	coralogixv1beta1 "github.com/coralogix/coralogix-operator/v2/api/coralogix/v1beta1"
	"github.com/coralogix/coralogix-operator/v2/internal/config"
)

// repoRoot is the path from this package to the repository root.
const repoRoot = "../../../.."

// kind is one Coralogix kind under test. A new kind adds one file that calls register.
type kind struct {
	// name is the testdata directory and the subtest name.
	name string
	// crdFile is the CRD file name under config/crd/bases.
	crdFile string
	// resource is the plural resource name in the RBAC rules.
	resource string
	// rbacExtra names other resources whose rules the RBAC golden records, such as the Secrets
	// that a kind reads and watches.
	rbacExtra []string
	// newFake returns an empty fake of the API that the kind calls.
	newFake func() apiFake
	// newReconciler returns the kind's reconciler, with SDK clients built from the client set.
	newReconciler func(cs *openapicxsdk.ClientSet) reconcile.Reconciler
	scenarios     map[string]func(h *harness)
	// admission maps a case name to a CR manifest. TestAdmission records whether the API server
	// accepts each one, and why it rejects it.
	admission map[string]string
	fidelity  fidelityConfig
	// mask replaces the ids of a golden that change from run to run and are not UUIDs. maskIDs
	// runs after it.
	mask func([]byte) []byte
}

var kinds = map[string]kind{}

func register(k kind) {
	if _, ok := kinds[k.name]; ok {
		panic("kind registered twice: " + k.name)
	}
	kinds[k.name] = k
}

// sortedKinds returns the kinds in name order, so test output is stable.
func sortedKinds() []kind {
	out := make([]kind, 0, len(kinds))
	for _, k := range kinds {
		out = append(out, k)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].name < out[j].name })
	return out
}

func (k kind) goldenDir() string { return filepath.Join("testdata", k.name) }

var (
	envOnce   sync.Once
	envErr    error
	testEnv   *envtest.Environment
	k8sClient client.Client
)

func TestMain(m *testing.M) {
	logf.SetLogger(logr.Discard())
	// metav1.Time reads a CR time into the local zone, and the SDK sends a time in its own zone.
	// A fixed zone keeps request goldens the same on every machine.
	time.Local = time.UTC
	code := m.Run()
	if testEnv != nil {
		if err := testEnv.Stop(); err != nil {
			fmt.Fprintf(os.Stderr, "stop envtest: %v\n", err)
		}
	}
	os.Exit(code)
}

// startEnv starts envtest once, with every CRD of the operator. The shared reconciler reads the
// Kubernetes client and scheme from the config package, so they are set here.
func startEnv(t *testing.T) client.Client {
	t.Helper()
	envOnce.Do(func() {
		scheme := runtime.NewScheme()
		for _, add := range []func(*runtime.Scheme) error{
			clientgoscheme.AddToScheme, coralogixv1alpha1.AddToScheme, coralogixv1beta1.AddToScheme,
		} {
			if envErr = add(scheme); envErr != nil {
				return
			}
		}
		testEnv = &envtest.Environment{
			CRDDirectoryPaths:     []string{filepath.Join(repoRoot, "config", "crd", "bases")},
			ErrorIfCRDPathMissing: true,
		}
		cfg, err := testEnv.Start()
		if err != nil {
			envErr = err
			return
		}
		// A direct client, with no cache, so each step reads what the previous step wrote.
		direct, err := client.New(cfg, client.Options{Scheme: scheme})
		if err != nil {
			envErr = err
			return
		}
		k8sClient = cacheLikeClient{Client: direct}
		config.InitScheme(scheme)
		config.InitClient(k8sClient)
	})
	if envErr != nil {
		t.Fatalf("start envtest: %v\nRun `make unit-tests`, or set KUBEBUILDER_ASSETS.", envErr)
	}
	return k8sClient
}

// cacheLikeClient sets the kind of a typed object that Get reads, as the cached client of the
// manager does. A direct client leaves apiVersion and kind empty, and a controller that reads
// them, such as for an owner reference, would act differently than in a cluster.
type cacheLikeClient struct {
	client.Client
}

func (c cacheLikeClient) Get(ctx context.Context, key client.ObjectKey, obj client.Object, opts ...client.GetOption) error {
	if err := c.Client.Get(ctx, key, obj, opts...); err != nil {
		return err
	}
	if _, untyped := obj.(*unstructured.Unstructured); untyped {
		return nil
	}
	gvk, err := apiutil.GVKForObject(obj, c.Scheme())
	if err != nil {
		return err
	}
	obj.GetObjectKind().SetGroupVersionKind(gvk)
	return nil
}

// harness runs one scenario: one CR, the real reconciler, and a fake Coralogix API.
type harness struct {
	t          *testing.T
	client     client.Client
	server     *fakeServer
	reconciler reconcile.Reconciler
	namespace  string
	key        types.NamespacedName
	gvk        schema.GroupVersionKind
	steps      []step
}

// step is one entry of a scenario golden.
type step struct {
	Step string `json:"step"`
	// Spec is the spec that the step applied, if any.
	Spec any `json:"spec,omitempty"`
	// Rejected is the answer of the API server to an update of the CR that it refused. Such a
	// step runs no reconcile, so its Result is empty, as in a step that only records the remote.
	Rejected *admissionResult  `json:"rejected,omitempty"`
	Requests []recordedRequest `json:"requests"`
	Result   reconcileResult   `json:"result"`
	// Object is the CR after the step. It is null when the CR no longer exists.
	Object *objectState `json:"object"`
	// Remote is what the fake API holds after the step, for a step that records it.
	Remote any `json:"remote,omitempty"`
}

type reconcileResult struct {
	Error        bool   `json:"error"`
	Requeue      bool   `json:"requeue,omitempty"`
	RequeueAfter string `json:"requeueAfter,omitempty"`
}

type objectState struct {
	Finalizers []string `json:"finalizers"`
	Status     any      `json:"status"`
}

func newHarness(t *testing.T, k kind, scenario string) *harness {
	t.Helper()
	c := startEnv(t)
	server := newFakeServer(t, k.newFake())
	cs := openapicxsdk.NewClientSet(openapicxsdk.NewConfigBuilder().WithURL(server.baseURL).Build())

	ns := &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: namespaceName(k.name + "-" + scenario)}}
	if err := c.Create(context.Background(), ns); err != nil {
		t.Fatalf("create namespace: %v", err)
	}
	return &harness{t: t, client: c, server: server, reconciler: k.newReconciler(cs), namespace: ns.Name}
}

var notDNSLabel = regexp.MustCompile(`[^a-z0-9-]+`)

func namespaceName(s string) string {
	s = strings.Trim(notDNSLabel.ReplaceAllString(strings.ToLower(s), "-"), "-")
	if len(s) > 63 {
		s = strings.TrimRight(s[:63], "-")
	}
	return s
}

// Create creates the CR from a YAML manifest in the scenario namespace, then reconciles once.
func (h *harness) Create(name, manifest string) {
	h.t.Helper()
	obj := &unstructured.Unstructured{}
	if err := yaml.Unmarshal([]byte(manifest), &obj.Object); err != nil {
		h.t.Fatalf("%s: parse manifest: %v", name, err)
	}
	obj.SetNamespace(h.namespace)
	h.key = client.ObjectKeyFromObject(obj)
	h.gvk = obj.GroupVersionKind()
	if err := h.client.Create(context.Background(), obj); err != nil {
		h.t.Fatalf("%s: create: %v", name, err)
	}
	h.reconcile(name, obj.Object["spec"])
}

// CreateReleased creates the CR from a YAML manifest with the finalizers and status that a
// released operator wrote, as after a chart upgrade, then reconciles once. The step shows which
// remote resource the operator uses for a CR that it did not create.
func (h *harness) CreateReleased(name, manifest string, finalizers []string, status map[string]any) {
	h.t.Helper()
	obj := &unstructured.Unstructured{}
	if err := yaml.Unmarshal([]byte(manifest), &obj.Object); err != nil {
		h.t.Fatalf("%s: parse manifest: %v", name, err)
	}
	obj.SetNamespace(h.namespace)
	obj.SetFinalizers(finalizers)
	h.key = client.ObjectKeyFromObject(obj)
	h.gvk = obj.GroupVersionKind()
	if err := h.client.Create(context.Background(), obj); err != nil {
		h.t.Fatalf("%s: create: %v", name, err)
	}
	obj.Object["status"] = status
	if err := h.client.Status().Update(context.Background(), obj); err != nil {
		h.t.Fatalf("%s: write the released status: %v", name, err)
	}
	h.reconcile(name, obj.Object["spec"])
}

// CreateRejected tries to create the CR from a YAML manifest, and records that the API server
// refuses it and why. It runs no reconcile, and the CR does not exist.
func (h *harness) CreateRejected(name, manifest string) {
	h.t.Helper()
	obj := &unstructured.Unstructured{}
	if err := yaml.Unmarshal([]byte(manifest), &obj.Object); err != nil {
		h.t.Fatalf("%s: parse manifest: %v", name, err)
	}
	obj.SetNamespace(h.namespace)
	h.key = client.ObjectKeyFromObject(obj)
	h.gvk = obj.GroupVersionKind()
	err := h.client.Create(context.Background(), obj)
	if err == nil {
		h.t.Fatalf("%s: the API server accepted the CR", name)
	}
	rejected := admissionAnswer(h.t, name, err)
	h.steps = append(h.steps, step{
		Step:     name,
		Spec:     obj.Object["spec"],
		Rejected: &rejected,
		Requests: h.server.takeRequests(),
		Object:   h.observe(),
	})
}

// CreateFromFile creates the CR from a manifest file, given relative to the repository root.
func (h *harness) CreateFromFile(name, path string) {
	h.t.Helper()
	raw, err := os.ReadFile(filepath.Join(repoRoot, path))
	if err != nil {
		h.t.Fatal(err)
	}
	h.Create(name, string(raw))
}

// SetSpec replaces the spec of the CR, then reconciles once.
func (h *harness) SetSpec(name string, spec map[string]any) {
	h.t.Helper()
	obj := h.get()
	obj.Object["spec"] = spec
	if err := h.client.Update(context.Background(), obj); err != nil {
		h.t.Fatalf("%s: update: %v", name, err)
	}
	h.reconcile(name, spec)
}

// SetSpecRejected tries to replace the spec of the CR, and records that the API server refuses it
// and why. It runs no reconcile: a refused update starts none.
func (h *harness) SetSpecRejected(name string, spec map[string]any) {
	h.t.Helper()
	obj := h.get()
	obj.Object["spec"] = spec
	err := h.client.Update(context.Background(), obj)
	if err == nil {
		h.t.Fatalf("%s: the API server accepted the update", name)
	}
	rejected := admissionAnswer(h.t, name, err)
	h.steps = append(h.steps, step{
		Step:     name,
		Spec:     spec,
		Rejected: &rejected,
		Requests: h.server.takeRequests(),
		Object:   h.observe(),
	})
}

// Reconcile reconciles once, as a periodic resync or a retry does.
func (h *harness) Reconcile(name string) {
	h.t.Helper()
	h.reconcile(name, nil)
}

// Delete deletes the CR, then reconciles once.
func (h *harness) Delete(name string) {
	h.t.Helper()
	if err := h.client.Delete(context.Background(), h.get()); err != nil {
		h.t.Fatalf("%s: delete: %v", name, err)
	}
	h.reconcile(name, nil)
}

// SetSelector sets the operator's label and namespace selector for the rest of the scenario.
// The selector is global, so the scenarios that use it must not run in parallel.
func (h *harness) SetSelector(s config.Selector) {
	h.t.Helper()
	previous := config.GetConfig().Selector
	config.GetConfig().Selector = s
	h.t.Cleanup(func() { config.GetConfig().Selector = previous })
}

// StatusID returns status.id of the CR.
func (h *harness) StatusID() string {
	h.t.Helper()
	id, _, err := unstructured.NestedString(h.get().Object, "status", "id")
	if err != nil || id == "" {
		h.t.Fatalf("the CR has no status.id (err: %v)", err)
	}
	return id
}

// RecordRemote adds a step that sends no request and records what the fake API holds, such as a
// remote resource that no CR tracks any more.
func (h *harness) RecordRemote(name string, remote any) {
	h.t.Helper()
	h.steps = append(h.steps, step{Step: name, Requests: h.server.takeRequests(), Object: h.observe(), Remote: remote})
}

// API returns the fake API, for a scenario that changes the remote state.
func (h *harness) API() apiFake { return h.server.api }

func (h *harness) get() *unstructured.Unstructured {
	h.t.Helper()
	obj := &unstructured.Unstructured{}
	obj.SetGroupVersionKind(h.gvk)
	if err := h.client.Get(context.Background(), h.key, obj); err != nil {
		h.t.Fatalf("get the CR: %v", err)
	}
	return obj
}

func (h *harness) reconcile(name string, spec any) {
	h.t.Helper()
	res, err := h.reconciler.Reconcile(context.Background(), ctrl.Request{NamespacedName: h.key})
	result := reconcileResult{
		Error: err != nil,
		// Requeue is deprecated, so it is read as "anything other than RequeueAfter".
		Requeue: res != reconcile.Result{RequeueAfter: res.RequeueAfter},
	}
	if res.RequeueAfter != 0 {
		result.RequeueAfter = res.RequeueAfter.String()
	}
	h.steps = append(h.steps, step{
		Step:     name,
		Spec:     spec,
		Requests: h.server.takeRequests(),
		Result:   result,
		Object:   h.observe(),
	})
}

func (h *harness) observe() *objectState {
	h.t.Helper()
	obj := &unstructured.Unstructured{}
	obj.SetGroupVersionKind(h.gvk)
	if err := h.client.Get(context.Background(), h.key, obj); err != nil {
		if apierrors.IsNotFound(err) {
			return nil
		}
		h.t.Fatalf("get the CR: %v", err)
	}
	finalizers := obj.GetFinalizers()
	if finalizers == nil {
		finalizers = []string{}
	}
	return &objectState{Finalizers: finalizers, Status: normalizeStatus(obj.Object["status"])}
}

// normalizeStatus keeps type, status, reason, and observedGeneration of each condition. The time
// changes on each run, and the message holds error text that may change wording.
func normalizeStatus(status any) any {
	m, ok := status.(map[string]any)
	if !ok {
		return status
	}
	out := map[string]any{}
	for k, v := range m {
		out[k] = v
	}
	if conditions, ok := m["conditions"].([]any); ok {
		kept := make([]any, 0, len(conditions))
		for _, c := range conditions {
			cm, _ := c.(map[string]any)
			kept = append(kept, map[string]any{
				"type":               cm["type"],
				"status":             cm["status"],
				"reason":             cm["reason"],
				"observedGeneration": cm["observedGeneration"],
			})
		}
		out["conditions"] = kept
	}
	return out
}

func TestScenarios(t *testing.T) {
	for _, k := range sortedKinds() {
		names := make([]string, 0, len(k.scenarios))
		for name := range k.scenarios {
			names = append(names, name)
		}
		sort.Strings(names)
		for _, name := range names {
			t.Run(k.name+"/"+name, func(t *testing.T) {
				h := newHarness(t, k, name)
				k.scenarios[name](h)
				golden := marshalGolden(t, h.steps)
				if k.mask != nil {
					golden = k.mask(golden)
				}
				checkGolden(t, k.goldenDir(), "scenario_"+name+".json", maskIDs(golden))
			})
		}
	}
}

var uuidPattern = regexp.MustCompile(`[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}`)

// reconcileInterval is the reconcile interval of every recorded reconciler. It is not zero, so
// the goldens show that a successful reconcile asks to run again after the interval.
const reconcileInterval = 10 * time.Minute

// fixedIDPrefix marks the ids that a scenario or case writes itself. They stay as they are.
const fixedIDPrefix = "00000000-0000-4000-8000-"

// maskIDs replaces each id that the API made with <id-N>, in order of first appearance.
func maskIDs(golden []byte) []byte {
	seen := map[string]string{}
	return uuidPattern.ReplaceAllFunc(golden, func(id []byte) []byte {
		if bytes.HasPrefix(id, []byte(fixedIDPrefix)) {
			return id
		}
		if _, ok := seen[string(id)]; !ok {
			seen[string(id)] = fmt.Sprintf("<id-%d>", len(seen)+1)
		}
		return []byte(seen[string(id)])
	})
}

func marshalGolden(t *testing.T, v any) []byte {
	t.Helper()
	raw, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	return append(raw, '\n')
}

// checkGolden compares got with the golden file. UPDATE_GOLDEN=1 rewrites the file.
func checkGolden(t *testing.T, dir, name string, got []byte) {
	t.Helper()
	file := filepath.Join(dir, name)
	if os.Getenv("UPDATE_GOLDEN") == "1" {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, got, 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(file)
	if err != nil {
		t.Fatalf("%v\nRun with UPDATE_GOLDEN=1 to create it.", err)
	}
	if !bytes.Equal(want, got) {
		t.Errorf("%s differs from the golden file.\n%s\nRun with UPDATE_GOLDEN=1 to accept the change.", file, firstDifference(string(want), string(got)))
	}
}

func firstDifference(want, got string) string {
	w, g := strings.Split(want, "\n"), strings.Split(got, "\n")
	for i := 0; i < len(w) || i < len(g); i++ {
		var wl, gl string
		if i < len(w) {
			wl = w[i]
		}
		if i < len(g) {
			gl = g[i]
		}
		if wl != gl {
			return fmt.Sprintf("line %d\n  golden: %s\n  actual: %s", i+1, wl, gl)
		}
	}
	return ""
}

// startManager runs the reconciler of the scenario in a controller-runtime manager, as the
// operator does, until the test ends. Its watches then start each reconcile, so a test can check
// that an event reaches the reconciler. The cache holds only the scenario namespace. The shared
// reconciler reads the client from the config package, so the manager client replaces it.
func (h *harness) startManager() {
	h.t.Helper()
	setup, ok := h.reconciler.(interface{ SetupWithManager(ctrl.Manager) error })
	if !ok {
		h.t.Fatalf("%T has no SetupWithManager", h.reconciler)
	}
	mgr, err := ctrl.NewManager(testEnv.Config, ctrl.Options{
		Scheme:                 config.GetScheme(),
		Metrics:                metricsserver.Options{BindAddress: "0"},
		HealthProbeBindAddress: "0",
		Cache:                  cache.Options{DefaultNamespaces: map[string]cache.Config{h.namespace: {}}},
		Client:                 client.Options{Cache: &client.CacheOptions{DisableFor: config.UncachedObjects()}},
		Controller:             ctrlconfig.Controller{SkipNameValidation: ptr.To(true)},
	})
	if err != nil {
		h.t.Fatalf("new manager: %v", err)
	}
	if err := setup.SetupWithManager(mgr); err != nil {
		h.t.Fatalf("set up the controller: %v", err)
	}
	previous := config.GetClient()
	config.InitClient(mgr.GetClient())
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- mgr.Start(ctx) }()
	h.t.Cleanup(func() {
		cancel()
		if err := <-done; err != nil {
			h.t.Errorf("manager: %v", err)
		}
		config.InitClient(previous)
	})
	if !mgr.GetCache().WaitForCacheSync(ctx) {
		h.t.Fatal("the manager cache did not sync")
	}
}

// eventually waits until cond holds, or fails the test with msg.
func (h *harness) eventually(msg string, cond func() bool) {
	h.t.Helper()
	deadline := time.Now().Add(30 * time.Second)
	for !cond() {
		if time.Now().After(deadline) {
			h.t.Fatalf("timed out: %s", msg)
		}
		time.Sleep(100 * time.Millisecond)
	}
}
