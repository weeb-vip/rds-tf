# VPC and subnet prerequisites for RDS module testing

data "aws_availability_zones" "available" {
  state = "available"
}

resource "aws_vpc" "test" {
  cidr_block           = var.vpc_cidr
  enable_dns_hostnames = true
  enable_dns_support   = true

  tags = {
    Name        = "${var.name_prefix}-vpc"
    Environment = "test"
    ManagedBy   = "terratest"
  }
}

resource "aws_subnet" "private" {
  count = 2

  vpc_id            = aws_vpc.test.id
  cidr_block        = cidrsubnet(var.vpc_cidr, 8, count.index)
  availability_zone = data.aws_availability_zones.available.names[count.index]

  tags = {
    Name        = "${var.name_prefix}-private-${count.index + 1}"
    Environment = "test"
    ManagedBy   = "terratest"
  }
}

resource "aws_internet_gateway" "test" {
  vpc_id = aws_vpc.test.id

  tags = {
    Name        = "${var.name_prefix}-igw"
    Environment = "test"
    ManagedBy   = "terratest"
  }
}
