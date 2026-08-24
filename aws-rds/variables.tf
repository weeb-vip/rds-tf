# Required Variables

variable "vpc_id" {
  description = "ID of the VPC where RDS will be deployed"
  type        = string
}

variable "subnet_ids" {
  description = "List of subnet IDs for the DB subnet group"
  type        = list(string)
}

variable "publicly_accessible" {
  description = <<-EOT
    Give the instance a public endpoint.

    Off by default, and it should stay off wherever the client can reach the VPC
    privately. It exists for the case where the client cannot: a cluster running
    outside AWS with no VPN or Direct Connect has no route to a private subnet,
    and the instance is simply unreachable.

    Turning this on makes allowed_cidr_blocks the only thing standing between the
    database and the internet, so it must be a real allow-list -- never
    0.0.0.0/0 -- and the subnet_ids must be public ones, since a public endpoint
    needs a route to an internet gateway to be reachable.
  EOT
  type        = bool
  default     = false
}

variable "force_ssl" {
  description = <<-EOT
    Reject connections that are not using TLS.

    Postgres on RDS accepts plaintext connections by default. That is a
    reasonable default inside a VPC and an unreasonable one on a public
    endpoint, so this defaults to on.
  EOT
  type        = bool
  default     = true
}

variable "allowed_cidr_blocks" {
  description = "List of CIDR blocks allowed to access the RDS instance"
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

variable "db_identifier" {
  description = "RDS instance identifier. If empty, defaults to project_name-db"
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
  description = "Instance class for RDS instance (use db.t3.micro for free tier)"
  type        = string
  default     = "db.t3.micro"
}

variable "db_engine_version" {
  description = "PostgreSQL engine version"
  type        = string
  default     = "16.4"
}

# Storage Configuration

variable "allocated_storage" {
  description = "Allocated storage in GB (20 GB is free tier eligible)"
  type        = number
  default     = 20
}

variable "max_allocated_storage" {
  description = "Maximum storage in GB for autoscaling (0 to disable)"
  type        = number
  default     = 0
}

variable "storage_type" {
  description = "Storage type (gp2, gp3, io1, io2)"
  type        = string
  default     = "gp2"
}

# High Availability

variable "multi_az" {
  description = "Enable Multi-AZ deployment for high availability"
  type        = bool
  default     = false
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

# Backup and Maintenance

variable "deletion_protection" {
  description = "Enable deletion protection"
  type        = bool
  default     = true
}

variable "skip_final_snapshot" {
  description = "Skip final snapshot when destroying the instance"
  type        = bool
  default     = false
}

variable "backup_retention_period" {
  description = "Number of days to retain backups (0 to disable)"
  type        = number
  default     = 7
}

variable "backup_window" {
  description = "Daily time range for automated backups (UTC)"
  type        = string
  default     = "03:00-04:00"
}

variable "apply_immediately" {
  description = <<-EOT
    Whether modifications take effect at once instead of waiting for the next
    maintenance window.

    Left false by default because that is the safe direction: several changes
    here interrupt the database, and a resize landing the moment someone runs
    apply is rarely what was intended. With it false, RDS records the change as
    a pending modification and the instance keeps running as it was, which is
    why an applied plan can leave the console still showing the old value.

    Set it true when the change is the point and waiting is the problem -- a
    resize away from an instance that is already failing. Know which kind of
    change it is first. Storage type and allocated storage apply online with no
    interruption; an instance class change restarts the database, and with
    multi_az false there is no standby to fail over to, so that restart is
    downtime.
  EOT
  type        = bool
  default     = false
}

variable "maintenance_window" {
  description = "Weekly time range for maintenance (UTC)"
  type        = string
  default     = "Mon:04:00-Mon:05:00"
}

variable "allow_major_version_upgrade" {
  description = <<-EOT
    Whether a change to db_engine_version may cross a major version.

    RDS refuses a major upgrade unless this is set, and the refusal comes from
    the API at apply time rather than from the plan -- so without it a version
    bump looks fine right up until it fails.

    Left false by default because a major upgrade is not a routine change. It
    runs pg_upgrade in place, which means real downtime rather than the seconds
    a restart costs, and it is not reversible: the way back is a restore from
    the snapshot RDS takes beforehand, not a second version change.

    The parameter group follows automatically -- family is derived from the
    major in db_engine_version -- so this variable and the version are the only
    two things a caller needs to change.
  EOT
  type        = bool
  default     = false
}

variable "auto_minor_version_upgrade" {
  description = "Enable automatic minor version upgrades"
  type        = bool
  default     = true
}

# Logging

variable "enabled_cloudwatch_logs_exports" {
  description = "List of log types to export to CloudWatch (postgresql, upgrade)"
  type        = list(string)
  default     = ["postgresql"]
}

# Monitoring

variable "performance_insights_enabled" {
  description = <<-EOT
    Enable Performance Insights.

    The note this description used to carry -- that it is unavailable on micro
    instance classes -- is not true, at least not any more. The API is the
    authority and says otherwise:

      aws rds describe-orderable-db-instance-options --engine postgres \
        --query 'OrderableDBInstanceOptions[?DBInstanceClass==`db.t4g.micro`].SupportsPerformanceInsights'
      True

    Worth checking for the class in question rather than trusting either the old
    note or this one, since support has evidently changed once already.
  EOT
  type        = bool
  default     = false
}

variable "performance_insights_retention_period" {
  description = <<-EOT
    Days of Performance Insights history to keep. 7 is free; anything longer is
    billed per vCPU-month.

    Exposed because it is the entire cost of the feature. Enabling Performance
    Insights costs nothing at 7 days, so the flag above is safe to turn on
    without thought -- but the retention period is not, and leaving it implicit
    means the only way to find out is the bill.

    Valid values are 7, 731 (two years), or any multiple of 31 up to 731.
  EOT
  type        = number
  default     = 7
}

variable "monitoring_interval" {
  description = "Enhanced monitoring interval in seconds (0 to disable)"
  type        = number
  default     = 0
}

# Tags

variable "tags" {
  description = "Additional tags to apply to all resources"
  type        = map(string)
  default     = {}
}
