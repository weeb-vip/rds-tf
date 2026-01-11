package test

import (
	"context"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/rds"
	"github.com/aws/aws-sdk-go-v2/service/secretsmanager"
	"github.com/gruntwork-io/terratest/modules/terraform"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// generateUniqueID creates a random string for resource naming to prevent collisions
func generateUniqueID() string {
	rand.Seed(time.Now().UnixNano())
	const chars = "abcdefghijklmnopqrstuvwxyz0123456789"
	result := make([]byte, 8)
	for i := range result {
		result[i] = chars[rand.Intn(len(chars))]
	}
	return string(result)
}

// TestTerraformValidate validates the Terraform configuration syntax
func TestTerraformValidate(t *testing.T) {
	t.Parallel()

	moduleDir := filepath.Join("..", "aws-rds")

	terraformOptions := &terraform.Options{
		TerraformDir:    moduleDir,
		TerraformBinary: "terraform",
	}

	terraform.Init(t, terraformOptions)
	terraform.Validate(t, terraformOptions)
}

// TestTerraformPlan tests that a plan can be generated with valid variables
func TestTerraformPlan(t *testing.T) {
	t.Parallel()

	moduleDir := filepath.Join("..", "aws-rds")

	terraformOptions := &terraform.Options{
		TerraformDir:    moduleDir,
		TerraformBinary: "terraform",
		Vars: map[string]interface{}{
			"vpc_id":              "vpc-12345678",
			"subnet_ids":          []string{"subnet-11111111", "subnet-22222222"},
			"allowed_cidr_blocks": []string{"10.0.0.0/16"},
			"project_name":        "terratest",
			"environment":         "test",
			"db_name":             "testdb",
			"db_username":         "testuser",
			"skip_final_snapshot": true,
			"deletion_protection": false,
		},
		PlanFilePath: filepath.Join(t.TempDir(), "tfplan"),
	}

	terraform.Init(t, terraformOptions)
	planOutput := terraform.Plan(t, terraformOptions)

	assert.Contains(t, planOutput, "aws_db_instance.main")
	assert.Contains(t, planOutput, "aws_security_group.rds")
	assert.Contains(t, planOutput, "aws_db_subnet_group.main")
	assert.Contains(t, planOutput, "aws_secretsmanager_secret.db_password")
}

// TestTerraformPlanWithMonitoringDisabled tests that monitoring role is not created when disabled
func TestTerraformPlanWithMonitoringDisabled(t *testing.T) {
	t.Parallel()

	moduleDir := filepath.Join("..", "aws-rds")

	terraformOptions := &terraform.Options{
		TerraformDir:    moduleDir,
		TerraformBinary: "terraform",
		Vars: map[string]interface{}{
			"vpc_id":              "vpc-12345678",
			"subnet_ids":          []string{"subnet-11111111", "subnet-22222222"},
			"allowed_cidr_blocks": []string{"10.0.0.0/16"},
			"project_name":        "terratest-nomonitor",
			"environment":         "test",
			"db_name":             "testdb",
			"db_username":         "testuser",
			"monitoring_interval": 0,
			"skip_final_snapshot": true,
			"deletion_protection": false,
		},
		PlanFilePath: filepath.Join(t.TempDir(), "tfplan"),
	}

	terraform.Init(t, terraformOptions)
	planOutput := terraform.Plan(t, terraformOptions)

	assert.NotContains(t, planOutput, "aws_iam_role.rds_monitoring[0]")
}

// TestTerraformPlanWithMultiAZ tests Multi-AZ configuration
func TestTerraformPlanWithMultiAZ(t *testing.T) {
	t.Parallel()

	moduleDir := filepath.Join("..", "aws-rds")

	terraformOptions := &terraform.Options{
		TerraformDir:    moduleDir,
		TerraformBinary: "terraform",
		Vars: map[string]interface{}{
			"vpc_id":              "vpc-12345678",
			"subnet_ids":          []string{"subnet-11111111", "subnet-22222222"},
			"allowed_cidr_blocks": []string{"10.0.0.0/16"},
			"project_name":        "terratest-multiaz",
			"environment":         "test",
			"db_name":             "testdb",
			"db_username":         "testuser",
			"multi_az":            true,
			"skip_final_snapshot": true,
			"deletion_protection": false,
		},
		PlanFilePath: filepath.Join(t.TempDir(), "tfplan"),
	}

	terraform.Init(t, terraformOptions)
	planOutput := terraform.Plan(t, terraformOptions)

	assert.Contains(t, planOutput, "multi_az")
	assert.Contains(t, planOutput, "true")
}

// TestTerraformPlanFreeTier tests Free Tier eligible configuration
func TestTerraformPlanFreeTier(t *testing.T) {
	t.Parallel()

	moduleDir := filepath.Join("..", "aws-rds")

	terraformOptions := &terraform.Options{
		TerraformDir:    moduleDir,
		TerraformBinary: "terraform",
		Vars: map[string]interface{}{
			"vpc_id":                            "vpc-12345678",
			"subnet_ids":                        []string{"subnet-11111111", "subnet-22222222"},
			"allowed_cidr_blocks":               []string{"10.0.0.0/16"},
			"project_name":                      "terratest-freetier",
			"environment":                       "test",
			"db_name":                           "testdb",
			"db_username":                       "testuser",
			"db_instance_class":                 "db.t3.micro",
			"allocated_storage":                 20,
			"multi_az":                          false,
			"performance_insights_enabled":      false,
			"monitoring_interval":               0,
			"enabled_cloudwatch_logs_exports":   []string{},
			"skip_final_snapshot":               true,
			"deletion_protection":               false,
		},
		PlanFilePath: filepath.Join(t.TempDir(), "tfplan"),
	}

	terraform.Init(t, terraformOptions)
	planOutput := terraform.Plan(t, terraformOptions)

	assert.Contains(t, planOutput, "db.t3.micro")
	assert.Contains(t, planOutput, "allocated_storage")
}

// setupVPC creates VPC infrastructure and returns terraform options and cleanup function
func setupVPC(t *testing.T, uniqueID string) (*terraform.Options, func()) {
	t.Helper()

	vpcDir := filepath.Join(".", "fixtures", "vpc")

	vpcOptions := &terraform.Options{
		TerraformDir:    vpcDir,
		TerraformBinary: "terraform",
		Vars: map[string]interface{}{
			"name_prefix": fmt.Sprintf("terratest-%s", uniqueID),
			"vpc_cidr":    "10.0.0.0/16",
		},
	}

	terraform.InitAndApply(t, vpcOptions)

	cleanup := func() {
		t.Log("Destroying VPC infrastructure...")
		terraform.Destroy(t, vpcOptions)
	}

	return vpcOptions, cleanup
}

// setupRDS creates RDS instance and returns terraform options and cleanup function
func setupRDS(t *testing.T, uniqueID, vpcID string, subnetIDs []string, vpcCIDR string) (*terraform.Options, func()) {
	t.Helper()

	moduleDir := filepath.Join("..", "aws-rds")
	projectName := fmt.Sprintf("tt-%s", uniqueID)

	rdsOptions := &terraform.Options{
		TerraformDir:    moduleDir,
		TerraformBinary: "terraform",
		Vars: map[string]interface{}{
			"vpc_id":                            vpcID,
			"subnet_ids":                        subnetIDs,
			"allowed_cidr_blocks":               []string{vpcCIDR},
			"project_name":                      projectName,
			"environment":                       "test",
			"db_name":                           "testdb",
			"db_username":                       "testuser",
			"db_instance_class":                 "db.t3.micro",
			"allocated_storage":                 20,
			"multi_az":                          false,
			"skip_final_snapshot":               true,
			"deletion_protection":               false,
			"monitoring_interval":               0,
			"performance_insights_enabled":      false,
			"backup_retention_period":           1,
			"iam_database_authentication_enabled": true,
			"enabled_cloudwatch_logs_exports":   []string{},
		},
	}

	terraform.InitAndApply(t, rdsOptions)

	cleanup := func() {
		t.Log("Destroying RDS infrastructure...")
		terraform.Destroy(t, rdsOptions)
	}

	return rdsOptions, cleanup
}

// TestRDSIntegration performs a full integration test creating RDS and validating it
func TestRDSIntegration(t *testing.T) {
	if os.Getenv("SKIP_INTEGRATION_TESTS") != "" {
		t.Skip("Skipping integration test (SKIP_INTEGRATION_TESTS is set)")
	}

	uniqueID := generateUniqueID()
	ctx := context.Background()

	// Setup VPC
	t.Log("Setting up VPC infrastructure...")
	vpcOptions, cleanupVPC := setupVPC(t, uniqueID)
	defer cleanupVPC()

	vpcID := terraform.Output(t, vpcOptions, "vpc_id")
	subnetIDs := terraform.OutputList(t, vpcOptions, "subnet_ids")
	vpcCIDR := terraform.Output(t, vpcOptions, "vpc_cidr")

	t.Logf("VPC created: %s with subnets: %v", vpcID, subnetIDs)

	// Setup RDS
	t.Log("Setting up RDS infrastructure...")
	rdsOptions, cleanupRDS := setupRDS(t, uniqueID, vpcID, subnetIDs, vpcCIDR)
	defer cleanupRDS()

	dbEndpoint := terraform.Output(t, rdsOptions, "db_instance_endpoint")
	secretARN := terraform.Output(t, rdsOptions, "db_secret_arn")

	t.Logf("RDS instance created: %s", dbEndpoint)

	// Load AWS config for API calls
	cfg, err := config.LoadDefaultConfig(ctx)
	require.NoError(t, err)

	// ========== Validation Tests ==========

	t.Run("ValidateOutputs", func(t *testing.T) {
		instanceID := terraform.Output(t, rdsOptions, "db_instance_id")
		assert.NotEmpty(t, instanceID, "Instance ID should not be empty")

		endpoint := terraform.Output(t, rdsOptions, "db_instance_endpoint")
		assert.NotEmpty(t, endpoint, "Instance endpoint should not be empty")

		address := terraform.Output(t, rdsOptions, "db_instance_address")
		assert.NotEmpty(t, address, "Instance address should not be empty")

		port := terraform.Output(t, rdsOptions, "db_instance_port")
		assert.Equal(t, "5432", port, "Instance port should be 5432")

		secret := terraform.Output(t, rdsOptions, "db_secret_arn")
		assert.NotEmpty(t, secret, "Secret ARN should not be empty")

		sgID := terraform.Output(t, rdsOptions, "security_group_id")
		assert.NotEmpty(t, sgID, "Security group ID should not be empty")
	})

	t.Run("ValidateAWSResources", func(t *testing.T) {
		dbIdentifier := terraform.Output(t, rdsOptions, "db_instance_identifier")

		rdsClient := rds.NewFromConfig(cfg)
		describeOutput, err := rdsClient.DescribeDBInstances(ctx, &rds.DescribeDBInstancesInput{
			DBInstanceIdentifier: &dbIdentifier,
		})
		require.NoError(t, err, "Failed to describe RDS instance")
		require.Len(t, describeOutput.DBInstances, 1, "Should have exactly one instance")

		instance := describeOutput.DBInstances[0]
		assert.Equal(t, "postgres", *instance.Engine, "Engine should be postgres")
		assert.True(t, *instance.StorageEncrypted, "Storage should be encrypted")
		assert.Equal(t, "testdb", *instance.DBName, "DB name should match")
		assert.True(t, *instance.IAMDatabaseAuthenticationEnabled, "IAM auth should be enabled")

		smClient := secretsmanager.NewFromConfig(cfg)
		secretOutput, err := smClient.DescribeSecret(ctx, &secretsmanager.DescribeSecretInput{
			SecretId: &secretARN,
		})
		require.NoError(t, err, "Failed to describe secret")
		assert.Contains(t, *secretOutput.Name, fmt.Sprintf("tt-%s", uniqueID), "Secret name should contain project name")
	})
}
