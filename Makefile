.PHONY: help helm-repos local-kind-up local-kind-down local-image local-helm-install local-helm-uninstall local-deploy prod-helm-install prod-helm-uninstall prod-image compose-up compose-down compose-logs compose-reset kind-obsv-apply kind-obsv-delete kind-obsv-forward keda-install keda-uninstall kind-bootstrap kind-autoscaler-apply kind-autoscaler-delete
KIND_NAME ?= autoscaler-dev
CHART_DIR ?= charts/autoscaler
IMAGE_NAME ?= autoscaler
IMAGE_TAG  ?= dev
# Default local platform (Mac M1)
PLATFORM   ?= linux/arm64
GO_VERSION ?= 1.23
REGISTRY   ?=

help:
	@echo "Targets:"
	@echo "  helm-repos             Add/update Helm repos (kedacore, prometheus-community)"
	@echo "  local-kind-up          Create kind cluster ($(KIND_NAME))"
	@echo "  local-kind-down        Delete kind cluster ($(KIND_NAME))"
	@echo "  local-image            Build scaler image and load into kind"
	@echo "  local-helm-install     Install umbrella chart with dev values (kind)"
	@echo "  local-helm-uninstall   Uninstall umbrella chart"
	@echo "  local-deploy           kind-up + image + helm-install"
	@echo "  prod-helm-install      Install umbrella chart with bare-metal values"
	@echo "  prod-helm-uninstall    Uninstall umbrella chart (prod)"
	@echo "  compose-up             Start local Prometheus + Grafana (dev/observability)"
	@echo "  compose-down           Stop local dev observability stack"
	@echo "  compose-logs           Tail logs for dev observability services"
	@echo "  compose-reset          Stop stack and remove volumes"
	@echo "  kind-obsv-apply        Apply Prometheus+Grafana manifests to kind (observability ns)"
	@echo "  kind-obsv-delete       Delete Prometheus+Grafana manifests from kind"
	@echo "  kind-obsv-forward      Port-forward Prometheus (9090) & Grafana (3000)"
	@echo "  keda-install           Install KEDA via Helm (ns=keda)"
	@echo "  keda-uninstall         Uninstall KEDA (ns=keda)"
	@echo "  kind-bootstrap         Create kind, install observability + KEDA"

helm-repos:
	@helm repo add kedacore https://kedacore.github.io/charts >/dev/null 2>&1 || true
	@helm repo add prometheus-community https://prometheus-community.github.io/helm-charts >/dev/null 2>&1 || true
	@helm repo update

local-kind-up:
	kind create cluster --name $(KIND_NAME) --config infra/kind/cluster.yaml

local-kind-down:
	kind delete cluster --name $(KIND_NAME)

local-image:
	$(MAKE) -C app/scalers/keda-gpu-scaler build-image IMAGE_NAME=$(IMAGE_NAME) IMAGE_TAG=$(IMAGE_TAG) PLATFORM=$(PLATFORM) GO_VERSION=$(GO_VERSION)
	kind load docker-image $(IMAGE_NAME):$(IMAGE_TAG) --name $(KIND_NAME)

local-helm-install: helm-repos
	helm upgrade --install autoscaler $(CHART_DIR) -f $(CHART_DIR)/values-dev-kind.yaml

local-helm-uninstall:
	helm uninstall autoscaler || true

local-deploy: local-kind-up local-image local-helm-install

prod-helm-install: helm-repos
	helm upgrade --install autoscaler $(CHART_DIR) -f $(CHART_DIR)/values-baremetal.yaml

prod-helm-uninstall:
	helm uninstall autoscaler || true

prod-image:
	@if [ -z "$(REGISTRY)" ]; then echo "REGISTRY is required (e.g., ghcr.io/you or registry.local)"; exit 1; fi
	$(MAKE) -C app/scalers/keda-gpu-scaler build-image-prod IMAGE_NAME=$(IMAGE_NAME) IMAGE_TAG=$(IMAGE_TAG) GO_VERSION=$(GO_VERSION) REGISTRY=$(REGISTRY)

compose-up:
	docker compose -f dev/observability/docker-compose.yml up -d

compose-down:
	docker compose -f dev/observability/docker-compose.yml down

compose-logs:
	docker compose -f dev/observability/docker-compose.yml logs -f --tail=200

compose-reset:
	docker compose -f dev/observability/docker-compose.yml down -v

kind-obsv-apply:
	kubectl apply -f infra/kind/observability/namespace.yaml
	kubectl apply -f infra/kind/observability/prometheus-configmap.yaml
	kubectl apply -f infra/kind/observability/prometheus-deployment.yaml
	kubectl apply -f infra/kind/observability/grafana-config.yaml
	kubectl apply -f infra/kind/observability/grafana-deployment.yaml

kind-autoscaler-apply:
	kubectl create namespace autoscaler
	kubectl apply -f infra/kind/autoscaler/scaler.yaml
	kubectl apply -f infra/kind/autoscaler/scaler-service.yaml
	kubectl apply -f infra/kind/autoscaler/scaler-rbac.yaml

kind-autoscaler-delete:
	kubectl delete -f infra/kind/autoscaler/scaler-rbac.yaml --ignore-not-found
	kubectl delete -f infra/kind/autoscaler/scaler-service.yaml --ignore-not-found
	kubectl delete -f infra/kind/autoscaler/scaler.yaml --ignore-not-found

kind-demo-apply:
	kubectl create namespace demo
	kubectl apply -f infra/kind/autoscaler/demo/demo-worker.yaml
	kubectl apply -f infra/kind/autoscaler/demo/demo-scaledobject.yaml

kind-demo-delete:
	kubectl delete -f infra/kind/autoscaler/demo/demo-scaledobject.yaml --ignore-not-found
	kubectl delete -f infra/kind/autoscaler/demo/demo-worker.yaml --ignore-not-found
	kubectl delete namespace demo --ignore-not-found

kind-obsv-delete:
	kubectl delete -f infra/kind/observability/grafana-deployment.yaml --ignore-not-found
	kubectl delete -f infra/kind/observability/grafana-config.yaml --ignore-not-found
	kubectl delete -f infra/kind/observability/prometheus-deployment.yaml --ignore-not-found
	kubectl delete -f infra/kind/observability/prometheus-configmap.yaml --ignore-not-found
	kubectl delete -f infra/kind/observability/namespace.yaml --ignore-not-found

kind-obsv-forward:
	@echo "Forwarding Prometheus -> http://localhost:9090 and Grafana -> http://localhost:3000"
	@echo "Press Ctrl+C to stop"
	kubectl -n observability port-forward svc/prometheus 9090:9090 >/dev/null 2>&1 & \
	  kubectl -n observability port-forward svc/grafana 3000:3000

keda-install: helm-repos
	helm upgrade --install keda kedacore/keda -n keda --create-namespace

keda-uninstall:
	helm uninstall keda -n keda || true

kind-bootstrap: local-kind-up kind-obsv-apply keda-install kind-autoscaler-apply

# -------------------------------------------------------------------------
# GKE Infrastructure Targets (Cloud)
# -------------------------------------------------------------------------
GKE_DIR := infra/gke

# Create/Update infrastructure
gke-up:
	@echo "Creating GKE infrastructure..."
	cd $(GKE_DIR) && terraform init && terraform apply -auto-approve
	$(MAKE) gke-config
	@echo "✅ Infrastructure ready. Use 'make gke-deploy' to install the application."

# Destroy infrastructure
gke-down:
	@echo "⚠️  Destroying GKE infrastructure..."
	@echo "Checking if Helm release exists..."
	-helm uninstall gpu-autoscaler -n autoscaler
	-kubectl delete namespace autoscaler
	@echo "Running terraform destroy..."
	cd $(GKE_DIR) && terraform destroy -auto-approve
	@echo "✅ Infrastructure destroyed."

# Configure local tools (kubectl, docker)
gke-config:
	@echo "Configuring kubectl and docker..."
	cd $(GKE_DIR) && terraform output -raw kubectl_command | bash
	cd $(GKE_DIR) && terraform output -raw docker_auth_command | bash

# Build images and deploy application
gke-deploy: helm-repos gke-config
	$(eval REGISTRY := $(shell cd $(GKE_DIR) && terraform output -raw registry_url))
	@if [ -z "$(REGISTRY)" ]; then echo "❌ Error: Could not get registry URL. Is infra up?"; exit 1; fi
	@echo "📦 Building and pushing images to $(REGISTRY)..."
	$(MAKE) -C app/scalers/keda-gpu-scaler build-image-prod IMAGE_NAME=$(IMAGE_NAME) IMAGE_TAG=$(IMAGE_TAG) REGISTRY=$(REGISTRY) GO_VERSION=$(GO_VERSION)
	$(MAKE) -C app/workloads/inference build-worker REGISTRY=$(REGISTRY) TAG=latest
	@echo "🚀 Deploying Helm chart..."
	helm dependency update $(CHART_DIR)
	helm upgrade --install gpu-autoscaler $(CHART_DIR) \
		-f $(CHART_DIR)/values-gke.yaml \
		--set image.repository=$(REGISTRY)/$(IMAGE_NAME) \
		--set image.tag=$(IMAGE_TAG) \
		--set worker.image.repository=$(REGISTRY)/kafka-worker \
		--set worker.image.tag=latest \
		-n autoscaler --create-namespace

