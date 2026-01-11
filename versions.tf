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
    random = {
      source  = "hashicorp/random"
      version = "~> 3.0"
    }
  }
}

provider "aws" {
  region = "us-east-1"
}
