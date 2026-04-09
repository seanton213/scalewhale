# scalewhale

A production-style Kubernetes repository demonstrating **HorizontalPodAutoscaler (HPA)** autoscaling with a lightweight Go service.

## Stack

- **App** — minimal Go HTTP server (`/work`, `/healthz`, `/readyz`, `/metrics`) with no external dependencies
- **Packaging** — multi-stage Docker build, scratch final image
- **Manifests** — Kustomize with `base` + `dev`/`prod` overlays
- **Helm** — equivalent chart with configurable values
- **Autoscaling** — CPU-based HPA (`autoscaling/v2`) with tuned scale-up/scale-down behavior
- **Reliability** — PodDisruptionBudget, topologySpreadConstraints, graceful shutdown
- **Security** — NetworkPolicy, non-root container, read-only root filesystem
- **Load test** — k6 script that triggers visible scale-up then lets scale-down stabilize
- **CI** — GitHub Actions: build, vet, docker build, kubectl dry-run, helm lint

## Structure

```
.
├── app/                        # Go service source + Dockerfile
├── k8s/
│   ├── base/                   # Deployment + Service (environment-agnostic)
│   └── overlays/
│       ├── dev/                # HPA at 50% CPU, maxReplicas 5, fast scale-down
│       └── prod/               # HPA at 70% CPU, maxReplicas 10, slow scale-down + PDB + NetworkPolicy
├── helm/scalewhale/            # Helm chart wrapping the same manifests
├── load-test/k6-script.js      # Ramp → hold → drain traffic pattern
├── kind-config.yaml            # 1 control-plane + 2 worker nodes
└── Makefile                    # All workflows — see `make help`
```

## Prerequisites

```bash
brew install kind kubectl k6
brew install helm          # optional, for helm-deploy target
```

## Quick demo (end-to-end, ~5 min)

```bash
# Terminal 1
make demo          # creates cluster, deploys, starts load test

# Terminal 2 (while load test runs)
make watch         # watch pods and HPA scale in real time
```

You should see pods go from 1 → up to 5 as CPU utilization exceeds 50%, then gradually scale back down after traffic drains.

## Step-by-step

```bash
make cluster       # kind cluster + metrics-server
make deploy        # build image, load into kind, apply dev overlay
make watch         # open in a second terminal
make load-test     # drive traffic — triggers HPA
make teardown      # clean up
```

## Prod overlay

```bash
OVERLAY=prod make deploy
```

Differences from dev:

| | dev | prod |
|---|---|---|
| `minReplicas` | 1 | 2 |
| `maxReplicas` | 5 | 10 |
| CPU target | 50% | 70% |
| Scale-down window | 60s | 300s |
| Scale-up rate | default | +2 pods / 15s |
| PodDisruptionBudget | — | `minAvailable: 1` |
| NetworkPolicy | — | DNS-only egress |

## Helm alternative

```bash
make helm-deploy
# or with prod values:
helm upgrade --install scalewhale helm/scalewhale -f helm/scalewhale/values-prod.yaml --wait
```

## How the HPA demo works

1. `POST /work?ms=500` burns ~500ms of CPU per request.
2. With many concurrent VUs each request pegs the CPU on whichever pod handles it.
3. Once average utilization across all pods exceeds the threshold, the HPA controller adds replicas.
4. New pods absorb the load, utilization drops, and the system stabilizes.
5. When traffic drains, the scale-down stabilization window prevents premature scale-in.

## Design notes

- **Resource requests drive HPA math.** `requests.cpu: 100m` + `targetCPUUtilizationPercentage: 50` means the HPA targets 50m CPU per pod. At 100m actual usage it will double the replica count.
- **`topologySpreadConstraints`** ensures new pods land on different nodes, making scale-out meaningful on a multi-node cluster.
- **Scratch image** — the Go binary is statically compiled with `CGO_ENABLED=0`; the final image has no shell, no OS, no attack surface.
- **Metrics without a library** — `/metrics` emits Prometheus exposition format using only `fmt.Fprintf`. No `client_golang` dependency keeps the module graph empty and the binary tiny.
