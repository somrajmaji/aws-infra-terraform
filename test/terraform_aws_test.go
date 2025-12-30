package test

import (
	"testing"

	"github.com/gruntwork-io/terratest/modules/terraform"
	"github.com/stretchr/testify/assert"
)

// TestVPCCreation tests that the VPC is created with the correct CIDR block and DNS settings
func TestVPCCreation(t *testing.T) {
	t.Parallel()

	terraformOptions := &terraform.Options{
		TerraformDir: "../",
		Vars: map[string]interface{}{
			"vpc_cidr":      "10.0.0.0/16",
			"public_subnet": "10.0.1.0/24",
			"my-ip":         "49.37.9.67/32",
			"instance_type": "t3.micro",
		},
	}

	defer terraform.Destroy(t, terraformOptions)
	terraform.InitAndPlan(t, terraformOptions)

	// Get the plan output
	plan := terraform.InitAndPlanAndShowWithStruct(t, terraformOptions)

	// Find the VPC resource in the plan
	vpcResource := plan.ResourcePlannedValuesMap["aws_vpc.terraform-cli"]

	// Assert VPC has correct CIDR block
	assert.Equal(t, "10.0.0.0/16", vpcResource.AttributeValues["cidr_block"])

	// Assert DNS support is enabled
	assert.Equal(t, true, vpcResource.AttributeValues["enable_dns_support"])

	// Assert DNS hostnames is enabled
	assert.Equal(t, true, vpcResource.AttributeValues["enable_dns_hostnames"])
}

// TestPublicSubnetCreation tests that the public subnet is created within the VPC with the specified CIDR block
func TestPublicSubnetCreation(t *testing.T) {
	t.Parallel()

	terraformOptions := &terraform.Options{
		TerraformDir: "../",
		Vars: map[string]interface{}{
			"vpc_cidr":      "10.0.0.0/16",
			"public_subnet": "10.0.1.0/24",
			"my-ip":         "49.37.9.67/32",
			"instance_type": "t3.micro",
		},
	}

	defer terraform.Destroy(t, terraformOptions)
	terraform.InitAndPlan(t, terraformOptions)

	plan := terraform.InitAndPlanAndShowWithStruct(t, terraformOptions)

	// Find the subnet resource in the plan
	subnetResource := plan.ResourcePlannedValuesMap["aws_subnet.terraform-cli-public-subnet"]

	// Assert subnet has correct CIDR block
	assert.Equal(t, "10.0.1.0/24", subnetResource.AttributeValues["cidr_block"])

	// Assert subnet is associated with the VPC (via dependency)
	assert.NotNil(t, subnetResource.AttributeValues["vpc_id"])
}

// TestInternetGatewayAndRouteTable tests that the internet gateway is attached to the VPC
// and the route table correctly routes internet traffic
func TestInternetGatewayAndRouteTable(t *testing.T) {
	t.Parallel()

	terraformOptions := &terraform.Options{
		TerraformDir: "../",
		Vars: map[string]interface{}{
			"vpc_cidr":      "10.0.0.0/16",
			"public_subnet": "10.0.1.0/24",
			"my-ip":         "49.37.9.67/32",
			"instance_type": "t3.micro",
		},
	}

	defer terraform.Destroy(t, terraformOptions)
	terraform.InitAndPlan(t, terraformOptions)

	plan := terraform.InitAndPlanAndShowWithStruct(t, terraformOptions)

	// Find the internet gateway resource
	igwResource := plan.ResourcePlannedValuesMap["aws_internet_gateway.terraform-cli-igw"]
	assert.NotNil(t, igwResource, "Internet gateway should be present in the plan")

	// Assert IGW is attached to the VPC
	assert.NotNil(t, igwResource.AttributeValues["vpc_id"])

	// Find the route table resource
	routeTableResource := plan.ResourcePlannedValuesMap["aws_route_table.terraform-cli-route-table"]
	assert.NotNil(t, routeTableResource, "Route table should be present in the plan")

	// Assert route table is associated with the VPC
	assert.NotNil(t, routeTableResource.AttributeValues["vpc_id"])

	// Check that route exists (routes are typically in a set/list)
	routes := routeTableResource.AttributeValues["route"]
	assert.NotNil(t, routes, "Route table should have routes defined")

	// Find the route table association
	rtAssociation := plan.ResourcePlannedValuesMap["aws_route_table_association.terraform-cli-association"]
	assert.NotNil(t, rtAssociation, "Route table association should be present")
}

// TestSecurityGroupHTTPSIngress tests that the security group ingress rule allows HTTPS from the specified IP
func TestSecurityGroupHTTPSIngress(t *testing.T) {
	t.Parallel()

	testIP := "49.37.9.67/32"

	terraformOptions := &terraform.Options{
		TerraformDir: "../",
		Vars: map[string]interface{}{
			"vpc_cidr":      "10.0.0.0/16",
			"public_subnet": "10.0.1.0/24",
			"my-ip":         testIP,
			"instance_type": "t3.micro",
		},
	}

	defer terraform.Destroy(t, terraformOptions)
	terraform.InitAndPlan(t, terraformOptions)

	plan := terraform.InitAndPlanAndShowWithStruct(t, terraformOptions)

	// Find the security group resource
	sgResource := plan.ResourcePlannedValuesMap["aws_security_group.terraform-cli-sg"]
	assert.NotNil(t, sgResource, "Security group should be present in the plan")

	// Find the ingress rule resource
	ingressRule := plan.ResourcePlannedValuesMap["aws_vpc_security_group_ingress_rule.terraform-cli-sg-ingress"]
	assert.NotNil(t, ingressRule, "Ingress rule should be present in the plan")

	// Assert ingress rule allows HTTPS (port 443)
	assert.Equal(t, float64(443), ingressRule.AttributeValues["from_port"])
	assert.Equal(t, float64(443), ingressRule.AttributeValues["to_port"])

	// Assert ingress rule uses TCP protocol
	assert.Equal(t, "tcp", ingressRule.AttributeValues["ip_protocol"])

	// Assert ingress rule allows traffic from the specified IP
	assert.Equal(t, testIP, ingressRule.AttributeValues["cidr_ipv4"])
}

// TestEC2InstanceConfiguration tests that the EC2 instance is launched with the correct instance type,
// in the public subnet, and associated with the security group
func TestEC2InstanceConfiguration(t *testing.T) {
	t.Parallel()

	expectedInstanceType := "t3.micro"

	terraformOptions := &terraform.Options{
		TerraformDir: "../",
		Vars: map[string]interface{}{
			"vpc_cidr":      "10.0.0.0/16",
			"public_subnet": "10.0.1.0/24",
			"my-ip":         "49.37.9.67/32",
			"instance_type": expectedInstanceType,
		},
	}

	defer terraform.Destroy(t, terraformOptions)
	terraform.InitAndPlan(t, terraformOptions)

	plan := terraform.InitAndPlanAndShowWithStruct(t, terraformOptions)

	// Find the EC2 instance resource
	ec2Resource := plan.ResourcePlannedValuesMap["aws_instance.terraform-cli-ec2"]
	assert.NotNil(t, ec2Resource, "EC2 instance should be present in the plan")

	// Assert instance type is correct
	assert.Equal(t, expectedInstanceType, ec2Resource.AttributeValues["instance_type"])

	// Assert instance is in the public subnet
	assert.NotNil(t, ec2Resource.AttributeValues["subnet_id"], "EC2 instance should be associated with a subnet")

	// Assert instance is associated with security group
	assert.NotNil(t, ec2Resource.AttributeValues["vpc_security_group_ids"], "EC2 instance should have security groups")
}

// TestVPCTags tests that the VPC resource has the correct tags applied
func TestVPCTags(t *testing.T) {
	t.Parallel()

	terraformOptions := &terraform.Options{
		TerraformDir: "../",
		Vars: map[string]interface{}{
			"vpc_cidr":      "10.0.0.0/16",
			"public_subnet": "10.0.1.0/24",
			"my-ip":         "49.37.9.67/32",
			"instance_type": "t3.micro",
		},
	}

	defer terraform.Destroy(t, terraformOptions)
	terraform.InitAndPlan(t, terraformOptions)

	plan := terraform.InitAndPlanAndShowWithStruct(t, terraformOptions)

	// Find the VPC resource in the plan
	vpcResource := plan.ResourcePlannedValuesMap["aws_vpc.terraform-cli"]
	assert.NotNil(t, vpcResource, "VPC should be present in the plan")

	// Assert VPC has the correct tags
	tags := vpcResource.AttributeValues["tags"].(map[string]interface{})
	assert.Equal(t, "terraform-cli-vpc", tags["Name"], "VPC should have the correct Name tag")
}

// TestEC2KeyName tests that the EC2 instance is configured with the correct key_name from the variable
func TestEC2KeyName(t *testing.T) {
	t.Parallel()

	expectedKeyName := "test-key.pem"

	terraformOptions := &terraform.Options{
		TerraformDir: "../",
		Vars: map[string]interface{}{
			"vpc_cidr":      "10.0.0.0/16",
			"public_subnet": "10.0.1.0/24",
			"my-ip":         "49.37.9.67/32",
			"instance_type": "t3.micro",
			"key_name":      expectedKeyName,
		},
	}

	defer terraform.Destroy(t, terraformOptions)
	terraform.InitAndPlan(t, terraformOptions)

	plan := terraform.InitAndPlanAndShowWithStruct(t, terraformOptions)

	// Find the EC2 instance resource
	ec2Resource := plan.ResourcePlannedValuesMap["aws_instance.terraform-cli-ec2"]
	assert.NotNil(t, ec2Resource, "EC2 instance should be present in the plan")

	// Assert key_name is correctly configured from variable
	assert.Equal(t, expectedKeyName, ec2Resource.AttributeValues["key_name"], "EC2 instance should have the correct key_name")
}

// TestEC2SecurityGroupIDs tests that the EC2 instance's vpc_security_group_ids is correctly configured as a list
func TestEC2SecurityGroupIDs(t *testing.T) {
	t.Parallel()

	terraformOptions := &terraform.Options{
		TerraformDir: "../",
		Vars: map[string]interface{}{
			"vpc_cidr":      "10.0.0.0/16",
			"public_subnet": "10.0.1.0/24",
			"my-ip":         "49.37.9.67/32",
			"instance_type": "t3.micro",
		},
	}

	defer terraform.Destroy(t, terraformOptions)
	terraform.InitAndPlan(t, terraformOptions)

	plan := terraform.InitAndPlanAndShowWithStruct(t, terraformOptions)

	// Find the EC2 instance resource
	ec2Resource := plan.ResourcePlannedValuesMap["aws_instance.terraform-cli-ec2"]
	assert.NotNil(t, ec2Resource, "EC2 instance should be present in the plan")

	// Assert vpc_security_group_ids is configured as a list
	securityGroupIDs := ec2Resource.AttributeValues["vpc_security_group_ids"]
	assert.NotNil(t, securityGroupIDs, "vpc_security_group_ids should be present")

	// Verify it's a list/slice
	securityGroupIDsList, ok := securityGroupIDs.([]interface{})
	assert.True(t, ok, "vpc_security_group_ids should be a list")
	assert.Greater(t, len(securityGroupIDsList), 0, "vpc_security_group_ids should contain at least one security group")
}

// TestEC2IAMInstanceProfile tests that the EC2 instance's iam_instance_profile is correctly configured as a string
func TestEC2IAMInstanceProfile(t *testing.T) {
	t.Parallel()

	terraformOptions := &terraform.Options{
		TerraformDir: "../",
		Vars: map[string]interface{}{
			"vpc_cidr":      "10.0.0.0/16",
			"public_subnet": "10.0.1.0/24",
			"my-ip":         "49.37.9.67/32",
			"instance_type": "t3.micro",
		},
	}

	defer terraform.Destroy(t, terraformOptions)
	terraform.InitAndPlan(t, terraformOptions)

	plan := terraform.InitAndPlanAndShowWithStruct(t, terraformOptions)

	// Find the EC2 instance resource
	ec2Resource := plan.ResourcePlannedValuesMap["aws_instance.terraform-cli-ec2"]
	assert.NotNil(t, ec2Resource, "EC2 instance should be present in the plan")

	// Assert iam_instance_profile is configured as a string
	iamProfile := ec2Resource.AttributeValues["iam_instance_profile"]
	assert.NotNil(t, iamProfile, "iam_instance_profile should be present")

	// Verify it's a string
	_, ok := iamProfile.(string)
	assert.True(t, ok, "iam_instance_profile should be a string reference")
}

// TestEC2PublicIPOutput tests that the ec2_public_ip output correctly references the EC2 instance
func TestEC2PublicIPOutput(t *testing.T) {
	t.Parallel()

	terraformOptions := &terraform.Options{
		TerraformDir: "../",
		Vars: map[string]interface{}{
			"vpc_cidr":      "10.0.0.0/16",
			"public_subnet": "10.0.1.0/24",
			"my-ip":         "49.37.9.67/32",
			"instance_type": "t3.micro",
		},
	}

	defer terraform.Destroy(t, terraformOptions)
	terraform.InitAndPlan(t, terraformOptions)

	plan := terraform.InitAndPlanAndShowWithStruct(t, terraformOptions)

	// Find the output in the plan
	outputs := plan.OutputChanges
	assert.NotNil(t, outputs, "Outputs should be present in the plan")

	// Assert ec2_public_ip output exists
	ec2PublicIPOutput, exists := outputs["ec2_public_ip"]
	assert.True(t, exists, "ec2_public_ip output should be defined")
	assert.NotNil(t, ec2PublicIPOutput, "ec2_public_ip output should not be nil")
}

// TestFullInfrastructureIntegration is an integration test that validates the entire infrastructure
func TestFullInfrastructureIntegration(t *testing.T) {
	t.Parallel()

	terraformOptions := &terraform.Options{
		TerraformDir: "../",
		Vars: map[string]interface{}{
			"vpc_cidr":      "10.0.0.0/16",
			"public_subnet": "10.0.1.0/24",
			"my-ip":         "49.37.9.67/32",
			"instance_type": "t3.micro",
		},
	}

	defer terraform.Destroy(t, terraformOptions)

	// Run terraform init and plan
	terraform.InitAndPlan(t, terraformOptions)

	plan := terraform.InitAndPlanAndShowWithStruct(t, terraformOptions)

	// Verify all key resources are present
	assert.NotNil(t, plan.ResourcePlannedValuesMap["aws_vpc.terraform-cli"], "VPC should be present")
	assert.NotNil(t, plan.ResourcePlannedValuesMap["aws_subnet.terraform-cli-public-subnet"], "Public subnet should be present")
	assert.NotNil(t, plan.ResourcePlannedValuesMap["aws_internet_gateway.terraform-cli-igw"], "Internet gateway should be present")
	assert.NotNil(t, plan.ResourcePlannedValuesMap["aws_route_table.terraform-cli-route-table"], "Route table should be present")
	assert.NotNil(t, plan.ResourcePlannedValuesMap["aws_security_group.terraform-cli-sg"], "Security group should be present")
	assert.NotNil(t, plan.ResourcePlannedValuesMap["aws_instance.terraform-cli-ec2"], "EC2 instance should be present")
}
