# Example usage of the aws-rds module
# This configuration demonstrates how to use the module with an existing VPC

module "rds" {
  source = "./aws-rds"

  # Required - VPC configuration
  vpc_id              = var.vpc_id
  subnet_ids          = var.subnet_ids
  allowed_cidr_blocks = var.allowed_cidr_blocks

  # Naming
  project_name = var.project_name
  environment  = var.environment

  # Database configuration
  db_name           = var.db_name
  db_username       = var.db_username
  db_instance_class = var.db_instance_class
  db_engine_version = var.db_engine_version

  # Storage
  db_allocated_storage     = var.db_allocated_storage
  db_max_allocated_storage = var.db_max_allocated_storage

  # High availability
  multi_az            = var.multi_az
  deletion_protection = var.deletion_protection

  # Tags
  tags = var.tags
}
