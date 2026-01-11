# =============================================================================
# Example Usage of AWS RDS PostgreSQL Module
# =============================================================================
#
# This module creates a standard RDS PostgreSQL instance. The "development"
# example below uses db.t3.micro which is AWS Free Tier eligible:
# - 750 hours per month of db.t3.micro
# - 20 GB of General Purpose (SSD) storage
# - 20 GB of backup storage
# =============================================================================

# -----------------------------------------------------------------------------
# Example 1: Production-Ready Configuration
# -----------------------------------------------------------------------------
# - Multi-AZ deployment for high availability
# - Larger instance class for better performance
# - Enhanced monitoring enabled
# - Deletion protection enabled
# - 7-day backup retention
# - IAM authentication enabled
# - Storage autoscaling enabled
# -----------------------------------------------------------------------------

module "rds_production" {
  source = "./aws-rds"

  # Required - VPC configuration
  vpc_id              = var.vpc_id
  subnet_ids          = var.subnet_ids
  allowed_cidr_blocks = var.allowed_cidr_blocks

  # Naming
  project_name = "myapp-prod"
  environment  = "production"

  # Database configuration
  db_name           = "myappdb"
  db_username       = "dbadmin"
  db_instance_class = "db.t3.medium" # 2 vCPU, 4 GB RAM
  db_engine_version = "16.4"

  # Storage
  allocated_storage     = 100
  max_allocated_storage = 500 # Enable autoscaling up to 500 GB
  storage_type          = "gp3"

  # High availability
  multi_az = true

  # Authentication
  iam_database_authentication_enabled = true

  # Backup and protection
  deletion_protection     = true
  skip_final_snapshot     = false
  backup_retention_period = 7
  backup_window           = "03:00-04:00"
  maintenance_window      = "Mon:04:00-Mon:05:00"

  # Monitoring
  performance_insights_enabled = true
  monitoring_interval          = 60 # Enhanced monitoring every 60 seconds

  # Logging
  enabled_cloudwatch_logs_exports = ["postgresql"]

  tags = {
    Team       = "platform"
    CostCenter = "engineering"
  }
}

# -----------------------------------------------------------------------------
# Example 2: Development / Free Tier Configuration
# -----------------------------------------------------------------------------
# - db.t3.micro instance (Free Tier eligible)
# - 20 GB storage (Free Tier limit)
# - Single-AZ (no Multi-AZ to stay in free tier)
# - Minimal monitoring to reduce costs
# - No deletion protection (easier cleanup)
# - Estimated cost: $0/month within Free Tier limits
# -----------------------------------------------------------------------------

module "rds_development" {
  source = "./aws-rds"

  # Required - VPC configuration
  vpc_id              = var.vpc_id
  subnet_ids          = var.subnet_ids
  allowed_cidr_blocks = var.allowed_cidr_blocks

  # Naming
  project_name = "myapp-dev"
  environment  = "development"

  # Database configuration
  db_name           = "myappdb"
  db_username       = "dbadmin"
  db_instance_class = "db.t3.micro" # Free Tier eligible
  db_engine_version = "16.4"

  # Storage - Free Tier limits
  allocated_storage     = 20 # Free Tier: 20 GB
  max_allocated_storage = 0  # Disable autoscaling to stay in free tier
  storage_type          = "gp2"

  # Single-AZ to stay in free tier
  multi_az = false

  # Authentication
  iam_database_authentication_enabled = true

  # Development settings - easier cleanup
  deletion_protection     = false
  skip_final_snapshot     = true
  backup_retention_period = 1

  # Disable monitoring (not available on t3.micro, and reduces costs)
  performance_insights_enabled = false
  monitoring_interval          = 0

  # Disable logging to reduce costs
  enabled_cloudwatch_logs_exports = []

  tags = {
    Team        = "platform"
    Environment = "dev"
  }
}
