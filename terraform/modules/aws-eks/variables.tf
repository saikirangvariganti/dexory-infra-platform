variable "cluster_name"        { type = string }
variable "kubernetes_version"  { type = string; default = "1.29" }
variable "region"              { type = string; default = "eu-west-2" }
variable "vpc_id"              { type = string }
variable "private_subnet_ids"  { type = list(string) }
variable "enable_public_endpoint" { type = bool; default = false }
variable "karpenter_version"   { type = string; default = "v0.35.0" }
variable "common_tags"         { type = map(string); default = {} }

variable "node_groups" {
  type = map(object({
    instance_types = list(string)
    desired_size   = number
    min_size       = number
    max_size       = number
    disk_size_gb   = number
    labels         = map(string)
  }))
  default = {
    "system" = {
      instance_types = ["m5.large"]
      desired_size   = 2
      min_size       = 1
      max_size       = 4
      disk_size_gb   = 50
      labels         = { role = "system" }
    }
  }
}
