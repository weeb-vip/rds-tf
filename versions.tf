terraform {
  required_version = ">= 1.0"

  backend "s3" {
    bucket         = "weeb-vip-terraform-state"
    key            = "rds-tf/terraform.tfstate"
    region         = "us-east-1"
    dynamodb_table = "weeb-vip-terraform-locks"
    encrypt        = true
  }

  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "~> 5.0"
    }
  }
}

provider "aws" {
  region = "us-east-1"
}

# Remote state for VPC
data "terraform_remote_state" "vpc" {
  backend = "s3"
  config = {
    bucket = "weeb-vip-terraform-state"
    key    = "vpc-tf/terraform.tfstate"
    region = "us-east-1"
  }
}
