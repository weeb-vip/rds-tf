# terraform-aws-aurora

Terraform module for deploying AWS Aurora PostgreSQL clusters.

## Module Usage

To use this module in another repository:

```hcl
module "aurora" {
  source = "github.com/weeb-vip/rds-tf//aws-rds?ref=v1.0.0"

  project_name        = "my-project"
  environment         = "production"
  vpc_id              = module.vpc.vpc_id
  subnet_ids          = module.vpc.private_subnet_ids
  allowed_cidr_blocks = [module.vpc.vpc_cidr]

  db_name           = "mydb"
  db_username       = "admin"
  db_instance_class = "db.r6g.large"
  instance_count    = 2  # 1 writer + 1 reader
}
```

### Serverless v2 Example

```hcl
module "aurora_serverless" {
  source = "github.com/weeb-vip/rds-tf//aws-rds?ref=v1.0.0"

  project_name        = "my-project"
  environment         = "production"
  vpc_id              = module.vpc.vpc_id
  subnet_ids          = module.vpc.private_subnet_ids
  allowed_cidr_blocks = [module.vpc.vpc_cidr]

  db_name      = "mydb"
  db_username  = "admin"

  serverless_v2              = true
  serverless_v2_min_capacity = 0.5
  serverless_v2_max_capacity = 16
}
```

## Features

- Aurora PostgreSQL cluster with configurable settings
- Serverless v2 support for auto-scaling
- IAM database authentication enabled by default
- Automatic password generation stored in AWS Secrets Manager
- Security group with configurable access
- Enhanced monitoring with IAM role (optional)
- Performance Insights enabled by default
- CloudWatch log exports
- Storage encryption enabled by default

## Module Documentation

See [aws-rds/README.md](aws-rds/README.md) for full module documentation including all inputs and outputs.

## Repository Structure

```
.
├── aws-rds/              # Reusable Aurora module
│   ├── main.tf
│   ├── variables.tf
│   ├── outputs.tf
│   ├── versions.tf
│   └── README.md
├── test/                 # Terratest tests
│   ├── main_test.go
│   ├── fixtures/
│   └── go.mod
├── main.tf               # Example usage
├── variables.tf          # Example variables
├── outputs.tf            # Example outputs
└── versions.tf           # Terraform configuration
```

## Development

### Prerequisites

- [Terraform](https://www.terraform.io/downloads.html) >= 1.0
- [pre-commit](https://pre-commit.com/) for running hooks
- [terraform-docs](https://terraform-docs.io/) for generating documentation
- [tflint](https://github.com/terraform-linters/tflint) for linting
- [checkov](https://www.checkov.io/) for security scanning

### Setup

```bash
# Install pre-commit hooks
pre-commit install

# Run pre-commit on all files
pre-commit run -a
```

### Running Tests

```bash
cd test

# Run validation tests only (no AWS resources created)
go test -v -run 'TestTerraform(Validate|Plan)' ./...

# Run full integration tests (creates real AWS resources)
go test -v -timeout 30m ./...

# Skip integration tests
SKIP_INTEGRATION_TESTS=1 go test -v ./...
```

## CI/CD

This repository uses GitHub Actions with OIDC authentication to AWS:

### Terraform Workflow
- Runs `terraform fmt -check`
- Runs `terraform validate`
- Comments validation status on PRs

### Terratest Workflow
- Creates real AWS resources in test account
- Tests Aurora cluster creation and connectivity
- Cleans up all resources after tests

<!-- BEGIN_TF_DOCS -->


## Requirements

| Name | Version |
|------|---------|
| <a name="requirement_terraform"></a> [terraform](#requirement\_terraform) | >= 1.0 |
| <a name="requirement_aws"></a> [aws](#requirement\_aws) | ~> 5.0 |
| <a name="requirement_random"></a> [random](#requirement\_random) | ~> 3.0 |

## Providers

No providers.

## Inputs

| Name | Description | Type | Default | Required |
|------|-------------|------|---------|:--------:|
| <a name="input_allowed_cidr_blocks"></a> [allowed\_cidr\_blocks](#input\_allowed\_cidr\_blocks) | List of CIDR blocks allowed to access the Aurora cluster | `list(string)` | n/a | yes |
| <a name="input_backup_retention_period"></a> [backup\_retention\_period](#input\_backup\_retention\_period) | Number of days to retain backups | `number` | `7` | no |
| <a name="input_backup_window"></a> [backup\_window](#input\_backup\_window) | Daily time range for automated backups (UTC) | `string` | `"03:00-04:00"` | no |
| <a name="input_cluster_identifier"></a> [cluster\_identifier](#input\_cluster\_identifier) | Aurora cluster identifier. If empty, defaults to project\_name-cluster | `string` | `""` | no |
| <a name="input_db_engine_version"></a> [db\_engine\_version](#input\_db\_engine\_version) | Aurora PostgreSQL engine version | `string` | `"16.4"` | no |
| <a name="input_db_instance_class"></a> [db\_instance\_class](#input\_db\_instance\_class) | Instance class for Aurora instances | `string` | `"db.r6g.large"` | no |
| <a name="input_db_name"></a> [db\_name](#input\_db\_name) | Name of the database to create | `string` | `"weebvip"` | no |
| <a name="input_db_username"></a> [db\_username](#input\_db\_username) | Master username for the database | `string` | `"admin"` | no |
| <a name="input_deletion_protection"></a> [deletion\_protection](#input\_deletion\_protection) | Enable deletion protection | `bool` | `true` | no |
| <a name="input_enabled_cloudwatch_logs_exports"></a> [enabled\_cloudwatch\_logs\_exports](#input\_enabled\_cloudwatch\_logs\_exports) | List of log types to export to CloudWatch | `list(string)` | <pre>[<br/>  "postgresql"<br/>]</pre> | no |
| <a name="input_engine_mode"></a> [engine\_mode](#input\_engine\_mode) | Engine mode for Aurora (provisioned or serverless) | `string` | `"provisioned"` | no |
| <a name="input_environment"></a> [environment](#input\_environment) | Environment name | `string` | `"production"` | no |
| <a name="input_iam_database_authentication_enabled"></a> [iam\_database\_authentication\_enabled](#input\_iam\_database\_authentication\_enabled) | Enable IAM database authentication | `bool` | `true` | no |
| <a name="input_instance_count"></a> [instance\_count](#input\_instance\_count) | Number of Aurora instances to create | `number` | `1` | no |
| <a name="input_kms_key_id"></a> [kms\_key\_id](#input\_kms\_key\_id) | KMS key ID for encryption | `string` | `null` | no |
| <a name="input_maintenance_window"></a> [maintenance\_window](#input\_maintenance\_window) | Weekly time range for maintenance (UTC) | `string` | `"Mon:04:00-Mon:05:00"` | no |
| <a name="input_monitoring_interval"></a> [monitoring\_interval](#input\_monitoring\_interval) | Enhanced monitoring interval in seconds (0 to disable) | `number` | `60` | no |
| <a name="input_performance_insights_enabled"></a> [performance\_insights\_enabled](#input\_performance\_insights\_enabled) | Enable Performance Insights | `bool` | `true` | no |
| <a name="input_project_name"></a> [project\_name](#input\_project\_name) | Project name used for resource naming | `string` | `"weeb-vip"` | no |
| <a name="input_serverless_v2"></a> [serverless\_v2](#input\_serverless\_v2) | Enable Aurora Serverless v2 | `bool` | `false` | no |
| <a name="input_serverless_v2_max_capacity"></a> [serverless\_v2\_max\_capacity](#input\_serverless\_v2\_max\_capacity) | Maximum capacity for Serverless v2 | `number` | `16` | no |
| <a name="input_serverless_v2_min_capacity"></a> [serverless\_v2\_min\_capacity](#input\_serverless\_v2\_min\_capacity) | Minimum capacity for Serverless v2 | `number` | `0.5` | no |
| <a name="input_skip_final_snapshot"></a> [skip\_final\_snapshot](#input\_skip\_final\_snapshot) | Skip final snapshot when destroying | `bool` | `false` | no |
| <a name="input_subnet_ids"></a> [subnet\_ids](#input\_subnet\_ids) | List of subnet IDs for the DB subnet group | `list(string)` | n/a | yes |
| <a name="input_tags"></a> [tags](#input\_tags) | Additional tags to apply to all resources | `map(string)` | `{}` | no |
| <a name="input_vpc_id"></a> [vpc\_id](#input\_vpc\_id) | ID of the VPC where Aurora will be deployed | `string` | n/a | yes |

## Outputs

| Name | Description |
|------|-------------|
| <a name="output_cluster_arn"></a> [cluster\_arn](#output\_cluster\_arn) | ARN of the Aurora cluster |
| <a name="output_cluster_endpoint"></a> [cluster\_endpoint](#output\_cluster\_endpoint) | Writer endpoint for the Aurora cluster |
| <a name="output_cluster_id"></a> [cluster\_id](#output\_cluster\_id) | ID of the Aurora cluster |
| <a name="output_cluster_identifier"></a> [cluster\_identifier](#output\_cluster\_identifier) | Identifier of the Aurora cluster |
| <a name="output_cluster_port"></a> [cluster\_port](#output\_cluster\_port) | Port of the Aurora cluster |
| <a name="output_cluster_reader_endpoint"></a> [cluster\_reader\_endpoint](#output\_cluster\_reader\_endpoint) | Reader endpoint for the Aurora cluster |
| <a name="output_cluster_resource_id"></a> [cluster\_resource\_id](#output\_cluster\_resource\_id) | Resource ID of the Aurora cluster (used for IAM auth policies) |
| <a name="output_db_name"></a> [db\_name](#output\_db\_name) | Name of the database |
| <a name="output_db_secret_arn"></a> [db\_secret\_arn](#output\_db\_secret\_arn) | ARN of the Secrets Manager secret containing DB credentials |
| <a name="output_db_secret_name"></a> [db\_secret\_name](#output\_db\_secret\_name) | Name of the Secrets Manager secret containing DB credentials |
| <a name="output_db_subnet_group_name"></a> [db\_subnet\_group\_name](#output\_db\_subnet\_group\_name) | Name of the DB subnet group |
| <a name="output_instance_endpoints"></a> [instance\_endpoints](#output\_instance\_endpoints) | Endpoints of the Aurora instances |
| <a name="output_instance_ids"></a> [instance\_ids](#output\_instance\_ids) | IDs of the Aurora instances |
| <a name="output_monitoring_role_arn"></a> [monitoring\_role\_arn](#output\_monitoring\_role\_arn) | ARN of the IAM role for enhanced monitoring |
| <a name="output_security_group_id"></a> [security\_group\_id](#output\_security\_group\_id) | ID of the Aurora security group |

## Resources

No resources.
<!-- END_TF_DOCS -->
