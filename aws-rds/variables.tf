# Required Variables

variable "vpc_id" {
  description = "ID of the VPC where Aurora will be deployed"
  type        = string
}

variable "subnet_ids" {
  description = "List of subnet IDs for the DB subnet group"
  type        = list(string)
}

variable "allowed_cidr_blocks" {
  description = "List of CIDR blocks allowed to access the Aurora cluster"
  type        = list(string)
}

# Naming Variables

variable "project_name" {
  description = "Project name used for resource naming"
  type        = string
}

variable "environment" {
  description = "Environment name (e.g., production, staging)"
  type        = string
  default     = "production"
}

variable "cluster_identifier" {
  description = "Aurora cluster identifier. If empty, defaults to project_name-cluster"
  type        = string
  default     = ""
}

# Database Configuration

variable "db_name" {
  description = "Name of the database to create"
  type        = string
}

variable "db_username" {
  description = "Master username for the database"
  type        = string
  default     = "admin"
}

variable "db_instance_class" {
  description = "Instance class for Aurora instances (ignored if serverless_v2 is true)"
  type        = string
  default     = "db.r6g.large"
}

variable "db_engine_version" {
  description = "Aurora PostgreSQL engine version"
  type        = string
  default     = "16.4"
}

variable "instance_count" {
  description = "Number of Aurora instances to create"
  type        = number
  default     = 1
}

# Engine Mode

variable "engine_mode" {
  description = "Engine mode for Aurora (provisioned or serverless)"
  type        = string
  default     = "provisioned"

  validation {
    condition     = contains(["provisioned", "serverless"], var.engine_mode)
    error_message = "Engine mode must be 'provisioned' or 'serverless'."
  }
}

# Serverless V2 Configuration

variable "serverless_v2" {
  description = "Enable Aurora Serverless v2 (requires engine_mode = provisioned)"
  type        = bool
  default     = false
}

variable "serverless_v2_min_capacity" {
  description = "Minimum capacity for Serverless v2 (0.5 to 128 in 0.5 increments)"
  type        = number
  default     = 0.5
}

variable "serverless_v2_max_capacity" {
  description = "Maximum capacity for Serverless v2 (0.5 to 128 in 0.5 increments)"
  type        = number
  default     = 16
}

# Authentication

variable "iam_database_authentication_enabled" {
  description = "Enable IAM database authentication"
  type        = bool
  default     = true
}

# Encryption

variable "kms_key_id" {
  description = "KMS key ID for encryption. If null, uses default AWS managed key"
  type        = string
  default     = null
}

# High Availability and Backup

variable "deletion_protection" {
  description = "Enable deletion protection"
  type        = bool
  default     = true
}

variable "skip_final_snapshot" {
  description = "Skip final snapshot when destroying the cluster"
  type        = bool
  default     = false
}

variable "backup_retention_period" {
  description = "Number of days to retain backups"
  type        = number
  default     = 7
}

variable "backup_window" {
  description = "Daily time range for automated backups (UTC)"
  type        = string
  default     = "03:00-04:00"
}

variable "maintenance_window" {
  description = "Weekly time range for maintenance (UTC)"
  type        = string
  default     = "Mon:04:00-Mon:05:00"
}

# Logging

variable "enabled_cloudwatch_logs_exports" {
  description = "List of log types to export to CloudWatch"
  type        = list(string)
  default     = ["postgresql"]
}

# Monitoring

variable "performance_insights_enabled" {
  description = "Enable Performance Insights"
  type        = bool
  default     = true
}

variable "monitoring_interval" {
  description = "Enhanced monitoring interval in seconds (0 to disable)"
  type        = number
  default     = 60
}

# Tags

variable "tags" {
  description = "Additional tags to apply to all resources"
  type        = map(string)
  default     = {}
}
