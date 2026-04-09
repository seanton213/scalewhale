IMAGE   := scalewhale:dev
CLUSTER := scalewhale
OVERLAY := dev

.PHONY: help cluster metrics-server build load-image deploy load-test watch teardown demo helm-deploy

help:
	@echo ""
	@echo "  make cluster        create kind cluster (2 workers)"
	@echo "  make build          build Docker image"
	@echo "  make deploy         build + load image + apply kustomize overlay"
	@echo "  make load-test      run k6 load test (triggers HPA scale-up)"
	@echo "  make watch          watch pods and HPA in real time"
	@echo "  make teardown       delete kind cluster"
	@echo "  make demo           full end-to-end: cluster → deploy → load-test"
	@echo ""
	@echo "  OVERLAY=prod make deploy   deploy prod overlay"
	@echo ""

## ── Cluster ──────────────────────────────────────────────────────────────────

cluster:
	kind create cluster --name $(CLUSTER) --config kind-config.yaml
	$(MAKE) metrics-server

# metrics-server is required for CPU-based HPA.
# The --kubelet-insecure-tls patch is needed because kind uses self-signed certs.
metrics-server:
	kubectl apply -f https://github.com/kubernetes-sigs/metrics-server/releases/latest/download/components.yaml
	kubectl patch deployment metrics-server -n kube-system \
	  --type=json \
	  -p='[{"op":"add","path":"/spec/template/spec/containers/0/args/-","value":"--kubelet-insecure-tls"}]'
	kubectl rollout status deployment/metrics-server -n kube-system --timeout=90s

## ── App ──────────────────────────────────────────────────────────────────────

build:
	docker build -t $(IMAGE) app/

load-image: build
	kind load docker-image $(IMAGE) --name $(CLUSTER)

deploy: load-image
	kubectl apply -k k8s/overlays/$(OVERLAY)
	kubectl rollout status deployment/scalewhale --timeout=60s

helm-deploy: load-image
	helm upgrade --install scalewhale helm/scalewhale \
	  --set image.tag=dev \
	  --wait

## ── Demo ─────────────────────────────────────────────────────────────────────

load-test:
	@which k6 > /dev/null || (echo "Install k6: brew install k6" && exit 1)
	k6 run load-test/k6-script.js

# Run in a second terminal while load-test is active.
watch:
	watch -n 2 'kubectl get pods,hpa -o wide'

demo: cluster deploy
	@echo ""
	@echo "Cluster ready. Open a second terminal and run: make watch"
	@echo "Then come back here — starting load test in 5s..."
	@sleep 5
	$(MAKE) load-test

teardown:
	kind delete cluster --name $(CLUSTER)
