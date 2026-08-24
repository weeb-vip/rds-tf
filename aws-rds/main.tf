# Security Group for RDS
resource "aws_security_group" "rds" {
  #checkov:skip=CKV_AWS_23:Egress rule description is not required for default allow-all egress
  #checkov:skip=CKV_AWS_382:Allow all egress is intentional for RDS connectivity
  name        = "${var.project_name}-rds-sg"
  description = "Security group for RDS PostgreSQL instance"
  vpc_id      = var.vpc_id

  ingress {
    description = "PostgreSQL access"
    from_port   = 5432
    to_port     = 5432
    protocol    = "tcp"
    cidr_blocks = var.allowed_cidr_blocks
  }

  egress {
    from_port   = 0
    to_port     = 0
    protocol    = "-1"
    cidr_blocks = ["0.0.0.0/0"]
  }

  tags = merge(
    {
      Name        = "${var.project_name}-rds-sg"
      Environment = var.environment
    },
    var.tags
  )
}

# DB Subnet Group
# Postgres on RDS accepts plaintext connections unless told otherwise. Inside a
# VPC that is a defensible default; on a public endpoint it is not, and this
# module can now create one. Setting it here rather than at the call site means
# a caller cannot enable public access and forget the other half.
resource "aws_db_parameter_group" "main" {
  name_prefix = "${var.project_name}-pg-"
  family      = "postgres${split(".", var.db_engine_version)[0]}"
  description = "Parameter group for ${var.project_name}"

  dynamic "parameter" {
    for_each = var.force_ssl ? [1] : []
    content {
      name  = "rds.force_ssl"
      value = "1"
    }
  }

  lifecycle {
    create_before_destroy = true
  }

  tags = merge(
    {
      Name        = "${var.project_name}-pg"
      Environment = var.environment
    },
    var.tags
  )
}

resource "aws_db_subnet_group" "main" {
  name        = "${var.project_name}-db-subnet-group"
  description = "Database subnet group for ${var.project_name}"
  subnet_ids  = var.subnet_ids

  tags = merge(
    {
      Name        = "${var.project_name}-db-subnet-group"
      Environment = var.environment
    },
    var.tags
  )
}

# Random password for RDS
resource "random_password" "db_password" {
  length  = 32
  special = false
}

# Store password in Secrets Manager
resource "aws_secretsmanager_secret" "db_password" {
  #checkov:skip=CKV_AWS_149:Using default AWS managed key for Secrets Manager encryption
  name        = "${var.project_name}/rds/master-password"
  description = "Master password for ${var.project_name} RDS instance"

  tags = merge(
    {
      Environment = var.environment
    },
    var.tags
  )
}

resource "aws_secretsmanager_secret_version" "db_password" {
  secret_id = aws_secretsmanager_secret.db_password.id
  secret_string = jsonencode({
    username = var.db_username
    password = random_password.db_password.result
    host     = aws_db_instance.main.address
    port     = aws_db_instance.main.port
    dbname   = var.db_name
  })
}

# RDS PostgreSQL Instance
resource "aws_db_instance" "main" {
  #checkov:skip=CKV_AWS_354:Performance Insights KMS encryption is optional for this module
  #checkov:skip=CKV_AWS_226:Auto minor version upgrade is configurable
  #checkov:skip=CKV_AWS_161:IAM auth is configurable via variable
  #checkov:skip=CKV_AWS_157:Multi-AZ is configurable via variable
  #checkov:skip=CKV_AWS_118:Enhanced monitoring is configurable via variable
  identifier = var.db_identifier != "" ? var.db_identifier : "${var.project_name}-db"

  engine         = "postgres"
  engine_version = var.db_engine_version
  instance_class = var.db_instance_class

  allocated_storage     = var.allocated_storage
  max_allocated_storage = var.max_allocated_storage
  storage_type          = var.storage_type
  storage_encrypted     = true
  kms_key_id            = var.kms_key_id

  db_name  = var.db_name
  username = var.db_username
  password = random_password.db_password.result
  port     = 5432

  db_subnet_group_name   = aws_db_subnet_group.main.name
  parameter_group_name   = aws_db_parameter_group.main.name
  vpc_security_group_ids = [aws_security_group.rds.id]
  publicly_accessible    = var.publicly_accessible

  multi_az = var.multi_az

  iam_database_authentication_enabled = var.iam_database_authentication_enabled

  backup_retention_period   = var.backup_retention_period
  backup_window             = var.backup_window
  maintenance_window        = var.maintenance_window
  copy_tags_to_snapshot     = true
  delete_automated_backups  = true
  final_snapshot_identifier = var.skip_final_snapshot ? null : "${var.project_name}-db-final-snapshot"
  skip_final_snapshot       = var.skip_final_snapshot
  deletion_protection       = var.deletion_protection

  auto_minor_version_upgrade  = var.auto_minor_version_upgrade
  allow_major_version_upgrade = var.allow_major_version_upgrade

  apply_immediately = var.apply_immediately

  performance_insights_enabled = var.performance_insights_enabled
  # Only meaningful when the feature is on, and 7 days is the free tier.
  performance_insights_retention_period = var.performance_insights_enabled ? var.performance_insights_retention_period : null
  monitoring_interval                   = var.monitoring_interval
  monitoring_role_arn                   = var.monitoring_interval > 0 ? aws_iam_role.rds_monitoring[0].arn : null

  enabled_cloudwatch_logs_exports = var.enabled_cloudwatch_logs_exports

  tags = merge(
    {
      Name        = var.db_identifier != "" ? var.db_identifier : "${var.project_name}-db"
      Environment = var.environment
    },
    var.tags
  )
}

# IAM Role for Enhanced Monitoring
resource "aws_iam_role" "rds_monitoring" {
  count = var.monitoring_interval > 0 ? 1 : 0
  name  = "${var.project_name}-rds-monitoring-role"

  assume_role_policy = jsonencode({
    Version = "2012-10-17"
    Statement = [
      {
        Action = "sts:AssumeRole"
        Effect = "Allow"
        Principal = {
          Service = "monitoring.rds.amazonaws.com"
        }
      }
    ]
  })

  tags = merge(
    {
      Environment = var.environment
    },
    var.tags
  )
}

resource "aws_iam_role_policy_attachment" "rds_monitoring" {
  count      = var.monitoring_interval > 0 ? 1 : 0
  role       = aws_iam_role.rds_monitoring[0].name
  policy_arn = "arn:aws:iam::aws:policy/service-role/AmazonRDSEnhancedMonitoringRole"
}
