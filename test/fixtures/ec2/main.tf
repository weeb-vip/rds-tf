# EC2 instance for testing Aurora connectivity

data "aws_ami" "amazon_linux" {
  most_recent = true
  owners      = ["amazon"]

  filter {
    name   = "name"
    values = ["al2023-ami-*-x86_64"]
  }

  filter {
    name   = "virtualization-type"
    values = ["hvm"]
  }
}

# Security group for EC2
resource "aws_security_group" "test_ec2" {
  #checkov:skip=CKV_AWS_23:Test fixture - egress rule description not required
  #checkov:skip=CKV_AWS_382:Test fixture - allow all egress is acceptable for testing
  name        = "${var.name_prefix}-ec2-sg"
  description = "Security group for test EC2 instance"
  vpc_id      = var.vpc_id

  egress {
    from_port   = 0
    to_port     = 0
    protocol    = "-1"
    cidr_blocks = ["0.0.0.0/0"]
  }

  tags = {
    Name        = "${var.name_prefix}-ec2-sg"
    Environment = "test"
    ManagedBy   = "terratest"
  }
}

# IAM role for EC2 with RDS IAM auth and SSM access
resource "aws_iam_role" "test_ec2" {
  name = "${var.name_prefix}-ec2-role"

  assume_role_policy = jsonencode({
    Version = "2012-10-17"
    Statement = [
      {
        Action = "sts:AssumeRole"
        Effect = "Allow"
        Principal = {
          Service = "ec2.amazonaws.com"
        }
      }
    ]
  })

  tags = {
    Environment = "test"
    ManagedBy   = "terratest"
  }
}

# Policy for RDS IAM authentication
resource "aws_iam_role_policy" "rds_connect" {
  name = "${var.name_prefix}-rds-connect"
  role = aws_iam_role.test_ec2.id

  policy = jsonencode({
    Version = "2012-10-17"
    Statement = [
      {
        Effect = "Allow"
        Action = [
          "rds-db:connect"
        ]
        Resource = "arn:aws:rds-db:${data.aws_region.current.name}:${data.aws_caller_identity.current.account_id}:dbuser:${var.cluster_resource_id}/${var.db_username}"
      }
    ]
  })
}

# Attach SSM managed policy for Session Manager access
resource "aws_iam_role_policy_attachment" "ssm" {
  role       = aws_iam_role.test_ec2.name
  policy_arn = "arn:aws:iam::aws:policy/AmazonSSMManagedInstanceCore"
}

# Instance profile
resource "aws_iam_instance_profile" "test_ec2" {
  name = "${var.name_prefix}-ec2-profile"
  role = aws_iam_role.test_ec2.name
}

# EC2 instance
resource "aws_instance" "test" {
  #checkov:skip=CKV_AWS_79:Test fixture - IMDSv1 is acceptable for short-lived test instances
  #checkov:skip=CKV_AWS_126:Test fixture - detailed monitoring not required for testing
  #checkov:skip=CKV_AWS_135:Test fixture - EBS optimization not required for t3.micro test instances
  #checkov:skip=CKV_AWS_8:Test fixture - EBS encryption not required for ephemeral test instances
  ami                         = data.aws_ami.amazon_linux.id
  instance_type               = "t3.micro"
  subnet_id                   = var.subnet_id
  vpc_security_group_ids      = [aws_security_group.test_ec2.id]
  iam_instance_profile        = aws_iam_instance_profile.test_ec2.name
  associate_public_ip_address = true

  user_data = <<-EOF
    #!/bin/bash
    set -e

    # Install PostgreSQL client
    dnf install -y postgresql15

    # Signal that instance is ready
    touch /tmp/instance-ready
  EOF

  tags = {
    Name        = "${var.name_prefix}-test-instance"
    Environment = "test"
    ManagedBy   = "terratest"
  }

  # Wait for instance to be ready
  provisioner "local-exec" {
    command = <<-EOT
      aws ec2 wait instance-status-ok --instance-ids ${self.id} --region ${data.aws_region.current.name}
    EOT
  }
}

data "aws_region" "current" {}
data "aws_caller_identity" "current" {}
