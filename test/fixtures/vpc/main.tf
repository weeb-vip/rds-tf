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

# Private subnets for Aurora (no direct internet access needed)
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

# Public subnet for EC2 test instance (needs internet for SSM agent)
resource "aws_subnet" "public" {
  vpc_id                  = aws_vpc.test.id
  cidr_block              = cidrsubnet(var.vpc_cidr, 8, 10)
  availability_zone       = data.aws_availability_zones.available.names[0]
  map_public_ip_on_launch = true

  tags = {
    Name        = "${var.name_prefix}-public"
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

# Route table for public subnet
resource "aws_route_table" "public" {
  vpc_id = aws_vpc.test.id

  route {
    cidr_block = "0.0.0.0/0"
    gateway_id = aws_internet_gateway.test.id
  }

  tags = {
    Name        = "${var.name_prefix}-public-rt"
    Environment = "test"
    ManagedBy   = "terratest"
  }
}

resource "aws_route_table_association" "public" {
  subnet_id      = aws_subnet.public.id
  route_table_id = aws_route_table.public.id
}
