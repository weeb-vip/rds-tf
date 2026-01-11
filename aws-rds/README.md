# AWS RDS PostgreSQL Module

Terraform module for creating an AWS RDS PostgreSQL instance with best practices.

## Features

- PostgreSQL RDS instance with configurable settings
- Automatic password generation stored in AWS Secrets Manager
- Security group with configurable access
- Enhanced monitoring with IAM role
- Performance Insights enabled by default
- Automatic storage autoscaling

## Usage

```hcl
module "rds" {
  source = "github.com/weeb-vip/rds-tf//aws-rds?ref=v1.0.0"

  project_name        = "my-project"
  environment         = "production"
  vpc_id              = module.vpc.vpc_id
  subnet_ids          = module.vpc.private_subnet_ids
  allowed_cidr_blocks = [module.vpc.vpc_cidr]

  db_name           = "mydb"
  db_username       = "admin"
  db_instance_class = "db.t3.small"
}
```

## Requirements

| Name | Version |
|------|---------|
| terraform | >= 1.0 |
| aws | >= 5.0 |
| random | >= 3.0 |

## Inputs

| Name | Description | Type | Default | Required |
|------|-------------|------|---------|:--------:|
| vpc_id | ID of the VPC where RDS will be deployed | `string` | n/a | yes |
| subnet_ids | List of subnet IDs for the DB subnet group | `list(string)` | n/a | yes |
| allowed_cidr_blocks | List of CIDR blocks allowed to access the RDS instance | `list(string)` | n/a | yes |
| project_name | Project name used for resource naming | `string` | n/a | yes |
| db_name | Name of the database to create | `string` | n/a | yes |
| environment | Environment name | `string` | `"production"` | no |
| identifier | RDS instance identifier | `string` | `""` | no |
| db_username | Master username for the database | `string` | `"admin"` | no |
| db_instance_class | Instance class for the RDS instance | `string` | `"db.t3.micro"` | no |
| db_engine_version | PostgreSQL engine version | `string` | `"15.4"` | no |
| db_allocated_storage | Allocated storage in GB | `number` | `20` | no |
| db_max_allocated_storage | Maximum allocated storage for autoscaling | `number` | `100` | no |
| storage_type | Storage type (gp2, gp3, io1) | `string` | `"gp3"` | no |
| multi_az | Enable Multi-AZ deployment | `bool` | `false` | no |
| deletion_protection | Enable deletion protection | `bool` | `true` | no |
| skip_final_snapshot | Skip final snapshot on destroy | `bool` | `false` | no |
| backup_retention_period | Days to retain backups | `number` | `7` | no |
| backup_window | Daily backup window (UTC) | `string` | `"03:00-04:00"` | no |
| maintenance_window | Weekly maintenance window (UTC) | `string` | `"Mon:04:00-Mon:05:00"` | no |
| performance_insights_enabled | Enable Performance Insights | `bool` | `true` | no |
| monitoring_interval | Enhanced monitoring interval (0 to disable) | `number` | `60` | no |
| tags | Additional tags to apply | `map(string)` | `{}` | no |

## Outputs

| Name | Description |
|------|-------------|
| db_instance_id | ID of the RDS instance |
| db_instance_arn | ARN of the RDS instance |
| db_instance_endpoint | Endpoint of the RDS instance |
| db_instance_address | Address of the RDS instance |
| db_instance_port | Port of the RDS instance |
| db_name | Name of the database |
| db_security_group_id | ID of the RDS security group |
| db_subnet_group_name | Name of the DB subnet group |
| db_secret_arn | ARN of the Secrets Manager secret |
| db_secret_name | Name of the Secrets Manager secret |
| monitoring_role_arn | ARN of the monitoring IAM role |
