# Terraform AWS Infrastructure Tests

This directory contains unit tests for the AWS infrastructure defined in the parent Terraform configuration.

## Test Coverage

The tests validate the following infrastructure components:

1. **VPC Creation** - Verifies VPC is created with correct CIDR block and DNS settings
2. **Public Subnet** - Validates subnet creation within VPC with specified CIDR block
3. **Internet Gateway & Route Table** - Confirms IGW attachment and internet traffic routing
4. **Security Group HTTPS Ingress** - Checks HTTPS (port 443) ingress rule from specified IP
5. **EC2 Instance Configuration** - Validates instance type, subnet placement, and security group association

## Prerequisites

- Go 1.21 or later
- Terraform installed
- AWS credentials configured (for integration tests)

## Installation

1. Install Go dependencies:
```bash
cd test
go mod download
```

## Running Tests

### Run All Tests
```bash
cd test
go test -v -timeout 30m
```

### Run Individual Tests
```bash
# Test VPC creation
go test -v -run TestVPCCreation -timeout 10m

# Test public subnet
go test -v -run TestPublicSubnetCreation -timeout 10m

# Test internet gateway and route table
go test -v -run TestInternetGatewayAndRouteTable -timeout 10m

# Test security group HTTPS ingress
go test -v -run TestSecurityGroupHTTPSIngress -timeout 10m

# Test EC2 instance configuration
go test -v -run TestEC2InstanceConfiguration -timeout 10m

# Run full integration test
go test -v -run TestFullInfrastructureIntegration -timeout 15m
```

### Run Tests in Parallel
```bash
go test -v -parallel 4 -timeout 30m
```

## Test Structure

The tests use [Terratest](https://terratest.gruntwork.io/), a Go testing library for infrastructure code. Each test:

1. Initializes Terraform with test variables
2. Generates a Terraform plan
3. Validates the plan output against expected values
4. Automatically cleans up (via `defer terraform.Destroy`)

## Notes

- Tests are designed to run in parallel using `t.Parallel()`
- Each test uses plan validation (no actual resources are created)
- The `TestFullInfrastructureIntegration` test validates the entire infrastructure setup
- Adjust timeouts based on your network speed and AWS region

## Environment Variables

If you want to run actual apply/destroy tests (not just plan validation), ensure:
```bash
export AWS_ACCESS_KEY_ID=your_access_key
export AWS_SECRET_ACCESS_KEY=your_secret_key
export AWS_DEFAULT_REGION=ap-south-1
```

## Troubleshooting

- **Timeout errors**: Increase the `-timeout` value
- **Module download issues**: Run `go mod tidy` in the test directory
- **AWS credential errors**: Verify your AWS credentials are properly configured
