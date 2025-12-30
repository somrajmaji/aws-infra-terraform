resource "aws_vpc" "terraform-cli" {
    cidr_block = var.vpc_cidr
    enable_dns_support = true
    enable_dns_hostnames = true


    tags = {
      Name = "terraform-cli-vpc"
    }    
}

resource "aws_internet_gateway" "terraform-cli-igw" {
    vpc_id = aws_vpc.terraform-cli.id

  tags = {
    Name = "terraform-cli-igw"
  }
}

resource "aws_subnet" "terraform-cli-public-subnet" {
  vpc_id     = aws_vpc.terraform-cli.id
  cidr_block = var.public_subnet
  map_public_ip_on_launch = true

  tags = {
    Name = "terraform-cli-public-subnet"
  }
}

resource "aws_route_table" "terraform-cli-route-table" {
  vpc_id = aws_vpc.terraform-cli.id

  route {
    cidr_block = "0.0.0.0/0"
    gateway_id = aws_internet_gateway.terraform-cli-igw.id
  }

    tags = {
    Name = "terraform-cli-route-table"
  }
}

resource "aws_route_table_association" "terraform-cli-association" {
  subnet_id      = aws_subnet.terraform-cli-public-subnet.id
  route_table_id = aws_route_table.terraform-cli-route-table.id
}

resource "aws_network_acl" "terraform-cli-nacl" {
  vpc_id = aws_vpc.terraform-cli.id 
  
  ingress {
    rule_no    = 100
    protocol   = "tcp"
    action     = "allow"
    cidr_block = "0.0.0.0/0"
    from_port  = 22
    to_port    = 22
  }

  egress {
    rule_no    = 100
    protocol   = "-1"
    action     = "allow"
    cidr_block = "0.0.0.0/0"
    from_port  = 0
    to_port    = 0
  }
  tags = {
    Name = "terraform-cli-nacl"
  }
}

resource "aws_network_acl_association" "terraform-cli-nacl-association" {
  network_acl_id = aws_network_acl.terraform-cli-nacl.id
  subnet_id      = aws_subnet.terraform-cli-public-subnet.id
}

resource "aws_security_group" "terraform-cli-sg" {
  name        = "terraform-cli-sg"
  description = "Allow  inbound traffic and all outbound traffic"
  vpc_id = aws_vpc.terraform-cli.id

  tags = {
    Name = "terraform-cli-sg"
  }
}

resource "aws_vpc_security_group_ingress_rule" "terraform-cli-sg-ingress" {
  security_group_id = aws_security_group.terraform-cli-sg.id
  cidr_ipv4         = "49.37.9.67/32"
  from_port         = 443
  ip_protocol       = "tcp"
  to_port           = 443
}

resource "aws_vpc_security_group_egress_rule" "terraform-cli-sg-egress" {
  security_group_id = aws_security_group.terraform-cli-sg.id
  cidr_ipv4         = "0.0.0.0/0"
  ip_protocol       = "-1" # semantically equivalent to all ports
}

resource "aws_iam_role" "terraform-cli-iam" {
  name = "terraform-cli-iam"

  assume_role_policy = jsonencode({
    Version = "2012-10-17"
    Statement = [{
      Effect = "Allow"
      Principal = {
        Service = "ec2.amazonaws.com"
      }
      Action = "sts:AssumeRole"
    }]
  })
}

resource "aws_iam_role_policy_attachment" "terraform-cli-s3_access" {
  role       = aws_iam_role.terraform-cli-iam.name
  policy_arn = "arn:aws:iam::aws:policy/AmazonS3ReadOnlyAccess"
}

resource "aws_iam_instance_profile" "terraform-cli-iam-instance" {
  role = aws_iam_role.terraform-cli-iam.name
}

resource "aws_s3_bucket" "terraform-cli-s3-bucket" {
  bucket = "terraform-cli-s3-bucket"

  tags = {
    Name = "terraform-cli-s3-bucket"
  }
}

resource "aws_ebs_volume" "teterraform-cli-ebs" {
  availability_zone = "ap-south-1a"
  size              = 10

  tags = {
    Name = "teterraform-cli-ebs"
  }
}

data "aws_ami" "amazon_linux" {
  most_recent = true

  filter {
    name   = "name"
    values = ["amzn2-ami-hvm-*-x86_64-gp2"]
  }
}


resource "aws_instance" "terraform-cli-ec2" {
  ami           = data.aws_ami.amazon_linux.id
  instance_type = var.instance_type
  subnet_id = aws_subnet.terraform-cli-public-subnet.id
  key_name = var.key_name
  vpc_security_group_ids = [aws_security_group.terraform-cli-sg.id]
  iam_instance_profile = aws_iam_instance_profile.terraform-cli-iam-instance.name

  tags = {
    Name = "terraform-cli-ec2"
  }
}

