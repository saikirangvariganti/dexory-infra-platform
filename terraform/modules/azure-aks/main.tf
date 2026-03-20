/**
 * Azure AKS Cluster Module — Workload Identity, node pools, GitHub Actions integration
 * Demonstrates: multi-cloud parity with AWS EKS module, Azure-native security patterns
 */

terraform {
  required_version = ">= 1.5.0"
  required_providers {
    azurerm = {
      source  = "hashicorp/azurerm"
      version = "~> 3.90"
    }
  }
}

provider "azurerm" {
  features {}
}

# --- Resource Group ---
resource "azurerm_resource_group" "aks" {
  name     = "rg-${var.cluster_name}"
  location = var.location
  tags     = var.common_tags
}

# --- AKS Cluster ---
resource "azurerm_kubernetes_cluster" "main" {
  name                = var.cluster_name
  location            = azurerm_resource_group.aks.location
  resource_group_name = azurerm_resource_group.aks.name
  dns_prefix          = var.cluster_name
  kubernetes_version  = var.kubernetes_version

  # System node pool
  default_node_pool {
    name                = "system"
    node_count          = var.system_node_count
    vm_size             = var.system_vm_size
    os_disk_size_gb     = 100
    vnet_subnet_id      = var.subnet_id
    enable_auto_scaling = true
    min_count           = 1
    max_count           = 5
    node_labels         = { role = "system" }
  }

  # Workload Identity (IRSA equivalent for Azure)
  workload_identity_enabled = true
  oidc_issuer_enabled       = true

  # Managed identity for cluster
  identity {
    type = "SystemAssigned"
  }

  # Network configuration (Azure CNI)
  network_profile {
    network_plugin    = "azure"
    network_policy    = "calico"
    load_balancer_sku = "standard"
    outbound_type     = "loadBalancer"
  }

  # Azure Monitor / Container Insights
  oms_agent {
    log_analytics_workspace_id = azurerm_log_analytics_workspace.aks.id
  }

  # Auto-upgrade channel
  automatic_channel_upgrade = "stable"

  maintenance_window {
    allowed {
      day   = "Sunday"
      hours = [2, 3, 4]
    }
  }

  tags = var.common_tags
}

# --- Additional User Node Pools ---
resource "azurerm_kubernetes_cluster_node_pool" "user" {
  for_each = var.node_pools

  name                  = each.key
  kubernetes_cluster_id = azurerm_kubernetes_cluster.main.id
  vm_size               = each.value.vm_size
  node_count            = each.value.node_count
  enable_auto_scaling   = true
  min_count             = each.value.min_count
  max_count             = each.value.max_count
  os_disk_size_gb       = each.value.disk_size_gb
  vnet_subnet_id        = var.subnet_id
  node_labels           = each.value.labels
  mode                  = "User"

  tags = var.common_tags
}

# --- Log Analytics for Container Insights ---
resource "azurerm_log_analytics_workspace" "aks" {
  name                = "law-${var.cluster_name}"
  location            = azurerm_resource_group.aks.location
  resource_group_name = azurerm_resource_group.aks.name
  sku                 = "PerGB2018"
  retention_in_days   = 30
  tags                = var.common_tags
}

# --- Outputs ---
output "cluster_name"       { value = azurerm_kubernetes_cluster.main.name }
output "cluster_fqdn"       { value = azurerm_kubernetes_cluster.main.fqdn }
output "oidc_issuer_url"    { value = azurerm_kubernetes_cluster.main.oidc_issuer_url }
output "kube_config_raw"    {
  value     = azurerm_kubernetes_cluster.main.kube_config_raw
  sensitive = true
}
