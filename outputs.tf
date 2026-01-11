# =============================================================================
# RDS Instance Outputs - Production Environment
# =============================================================================

output "production_db_instance_id" {
  description = "ID of the production RDS instance"
  value       = module.rds_production.db_instance_id
}

output "production_db_instance_arn" {
  description = "ARN of the production RDS instance"
  value       = module.rds_production.db_instance_arn
}

output "production_db_instance_identifier" {
  description = "Identifier of the production RDS instance"
  value       = module.rds_production.db_instance_identifier
}

output "production_db_instance_resource_id" {
  description = "Resource ID of the production RDS instance (used for IAM auth policies)"
  value       = module.rds_production.db_instance_resource_id
}

output "production_db_instance_endpoint" {
  description = "Connection endpoint for the production RDS instance"
  value       = module.rds_production.db_instance_endpoint
}

output "production_db_instance_address" {
  description = "Hostname of the production RDS instance"
  value       = module.rds_production.db_instance_address
}

output "production_db_instance_port" {
  description = "Port of the production RDS instance"
  value       = module.rds_production.db_instance_port
}

output "production_db_name" {
  description = "Name of the production database"
  value       = module.rds_production.db_name
}

output "production_security_group_id" {
  description = "ID of the production RDS security group"
  value       = module.rds_production.security_group_id
}

output "production_db_subnet_group_name" {
  description = "Name of the production DB subnet group"
  value       = module.rds_production.db_subnet_group_name
}

output "production_db_secret_arn" {
  description = "ARN of the Secrets Manager secret containing production DB credentials"
  value       = module.rds_production.db_secret_arn
}

output "production_db_secret_name" {
  description = "Name of the Secrets Manager secret containing production DB credentials"
  value       = module.rds_production.db_secret_name
}

output "production_monitoring_role_arn" {
  description = "ARN of the IAM role for enhanced monitoring (production)"
  value       = module.rds_production.monitoring_role_arn
}

# =============================================================================
# RDS Instance Outputs - Development Environment
# =============================================================================

output "development_db_instance_id" {
  description = "ID of the development RDS instance"
  value       = module.rds_development.db_instance_id
}

output "development_db_instance_arn" {
  description = "ARN of the development RDS instance"
  value       = module.rds_development.db_instance_arn
}

output "development_db_instance_identifier" {
  description = "Identifier of the development RDS instance"
  value       = module.rds_development.db_instance_identifier
}

output "development_db_instance_resource_id" {
  description = "Resource ID of the development RDS instance (used for IAM auth policies)"
  value       = module.rds_development.db_instance_resource_id
}

output "development_db_instance_endpoint" {
  description = "Connection endpoint for the development RDS instance"
  value       = module.rds_development.db_instance_endpoint
}

output "development_db_instance_address" {
  description = "Hostname of the development RDS instance"
  value       = module.rds_development.db_instance_address
}

output "development_db_instance_port" {
  description = "Port of the development RDS instance"
  value       = module.rds_development.db_instance_port
}

output "development_db_name" {
  description = "Name of the development database"
  value       = module.rds_development.db_name
}

output "development_security_group_id" {
  description = "ID of the development RDS security group"
  value       = module.rds_development.security_group_id
}

output "development_db_subnet_group_name" {
  description = "Name of the development DB subnet group"
  value       = module.rds_development.db_subnet_group_name
}

output "development_db_secret_arn" {
  description = "ARN of the Secrets Manager secret containing development DB credentials"
  value       = module.rds_development.db_secret_arn
}

output "development_db_secret_name" {
  description = "Name of the Secrets Manager secret containing development DB credentials"
  value       = module.rds_development.db_secret_name
}

output "development_monitoring_role_arn" {
  description = "ARN of the IAM role for enhanced monitoring (development)"
  value       = module.rds_development.monitoring_role_arn
}
