output "instance_id" {
  description = "ID of the EC2 instance"
  value       = aws_instance.test.id
}

output "instance_private_ip" {
  description = "Private IP of the EC2 instance"
  value       = aws_instance.test.private_ip
}

output "security_group_id" {
  description = "Security group ID of the EC2 instance"
  value       = aws_security_group.test_ec2.id
}

output "iam_role_arn" {
  description = "ARN of the EC2 IAM role"
  value       = aws_iam_role.test_ec2.arn
}
