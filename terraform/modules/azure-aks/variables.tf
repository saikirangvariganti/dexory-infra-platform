variable "cluster_name"       { type = string }
variable "location"           { type = string; default = "uksouth" }
variable "kubernetes_version" { type = string; default = "1.29" }
variable "subnet_id"          { type = string }
variable "system_node_count"  { type = number; default = 2 }
variable "system_vm_size"     { type = string; default = "Standard_D2s_v3" }
variable "common_tags"        { type = map(string); default = {} }

variable "node_pools" {
  type = map(object({
    vm_size      = string
    node_count   = number
    min_count    = number
    max_count    = number
    disk_size_gb = number
    labels       = map(string)
  }))
  default = {}
}
