# terraform-aws-rds

Terraform module for deploying AWS RDS PostgreSQL instances.

## Module Usage

To use this module in another repository:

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

## Features

- PostgreSQL RDS instance with configurable settings
- Automatic password generation stored in AWS Secrets Manager
- Security group with configurable access
- Enhanced monitoring with IAM role
- Performance Insights enabled by default
- Automatic storage autoscaling

## Module Documentation

See [aws-rds/README.md](aws-rds/README.md) for full module documentation including all inputs and outputs.

## Repository Structure

```
.
├── aws-rds/              # Reusable RDS module
│   ├── main.tf
│   ├── variables.tf
│   ├── outputs.tf
│   ├── versions.tf
│   └── README.md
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

### Setup

```bash
# Install pre-commit hooks
pre-commit install

# Run pre-commit on all files
pre-commit run -a
```

## CI/CD

This repository uses GitHub Actions with OIDC authentication to AWS. The workflow:

1. Runs `terraform fmt` check
2. Runs `terraform init`
3. Runs `terraform validate`
4. On PRs: runs `terraform plan` and comments on the PR
5. On merge to main: runs `terraform apply`
