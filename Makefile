
# Image URL to use all building/pushing image targets
IMG ?= coralogixrepo/coralogix-operator:latest
# ENVTEST_K8S_VERSION refers to the version of kubebuilder assets to be downloaded by envtest binary.
ENVTEST_K8S_VERSION = 1.30.3
# UPGRADE_DRYRUN_K8S_VERSION is the API server version of the upgrade dry-run tool, apart from the
# unit tests. The tool turns off the CRDValidationRatcheting feature gate, and a later Kubernetes
# locks the gate on: its API server does not start with the flag. Raise this only to a version
# that still accepts the flag.
UPGRADE_DRYRUN_K8S_VERSION = 1.30.3

# Get the currently used golang install path (in GOPATH/bin, unless GOBIN is set)
ifeq (,$(shell go env GOBIN))
GOBIN=$(shell go env GOPATH)/bin
else
GOBIN=$(shell go env GOBIN)
endif

# Setting SHELL to bash allows bash commands to be executed by recipes.
# Options are set to exit when a recipe line exits non-zero or a piped command fails.
SHELL = /usr/bin/env bash -o pipefail
.SHELLFLAGS = -ec

.PHONY: all
all: build

##@ General

# The help target prints out all targets with their descriptions organized
# beneath their categories. The categories are represented by '##@' and the
# target descriptions by '##'. The awk commands is responsible for reading the
# entire set of makefiles included in this invocation, looking for lines of the
# file as xyz: ## something, and then pretty-format the target and help. Then,
# if there's a line with ##@ something, that gets pretty-printed as a category.
# More info on the usage of ANSI control characters for terminal formatting:
# https://en.wikipedia.org/wiki/ANSI_escape_code#SGR_parameters
# More info on the awk command:
# http://linuxcommand.org/lc3_adv_awk.php

.PHONY: help
help: ## Display this help.
	@awk 'BEGIN {FS = ":.*##"; printf "\nUsage:\n  make \033[36m<target>\033[0m\n"} /^[a-zA-Z_0-9-]+:.*?##/ { printf "  \033[36m%-15s\033[0m %s\n", $$1, $$2 } /^##@/ { printf "\n\033[1m%s\033[0m\n", substr($$0, 5) } ' $(MAKEFILE_LIST)

##@ Development

.PHONY: manifests
manifests: controller-gen ## Generate ClusterRole and CustomResourceDefinition objects.
	$(CONTROLLER_GEN) rbac:roleName=manager-role crd paths="./..." output:crd:artifacts:config=config/crd/bases

.PHONY: generate
generate: controller-gen ## Generate code containing DeepCopy, DeepCopyInto, and DeepCopyObject method implementations.
	$(CONTROLLER_GEN) object:headerFile="hack/boilerplate.go.txt" paths="./..."

.PHONY: lint
lint: golangci-lint
	$(GOLANGCI_LINT) run

.PHONY: unit-tests
unit-tests: manifests generate envtest prometheus-crds ## Run tests.
	KUBEBUILDER_ASSETS="$(shell $(ENVTEST) use $(ENVTEST_K8S_VERSION) --bin-dir $(LOCALBIN) -p path)" \
	PROMETHEUS_CRDS_DIR="$(PROMETHEUS_CRDS_DIR)" \
	go test ./internal/controller/... ./internal/config/... ./internal/validateonly/... ./api/... ./internal/utils/... ./tests/e2e/operatorready/... ./tests/e2e/celflake/... -coverprofile cover.out

##@ Code generation

.PHONY: codegen
codegen: ## Generate the kinds of tools/opgen/kinds.yaml, then the code, manifests, API docs, and Helm CRDs.
	cd tools/opgen && go run ./cmd/opgen generate
	$(MAKE) generate manifests generate-api-docs helm-update-crds

.PHONY: opgen-test
opgen-test: controller-gen ## Build, vet, and test the operator generator.
	cd tools/opgen && go build ./... && go vet ./... && CONTROLLER_GEN=$(CONTROLLER_GEN) go test ./...

.PHONY: opgen-test-shard
opgen-test-shard: controller-gen ## Test one shard of the operator generator: make opgen-test-shard SHARD=0 SHARDS=4.
	CONTROLLER_GEN=$(CONTROLLER_GEN) bash tools/opgen/scripts/test-shard.sh $(SHARD) $(SHARDS) $(OPGEN_TEST_FLAGS)

.PHONY: crd-size-check
crd-size-check: ## Fail when a CRD is too large for a client-side apply.
	go run ./hack/crd-size-check config/crd/bases

##@ Upgrade dry run

.PHONY: upgrade-dryrun
upgrade-dryrun: ## Build the operator upgrade dry-run tool into bin/upgrade-dryrun.
	cd tools/upgrade-dryrun && go build -o $(LOCALBIN)/upgrade-dryrun .

.PHONY: upgrade-dryrun-test
upgrade-dryrun-test: ## Build, vet, and test the upgrade dry-run tool. Runs no operator.
	cd tools/upgrade-dryrun && go build ./... && go vet -tags dryrun ./... && go test ./...

.PHONY: upgrade-dryrun-run-tests
# The environment variable UPGRADE_DRYRUN_RUN selects tests by go test -run, such as
# TestAllAlertScenarios, and UPGRADE_DRYRUN_TIMEOUT sets the go test timeout (default 80m). The
# tests run one after another, because the operator versions share a fixed port and so run one at
# a time on a host. CI runs only the Alert tests (T4 and the API server test).
upgrade-dryrun-run-tests: envtest ## Run T1-T9 and the API server tests: build operator versions and run them against the fake API (minutes).
	cd tools/upgrade-dryrun && \
	KUBEBUILDER_ASSETS="$(shell $(ENVTEST) use $(UPGRADE_DRYRUN_K8S_VERSION) --bin-dir $(LOCALBIN) -p path)" \
	go test -tags dryrun -timeout "$${UPGRADE_DRYRUN_TIMEOUT:-80m}" -v -run "$${UPGRADE_DRYRUN_RUN:-.}" . ./internal/kube/

.PHONY: upgrade-dryrun-assets
upgrade-dryrun-assets: envtest ## Print the envtest binary directory that the upgrade dry-run tool uses.
	@$(ENVTEST) use $(UPGRADE_DRYRUN_K8S_VERSION) --bin-dir $(LOCALBIN) -p path

##@ Documentation
.PHONY: generate-api-docs
generate-api-docs: crdoc ## Generate API documentation.
	$(CRDOC) --resources config/crd/bases --output docs/api.md

##@ Build

.PHONY: build
build: generate ## Build manager binary.
	go build -o bin/manager cmd/main.go

GOARCH ?= amd64
# Used by CI to build the binary on the runner instead of inside the Dockerfile builder
# stage, so that the Go build cache can be reused between workflow runs. The image is then
# assembled from Dockerfile.ci. Deliberately does not depend on `generate`: the generated
# files are committed and verified by the sanity workflow.
.PHONY: build-linux
build-linux: ## Build the manager binary for linux, for packaging into the container image.
	CGO_ENABLED=0 GOOS=linux GOARCH=$(GOARCH) go build -o dist/manager cmd/main.go

.PHONY: run
run: manifests generate ## Run a controller from your host.
	go run cmd/main.go

# If you wish built the manager image targeting other platforms you can use the --platform flag.
# (i.e. docker build --platform linux/arm64 ). However, you must enable docker buildKit for it.
# More info: https://docs.docker.com/develop/develop-images/build_enhancements/
.PHONY: docker-build
docker-build:  ## Build docker image with the manager.
	docker build -t ${IMG} .

.PHONY: docker-push
docker-push: ## Push docker image with the manager.
	docker push ${IMG}

# PLATFORMS defines the target platforms for  the manager image be build to provide support to multiple
# architectures. (i.e. make docker-buildx IMG=myregistry/mypoperator:0.0.1). To use this option you need to:
# - able to use docker buildx . More info: https://docs.docker.com/build/buildx/
# - have enable BuildKit, More info: https://docs.docker.com/develop/develop-images/build_enhancements/
# - be able to push the image for your registry (i.e. if you do not inform a valid value via IMG=<myregistry/image:<tag>> than the export will fail)
# To properly provided solutions that supports more than one platform you should use this option.
PLATFORMS ?= linux/arm64,linux/amd64,linux/s390x,linux/ppc64le
.PHONY: docker-buildx
docker-buildx: ## Build and push docker image for the manager for cross-platform support
	# The Dockerfile now pins its builder stage to --platform=${BUILDPLATFORM} itself, so the
	# Dockerfile.cross copy this target used to generate is no longer needed. The `test`
	# prerequisite is also gone: no such target exists, so this recipe could never run.
	# `-` on create and rm only: create fails when the builder already exists, and rm is
	# best-effort cleanup. The build itself must propagate its exit code, or this target can
	# report success without having published anything.
	- docker buildx create --name project-v3-builder
	docker buildx use project-v3-builder
	docker buildx build --push --platform=$(PLATFORMS) --tag ${IMG} -f Dockerfile .
	- docker buildx rm project-v3-builder

##@ Deployment

ifndef ignore-not-found
  ignore-not-found = false
endif

.PHONY: install
install: manifests kustomize ## Install CRDs into the K8s cluster specified in ~/.kube/config.
	$(KUSTOMIZE) build config/crd | kubectl apply -f -

.PHONY: uninstall
uninstall: manifests kustomize ## Uninstall CRDs from the K8s cluster specified in ~/.kube/config. Call with ignore-not-found=true to ignore resource not found errors during deletion.
	$(KUSTOMIZE) build config/crd | kubectl delete --ignore-not-found=$(ignore-not-found) -f -

.PHONY: install-prometheus-crds
install-prometheus-crds:
	kubectl apply -f https://raw.githubusercontent.com/prometheus-operator/prometheus-operator/master/example/prometheus-operator-crd-full/monitoring.coreos.com_prometheusrules.yaml
	kubectl apply -f https://raw.githubusercontent.com/prometheus-operator/prometheus-operator/master/example/prometheus-operator-crd-full/monitoring.coreos.com_servicemonitors.yaml

.PHONY: deploy
deploy: manifests kustomize install-prometheus-crds
	cd config/manager && $(KUSTOMIZE) edit set image controller=${IMG}
	$(KUSTOMIZE) build config/default | envsubst | kubectl apply -f -

.PHONY: undeploy
undeploy: ## Undeploy controller from the K8s cluster specified in ~/.kube/config. Call with ignore-not-found=true to ignore resource not found errors during deletion.
	$(KUSTOMIZE) build config/default | kubectl delete --ignore-not-found=$(ignore-not-found) -f -

##@ Build Dependencies

## Location to install dependencies to
LOCALBIN ?= $(shell pwd)/bin
$(LOCALBIN):
	mkdir -p $(LOCALBIN)

## Tool Binaries
KUSTOMIZE ?= $(LOCALBIN)/kustomize
CONTROLLER_GEN ?= $(LOCALBIN)/controller-gen
ENVTEST ?= $(LOCALBIN)/setup-envtest
CRDOC ?= $(LOCALBIN)/crdoc
HELM_DOCS ?= $(LOCALBIN)/helm-docs
GOLANGCI_LINT ?= $(LOCALBIN)/golangci-lint
GINKGO ?= $(LOCALBIN)/ginkgo

## Tool Versions
KUSTOMIZE_VERSION ?= v5.3.0
CONTROLLER_TOOLS_VERSION ?= v0.17.2
HELM_DOCS_VERSION ?= v1.14.2
GOLANGCI_LINT_VERSION ?= v2.12.2
# Keep the ginkgo CLI on the same version as the library in go.mod.
GINKGO_VERSION ?= $(shell go list -m -f '{{.Version}}' github.com/onsi/ginkgo/v2)

KUSTOMIZE_INSTALL_SCRIPT ?= "https://raw.githubusercontent.com/kubernetes-sigs/kustomize/master/hack/install_kustomize.sh"
.PHONY: kustomize
kustomize: $(KUSTOMIZE) ## Download kustomize locally if necessary.
$(KUSTOMIZE): $(LOCALBIN)
	test -s $(LOCALBIN)/kustomize || { curl -Ss $(KUSTOMIZE_INSTALL_SCRIPT) | bash -s -- $(subst v,,$(KUSTOMIZE_VERSION)) $(LOCALBIN); }

.PHONY: controller-gen
controller-gen: $(CONTROLLER_GEN) ## Download controller-gen locally if necessary.
$(CONTROLLER_GEN): $(LOCALBIN)
	test -s $(LOCALBIN)/controller-gen || GOBIN=$(LOCALBIN) go install sigs.k8s.io/controller-tools/cmd/controller-gen@$(CONTROLLER_TOOLS_VERSION)

.PHONY: envtest
envtest: $(ENVTEST) ## Download envtest-setup locally if necessary.
$(ENVTEST): $(LOCALBIN)
	test -s $(LOCALBIN)/setup-envtest || GOBIN=$(LOCALBIN) go install sigs.k8s.io/controller-runtime/tools/setup-envtest@latest

.PHONY: ginkgo
ginkgo: $(GINKGO) ## Download the ginkgo CLI locally if necessary.
$(GINKGO): $(LOCALBIN)
	test -s $(LOCALBIN)/ginkgo || GOBIN=$(LOCALBIN) go install github.com/onsi/ginkgo/v2/ginkgo@$(GINKGO_VERSION)

# The unit tests run against envtest, which needs the Prometheus Operator CRDs on disk.
PROMETHEUS_CRDS_DIR ?= $(LOCALBIN)/prometheus-crds
PROMETHEUS_CRDS_URL ?= https://raw.githubusercontent.com/prometheus-operator/prometheus-operator/master/example/prometheus-operator-crd-full
.PHONY: prometheus-crds
prometheus-crds: ## Download the Prometheus Operator CRDs locally if necessary.
	@mkdir -p $(PROMETHEUS_CRDS_DIR)
	test -s $(PROMETHEUS_CRDS_DIR)/prometheusrules.yaml || curl -sSfLo $(PROMETHEUS_CRDS_DIR)/prometheusrules.yaml $(PROMETHEUS_CRDS_URL)/monitoring.coreos.com_prometheusrules.yaml
	test -s $(PROMETHEUS_CRDS_DIR)/servicemonitors.yaml || curl -sSfLo $(PROMETHEUS_CRDS_DIR)/servicemonitors.yaml $(PROMETHEUS_CRDS_URL)/monitoring.coreos.com_servicemonitors.yaml

.PHONY: crdoc
crdoc: $(CRDOC) ## Download crdoc locally if necessary.
$(CRDOC): $(LOCALBIN)
	test -s $(LOCALBIN)/crdoc || GOBIN=$(LOCALBIN) go install fybrik.io/crdoc@latest

.PHONY: helm-docs
helm-docs: $(HELM_DOCS) ## Download helm-docs locally if necessary.
$(HELM_DOCS): $(LOCALBIN)
	test -s $(LOCALBIN)/helm-docs || GOBIN=$(LOCALBIN) go install github.com/norwoodj/helm-docs/cmd/helm-docs@$(HELM_DOCS_VERSION)

.PHONY: golangci-lint
golangci-lint: $(GOLANGCI_LINT) ## Download golangci-lint locally if necessary.
$(GOLANGCI_LINT): $(LOCALBIN)
	test -s $(LOCALBIN)/golangci-lint || GOBIN=$(LOCALBIN) go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION)

.PHONY: integration-tests
integration-tests:
	kubectl kuttl test

# The e2e specs spend nearly all of their time polling the operator and the Coralogix API, so
# running them across several processes cuts the wall-clock time a long way. Every Describe is
# Ordered, so the specs inside a container still run in sequence on a single process.
# scim-migration is the old-operator-then-PR-image Group upgrade spec; it is not safe to run
# next to the rest of the suite.
E2E_PROCS ?= 4
E2E_TIMEOUT ?= 30m
# The coverage specs are generated and run in their own shards (tests/e2e/coverage-shards.yaml).
# org-key marks the specs of an API that takes only an organization API key (the Team specs). The
# shared CI accounts have team keys, so the org-key job runs them: E2E_GINKGO_LABEL_FILTER=org-key.
E2E_GINKGO_LABEL_FILTER ?= !scim-migration && !coverage && !org-key
.PHONY: e2e-tests
e2e-tests: ginkgo
	$(GINKGO) --procs=$(E2E_PROCS) --timeout=$(E2E_TIMEOUT) --label-filter="$(E2E_GINKGO_LABEL_FILTER)" -v ./tests/e2e/

.PHONY: helm-sync-check
helm-sync-check:
	bash scripts/helm-sync-check.sh

.PHONY: helm-update-crds
helm-update-crds:
	sh scripts/helm-update-crds.sh

.PHONY: helm-sync-docs
helm-sync-docs: helm-docs
	$(HELM_DOCS)

##@ Release

BUMP ?= patch

.PHONY: bump
bump: ## Open a release PR from origin/main with the version bumped (BUMP=patch|minor|major, default patch); merging it releases.
	bash scripts/release-pr.sh $(BUMP)

.PHONY: bump-version
bump-version: ## Bump the version in cmd/main.go and the chart in the working tree only (BUMP=patch|minor|major). `make bump` runs it.
	bash scripts/bump-version.sh $(BUMP)
	$(MAKE) helm-sync-docs
