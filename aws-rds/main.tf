# Security Group for Aurora
resource "aws_security_group" "rds" {
  #checkov:skip=CKV_AWS_23:Egress rule description is not required for default allow-all egress
  #checkov:skip=CKV_AWS_382:Allow all egress is intentional for RDS connectivity
  name        = "${var.project_name}-aurora-sg"
  description = "Security group for Aurora PostgreSQL cluster"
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
      Name        = "${var.project_name}-aurora-sg"
      Environment = var.environment
    },
    var.tags
  )
}

# DB Subnet Group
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

# Random password for Aurora
resource "random_password" "db_password" {
  length  = 32
  special = false
}

# Store password in Secrets Manager
resource "aws_secretsmanager_secret" "db_password" {
  #checkov:skip=CKV_AWS_149:Using default AWS managed key for Secrets Manager encryption
  name        = "${var.project_name}/aurora/master-password"
  description = "Master password for ${var.project_name} Aurora cluster"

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
    host     = aws_rds_cluster.main.endpoint
    port     = aws_rds_cluster.main.port
    dbname   = var.db_name
  })
}

# Aurora PostgreSQL Cluster
resource "aws_rds_cluster" "main" {
  #checkov:skip=CKV_AWS_313:Copy tags to snapshots is not critical for this module
  cluster_identifier = var.cluster_identifier != "" ? var.cluster_identifier : "${var.project_name}-cluster"
  engine             = "aurora-postgresql"
  engine_mode        = var.engine_mode
  engine_version     = var.db_engine_version
  database_name      = var.db_name
  master_username    = var.db_username
  master_password    = random_password.db_password.result

  db_subnet_group_name   = aws_db_subnet_group.main.name
  vpc_security_group_ids = [aws_security_group.rds.id]

  iam_database_authentication_enabled = var.iam_database_authentication_enabled

  storage_encrypted = true
  kms_key_id        = var.kms_key_id

  backup_retention_period = var.backup_retention_period
  preferred_backup_window = var.backup_window

  preferred_maintenance_window = var.maintenance_window

  deletion_protection       = var.deletion_protection
  skip_final_snapshot       = var.skip_final_snapshot
  final_snapshot_identifier = var.skip_final_snapshot ? null : "${var.project_name}-cluster-final-snapshot"

  enabled_cloudwatch_logs_exports = var.enabled_cloudwatch_logs_exports

  dynamic "serverlessv2_scaling_configuration" {
    for_each = var.engine_mode == "provisioned" && var.serverless_v2 ? [1] : []
    content {
      min_capacity = var.serverless_v2_min_capacity
      max_capacity = var.serverless_v2_max_capacity
    }
  }

  tags = merge(
    {
      Name        = var.cluster_identifier != "" ? var.cluster_identifier : "${var.project_name}-cluster"
      Environment = var.environment
    },
    var.tags
  )
}

# Aurora PostgreSQL Cluster Instances
resource "aws_rds_cluster_instance" "main" {
  #checkov:skip=CKV_AWS_354:Performance Insights KMS encryption is optional for this module
  #checkov:skip=CKV_AWS_226:Auto minor version upgrade is managed at cluster level for Aurora
  count = var.instance_count

  identifier         = "${var.project_name}-instance-${count.index + 1}"
  cluster_identifier = aws_rds_cluster.main.id
  instance_class     = var.serverless_v2 ? "db.serverless" : var.db_instance_class
  engine             = aws_rds_cluster.main.engine
  engine_version     = aws_rds_cluster.main.engine_version

  db_subnet_group_name = aws_db_subnet_group.main.name
  publicly_accessible  = false

  performance_insights_enabled = var.performance_insights_enabled
  monitoring_interval          = var.monitoring_interval
  monitoring_role_arn          = var.monitoring_interval > 0 ? aws_iam_role.rds_monitoring[0].arn : null

  tags = merge(
    {
      Name        = "${var.project_name}-instance-${count.index + 1}"
      Environment = var.environment
    },
    var.tags
  )
}

# IAM Role for Enhanced Monitoring
resource "aws_iam_role" "rds_monitoring" {
  count = var.monitoring_interval > 0 ? 1 : 0
  name  = "${var.project_name}-aurora-monitoring-role"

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
