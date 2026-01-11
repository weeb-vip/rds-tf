# Aurora Cluster Outputs

output "cluster_id" {
  description = "ID of the Aurora cluster"
  value       = module.rds.cluster_id
}

output "cluster_arn" {
  description = "ARN of the Aurora cluster"
  value       = module.rds.cluster_arn
}

output "cluster_identifier" {
  description = "Identifier of the Aurora cluster"
  value       = module.rds.cluster_identifier
}

output "cluster_resource_id" {
  description = "Resource ID of the Aurora cluster (used for IAM auth policies)"
  value       = module.rds.cluster_resource_id
}

output "cluster_endpoint" {
  description = "Writer endpoint for the Aurora cluster"
  value       = module.rds.cluster_endpoint
}

output "cluster_reader_endpoint" {
  description = "Reader endpoint for the Aurora cluster"
  value       = module.rds.cluster_reader_endpoint
}

output "cluster_port" {
  description = "Port of the Aurora cluster"
  value       = module.rds.cluster_port
}

output "db_name" {
  description = "Name of the database"
  value       = module.rds.db_name
}

# Instance Outputs

output "instance_ids" {
  description = "IDs of the Aurora instances"
  value       = module.rds.instance_ids
}

output "instance_endpoints" {
  description = "Endpoints of the Aurora instances"
  value       = module.rds.instance_endpoints
}

# Security Outputs

output "security_group_id" {
  description = "ID of the Aurora security group"
  value       = module.rds.security_group_id
}

output "db_subnet_group_name" {
  description = "Name of the DB subnet group"
  value       = module.rds.db_subnet_group_name
}

# Secrets Manager Outputs

output "db_secret_arn" {
  description = "ARN of the Secrets Manager secret containing DB credentials"
  value       = module.rds.db_secret_arn
}

output "db_secret_name" {
  description = "Name of the Secrets Manager secret containing DB credentials"
  value       = module.rds.db_secret_name
}

# Monitoring Outputs

output "monitoring_role_arn" {
  description = "ARN of the IAM role for enhanced monitoring"
  value       = module.rds.monitoring_role_arn
}
