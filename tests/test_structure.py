"""
Structure validation tests for dexory-infra-platform POC.
"""

import os
import re
import glob
import pytest

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))

REQUIRED_FILES = [
    "README.md",
    ".gitignore",
    "cmd/infra-cli/main.go",
    "terraform/modules/aws-eks/main.tf",
    "terraform/modules/aws-eks/variables.tf",
    "terraform/modules/azure-aks/main.tf",
    "terraform/modules/azure-aks/variables.tf",
    ".github/workflows/terraform-plan.yml",
    ".github/workflows/terraform-apply.yml",
    "backstage/catalog/catalog-info.yaml",
    "grafana/dashboards/cluster-slo.json",
]

CREDENTIAL_PATTERNS = [
    r'(?i)(password|passwd|secret|api_key)\s*=\s*["\'][^"\']{6,}["\']',
    r'AKIA[0-9A-Z]{16}',
    r'ghp_[0-9a-zA-Z]{36}',
    r'-----BEGIN RSA PRIVATE KEY-----',
]

SOURCE_EXTENSIONS = {".go", ".tf", ".yaml", ".yml", ".json"}


@pytest.mark.parametrize("rel_path", REQUIRED_FILES)
def test_required_file_exists(rel_path):
    assert os.path.isfile(os.path.join(ROOT, rel_path)), f"Missing: {rel_path}"


def _all_source_files():
    files = []
    for ext in SOURCE_EXTENSIONS:
        files.extend(glob.glob(os.path.join(ROOT, "**", f"*{ext}"), recursive=True))
    return files


@pytest.mark.parametrize("filepath", _all_source_files())
def test_no_credentials_in_source(filepath):
    with open(filepath, encoding="utf-8", errors="ignore") as f:
        content = f.read()
    for pattern in CREDENTIAL_PATTERNS:
        assert not re.findall(pattern, content), f"Credential pattern '{pattern}' in {filepath}"


def test_go_cli_has_cluster_command():
    main_go = os.path.join(ROOT, "cmd", "infra-cli", "main.go")
    with open(main_go) as f:
        content = f.read()
    assert "cluster" in content
    assert "ClusterHealth" in content


def test_go_cli_has_quota_command():
    main_go = os.path.join(ROOT, "cmd", "infra-cli", "main.go")
    with open(main_go) as f:
        content = f.read()
    assert "quota" in content
    assert "QuotaStatus" in content


def test_grafana_dashboard_has_slo_panels():
    import json
    dash = os.path.join(ROOT, "grafana", "dashboards", "cluster-slo.json")
    with open(dash) as f:
        data = json.load(f)
    titles = [p["title"] for p in data.get("panels", [])]
    assert any("SLO" in t or "Availability" in t for t in titles), f"No SLO panel found: {titles}"


def test_terraform_modules_have_outputs():
    for mod in ["aws-eks", "azure-aks"]:
        tf = os.path.join(ROOT, "terraform", "modules", mod, "main.tf")
        with open(tf) as f:
            content = f.read()
        assert "output" in content, f"{mod}/main.tf has no outputs"


def test_backstage_catalog_has_components():
    import yaml
    cat = os.path.join(ROOT, "backstage", "catalog", "catalog-info.yaml")
    with open(cat) as f:
        docs = list(yaml.safe_load_all(f))
    kinds = [d.get("kind") for d in docs if d]
    assert "Component" in kinds, f"No Component in catalog-info.yaml: {kinds}"
    assert "System" in kinds, f"No System in catalog-info.yaml: {kinds}"
