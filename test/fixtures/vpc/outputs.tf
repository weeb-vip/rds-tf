output "vpc_id" {
  description = "ID of the test VPC"
  value       = aws_vpc.test.id
}

output "subnet_ids" {
  description = "IDs of the private subnets"
  value       = aws_subnet.private[*].id
}

output "vpc_cidr" {
  description = "CIDR block of the VPC"
  value       = aws_vpc.test.cidr_block
}

output "public_subnet_id" {
  description = "ID of the public subnet for EC2 test instances"
  value       = aws_subnet.public.id
}
