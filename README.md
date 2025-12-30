AWS Infrastructure with Terraform

This repository contains Terraform code to provision a production-style AWS infrastructure using Infrastructure as Code (IaC).
It follows industry best practices used in top IT and product companies.

The setup is designed to stay within AWS Free Tier while still demonstrating real-world architecture.

VPC
 ├─ Public Subnet
 │   ├─ Network ACL (stateless firewall)
 │   └─ Route Table → Internet Gateway
 ├─ Security Group (stateful firewall)
 ├─ EC2 Instance
 │   ├─ Root EBS
 │   ├─ Additional EBS (/data)
 │   └─ IAM Role → S3 access
 └─ S3 Bucket (secure, external storage)

Technologies Used

Terraform (IaC)

AWS

VPC, Subnet, IGW, Route Tables

NACL & Security Groups

EC2 (Free Tier eligible)

EBS volumes

IAM Role & Instance Profile

S3 Bucket

Terratest (Go) for infrastructure testing

Git & GitHub for version control

Repository Structure
aws-infra-terraform/
├── main.tf              # Core infrastructure resources
├── variables.tf         # Input variables
├── outputs.tf           # Useful outputs
├── provider.tf          # AWS provider configuration
├── iam.tf               # IAM role & policies
├── s3.tf                # S3 bucket configuration
├── security.tf          # SG and NACL rules
├── tests/
│   └── infra_test.go    # Terratest test cases
├── .gitignore           # Terraform & sensitive file ignores
└── README.md

Prerequisites

AWS account (Free Tier)

Terraform >= 1.x

AWS CLI configured (aws configure)

Go installed (for Terratest)

Git

🔑 AWS Authentication

Terraform uses AWS credentials from:

~/.aws/credentials

OR environment variables

OR IAM role (recommended on EC2)

No credentials are hardcoded in this repo.

⚙️ Variables
Variable	Description
vpc_cidr	CIDR block for VPC
public_subnet	CIDR for public subnet
instance_type	EC2 instance type (Free Tier eligible)
my_ip	Your public IP for SSH/HTTPS access
key_name	Existing EC2 key pair name
▶️ How to Use
1️⃣ Initialize Terraform
terraform init

2️⃣ Review the execution plan
terraform plan

3️⃣ Apply infrastructure
terraform apply

4️⃣ Destroy when done
terraform destroy

🧪 Testing with Terratest

Tests validate:

VPC and subnet creation

Routing & Internet Gateway

Security Group rules

EC2 configuration

IAM role attachment

Outputs correctness

Run tests:

cd tests
go test -v


Tests are plan-based, so no AWS resources are created unless explicitly applied.

🔒 Security & Best Practices

.terraform/ is ignored (never committed)

State files are not committed

.pem and sensitive files excluded

IAM access scoped to least privilege

Modular, readable Terraform structure

💰 Cost Awareness

All resources are selected to remain within AWS Free Tier:

EC2: t2.micro / t3.micro

EBS: within free limits

S3: minimal usage

⚠️ Always monitor AWS Billing Dashboard.

📌 Future Enhancements

Remote Terraform state (S3 + DynamoDB)

CI/CD with GitHub Actions

Multi-environment setup (dev/prod)

ALB + Auto Scaling

Private subnet + NAT Gateway

👤 Author

Somraj Maji
Infrastructure | Cloud | Terraform | AWS

