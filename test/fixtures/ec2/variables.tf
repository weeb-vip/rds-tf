variable "name_prefix" {
  description = "Prefix for resource names"
  type        = string
}

variable "vpc_id" {
  description = "VPC ID where EC2 will be launched"
  type        = string
}

variable "subnet_id" {
  description = "Subnet ID for EC2 instance"
  type        = string
}

variable "cluster_resource_id" {
  description = "Aurora cluster resource ID for IAM auth"
  type        = string
}

variable "db_username" {
  description = "Database username for IAM auth"
  type        = string
}
