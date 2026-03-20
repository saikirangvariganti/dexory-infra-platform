# dexory-infra-platform

Multi-cloud infrastructure platform POC demonstrating the engineering practices for Dexory's Senior Infrastructure Engineer role.

## Architecture

```
dexory-infra-platform/
├── terraform/
│   └── modules/
│       ├── aws-eks/          # EKS cluster + managed node groups + Karpenter
│       └── azure-aks/        # AKS cluster + node pools + Workload Identity
├── .github/
│   └── workflows/
│       ├── terraform-plan.yml    # PR preview: plan on AWS + Azure
│       └── terraform-apply.yml  # Merge to main: apply with approval gate
├── backstage/
│   └── catalog/
│       ├── catalog-info.yaml     # Service catalogue definition
│       └── system.yaml           # System grouping for infra services
├── grafana/
│   └── dashboards/
│       └── cluster-slo.json      # Kubernetes SLO dashboard (availability + latency)
├── cmd/
│   └── infra-cli/
│       └── main.go               # Go CLI: cluster health, quota check, runbook trigger
└── tests/
    └── test_structure.py         # Structure + credential scanning tests
```

## What This Demonstrates

| Capability | Implementation |
|---|---|
| Multi-cloud IaC | Terraform modules for AWS EKS and Azure AKS with shared variable interfaces |
| GitHub Actions CI/CD | Reusable composite workflows — plan on PR, apply on merge with environment approval |
| Developer experience | Backstage service catalogue with TechDocs integration and Kubernetes plugin |
| Observability | Grafana dashboard with SLO panels for cluster availability and p99 latency |
| Infrastructure tooling | Go CLI (`infra-cli`) for health checks, quota enforcement, and runbook execution |
| Security | IRSA/Workload Identity, OPA Gatekeeper policies, Trivy scanning in CI |

## Quick Start

### Prerequisites

- AWS CLI + Azure CLI configured
- Terraform >= 1.5
- kubectl, helm
- Go 1.22+

### Deploy AWS EKS

```bash
cd terraform/modules/aws-eks
terraform init
terraform plan -var="cluster_name=dexory-staging" -var="region=eu-west-2"
terraform apply
```

### Deploy Azure AKS

```bash
cd terraform/modules/azure-aks
terraform init
terraform plan -var="cluster_name=dexory-staging" -var="location=uksouth"
terraform apply
```

### Run infra-cli

```bash
cd cmd/infra-cli
go run main.go cluster health --context dexory-staging
go run main.go quota check --namespace robotics-team
```

### Run Tests

```bash
pip install pytest
pytest tests/ -v
```

## CI/CD Pipeline Design

The GitHub Actions workflows implement a GitOps-style pipeline:

1. **PR opened** → `terraform-plan.yml` runs `terraform plan` for both AWS and Azure, posts diff as PR comment
2. **PR merged to main** → `terraform-apply.yml` requires manual approval (environment protection rule), then applies
3. **Reusable composite action** at `.github/actions/terraform-setup/` handles init, fmt-check, and plan steps — shared across both cloud modules

## Observability

The Grafana dashboard (`grafana/dashboards/cluster-slo.json`) provides:
- **Availability SLO**: 99.9% uptime tracking with error budget burn rate
- **p99 API latency**: per-namespace latency with SLO breach alerting
- **Node capacity**: CPU and memory headroom with Karpenter provisioner status
- **Deployment frequency**: 28-day rolling DORA metric

## Author

Sai Kiran Goud Variganti — [github.com/saikirangvariganti](https://github.com/saikirangvariganti)
