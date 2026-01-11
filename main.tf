# Example usage of the aws-rds module (Aurora PostgreSQL)
# This configuration demonstrates how to use the module with an existing VPC

module "rds" {
  source = "./aws-rds"

  # Required - VPC configuration
  vpc_id              = var.vpc_id
  subnet_ids          = var.subnet_ids
  allowed_cidr_blocks = var.allowed_cidr_blocks

  # Naming
  project_name       = var.project_name
  environment        = var.environment
  cluster_identifier = var.cluster_identifier

  # Database configuration
  db_name           = var.db_name
  db_username       = var.db_username
  db_instance_class = var.db_instance_class
  db_engine_version = var.db_engine_version
  instance_count    = var.instance_count

  # Engine mode and serverless
  engine_mode                = var.engine_mode
  serverless_v2              = var.serverless_v2
  serverless_v2_min_capacity = var.serverless_v2_min_capacity
  serverless_v2_max_capacity = var.serverless_v2_max_capacity

  # Authentication
  iam_database_authentication_enabled = var.iam_database_authentication_enabled

  # Encryption
  kms_key_id = var.kms_key_id

  # High availability and backup
  deletion_protection     = var.deletion_protection
  skip_final_snapshot     = var.skip_final_snapshot
  backup_retention_period = var.backup_retention_period
  backup_window           = var.backup_window
  maintenance_window      = var.maintenance_window

  # Logging
  enabled_cloudwatch_logs_exports = var.enabled_cloudwatch_logs_exports

  # Monitoring
  performance_insights_enabled = var.performance_insights_enabled
  monitoring_interval          = var.monitoring_interval

  # Tags
  tags = var.tags
}
