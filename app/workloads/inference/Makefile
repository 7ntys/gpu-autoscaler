.PHONY: help kafka-up kafka-down build-worker build-producer build-all push-all deploy-kafka deploy-triton deploy-worker deploy-all clean

REGISTRY ?= ghcr.io/7ntys/gpu-autoscaler
TAG ?= latest

help:
	@echo "Targets:"
	@echo "  kafka-up         Start local Kafka (docker-compose)"
	@echo "  kafka-down       Stop local Kafka"
	@echo "  build-worker     Build kafka-worker image"
	@echo "  build-producer   Build producer image"
	@echo "  build-all        Build all images"
	@echo "  push-all         Push all images to registry"
	@echo "  deploy-kafka     Deploy Strimzi Kafka to K8s"
	@echo "  deploy-triton    Deploy Triton to K8s"
	@echo "  deploy-worker    Deploy inference worker to K8s"
	@echo "  deploy-all       Deploy full pipeline"
	@echo "  clean            Clean up all resources"

# Local development
kafka-up:
	docker compose -f kafka/docker-compose.yaml up -d

kafka-down:
	docker compose -f kafka/docker-compose.yaml down -v

# Build images
build-worker:
	docker build -t $(REGISTRY)/kafka-worker:$(TAG) kafka-worker/

build-producer:
	docker build -t $(REGISTRY)/producer:$(TAG) producer/

build-triton:
	cd triton && bash models/resnet50/download-model.sh
	docker build -t $(REGISTRY)/triton:$(TAG) triton/

build-all: build-worker build-producer build-triton

# Push images
push-all: build-all
	docker push $(REGISTRY)/kafka-worker:$(TAG)
	docker push $(REGISTRY)/producer:$(TAG)
	docker push $(REGISTRY)/triton:$(TAG)

# Deploy to Kubernetes
deploy-ns:
	kubectl apply -f k8s/namespace.yaml

deploy-kafka: deploy-ns
	kubectl create namespace kafka --dry-run=client -o yaml | kubectl apply -f -
	kubectl apply -f 'https://strimzi.io/install/latest?namespace=kafka' -n kafka
	@echo "Waiting for Strimzi operator..."
	kubectl wait --for=condition=ready pod -l name=strimzi-cluster-operator -n kafka --timeout=120s
	kubectl apply -f kafka/k8s/strimzi-kafka.yaml

deploy-triton: deploy-ns
	kubectl apply -f triton/k8s/deployment.yaml

deploy-worker: deploy-ns
	kubectl apply -f kafka-worker/k8s/deployment.yaml

deploy-scaler: deploy-ns
	kubectl apply -f k8s/scaledobjects.yaml

deploy-all: deploy-kafka deploy-triton deploy-worker deploy-scaler
	@echo "Full pipeline deployed!"
	@echo "Kafka: kubectl -n kafka get kafka"
	@echo "Triton: kubectl -n inference get pods -l app=triton-inference"
	@echo "Worker: kubectl -n inference get pods -l app=inference-worker"

# Cleanup
clean:
	kubectl delete -f k8s/scaledobjects.yaml --ignore-not-found
	kubectl delete -f kafka-worker/k8s/deployment.yaml --ignore-not-found
	kubectl delete -f triton/k8s/deployment.yaml --ignore-not-found
	kubectl delete -f kafka/k8s/strimzi-kafka.yaml --ignore-not-found
	kubectl delete namespace inference --ignore-not-found

# Local testing (no GPU)
run-worker-local:
	cd kafka-worker && go run . --brokers localhost:9093 --triton localhost:8001

run-producer-local:
	cd producer && go run . --brokers localhost:9093 --rps 10 --duration 30s

test-local: kafka-up
	@echo "Starting local test..."
	@echo "Kafka UI: http://localhost:8080"
	@sleep 5
	$(MAKE) run-producer-local &
	$(MAKE) run-worker-local
