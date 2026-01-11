package test

import (
	"context"
	"fmt"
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

// TestTerraformValidate validates the Terraform configuration syntax
func TestTerraformValidate(t *testing.T) {
	t.Parallel()

	moduleDir := filepath.Join("..", "aws-rds")

	terraformOptions := terraform.WithDefaultRetryableErrors(t, &terraform.Options{
		TerraformDir:    moduleDir,
		TerraformBinary: "terraform",
	})

	terraform.Init(t, terraformOptions)
	terraform.Validate(t, terraformOptions)
}

// TestTerraformPlan tests that a plan can be generated with valid variables
func TestTerraformPlan(t *testing.T) {
	t.Parallel()

	moduleDir := filepath.Join("..", "aws-rds")

	terraformOptions := terraform.WithDefaultRetryableErrors(t, &terraform.Options{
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
	})

	terraform.Init(t, terraformOptions)
	planOutput := terraform.Plan(t, terraformOptions)

	assert.Contains(t, planOutput, "aws_db_instance.main")
	assert.Contains(t, planOutput, "aws_security_group.rds")
	assert.Contains(t, planOutput, "aws_db_subnet_group.main")
	assert.Contains(t, planOutput, "aws_secretsmanager_secret.db_password")
}

// TestTerraformPlanWithMultiAZ tests Multi-AZ configuration
func TestTerraformPlanWithMultiAZ(t *testing.T) {
	t.Parallel()

	moduleDir := filepath.Join("..", "aws-rds")

	terraformOptions := terraform.WithDefaultRetryableErrors(t, &terraform.Options{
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
	})

	terraform.Init(t, terraformOptions)
	planStruct := terraform.InitAndPlanAndShowWithStruct(t, terraformOptions)

	for _, resource := range planStruct.ResourcePlannedValuesMap {
		if resource.Type == "aws_db_instance" {
			multiAz, ok := resource.AttributeValues["multi_az"].(bool)
			assert.True(t, ok, "multi_az should be a boolean")
			assert.True(t, multiAz, "Multi-AZ should be enabled")
		}
	}
}

// TestTerraformPlanWithMonitoringDisabled tests that monitoring role is not created when disabled
func TestTerraformPlanWithMonitoringDisabled(t *testing.T) {
	t.Parallel()

	moduleDir := filepath.Join("..", "aws-rds")

	terraformOptions := terraform.WithDefaultRetryableErrors(t, &terraform.Options{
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
	})

	terraform.Init(t, terraformOptions)
	planOutput := terraform.Plan(t, terraformOptions)

	assert.NotContains(t, planOutput, "aws_iam_role.rds_monitoring[0]")
}

// setupVPC creates VPC infrastructure and returns terraform options and cleanup function
func setupVPC(t *testing.T, uniqueID string) (*terraform.Options, func()) {
	t.Helper()

	vpcDir := filepath.Join(".", "fixtures", "vpc")

	vpcOptions := terraform.WithDefaultRetryableErrors(t, &terraform.Options{
		TerraformDir:    vpcDir,
		TerraformBinary: "terraform",
		Vars: map[string]interface{}{
			"name_prefix": fmt.Sprintf("terratest-%s", uniqueID),
			"vpc_cidr":    "10.0.0.0/16",
		},
	})

	// Always destroy VPC on cleanup, regardless of test outcome
	cleanup := func() {
		terraform.Destroy(t, vpcOptions)
	}

	terraform.InitAndApply(t, vpcOptions)

	return vpcOptions, cleanup
}

// TestRDSIntegration performs a full integration test creating all resources
func TestRDSIntegration(t *testing.T) {
	if os.Getenv("SKIP_INTEGRATION_TESTS") != "" {
		t.Skip("Skipping integration test (SKIP_INTEGRATION_TESTS is set)")
	}

	// Generate unique ID for this test run
	uniqueID := fmt.Sprintf("%d", time.Now().Unix())

	// Setup VPC first
	t.Log("Setting up VPC infrastructure...")
	vpcOptions, cleanupVPC := setupVPC(t, uniqueID)

	// CRITICAL: Always cleanup VPC, even if RDS setup/tests fail
	defer func() {
		t.Log("Cleaning up VPC infrastructure...")
		cleanupVPC()
	}()

	// Get VPC outputs
	vpcID := terraform.Output(t, vpcOptions, "vpc_id")
	subnetIDs := terraform.OutputList(t, vpcOptions, "subnet_ids")
	vpcCIDR := terraform.Output(t, vpcOptions, "vpc_cidr")

	t.Logf("VPC created: %s with subnets: %v", vpcID, subnetIDs)

	// Setup RDS module
	moduleDir := filepath.Join("..", "aws-rds")
	projectName := fmt.Sprintf("tt-%s", uniqueID)

	rdsOptions := terraform.WithDefaultRetryableErrors(t, &terraform.Options{
		TerraformDir:    moduleDir,
		TerraformBinary: "terraform",
		Vars: map[string]interface{}{
			"vpc_id":                  vpcID,
			"subnet_ids":              subnetIDs,
			"allowed_cidr_blocks":     []string{vpcCIDR},
			"project_name":            projectName,
			"environment":             "test",
			"db_name":                 "testdb",
			"db_username":             "testuser",
			"db_instance_class":       "db.t3.micro",
			"db_allocated_storage":    20,
			"multi_az":                false,
			"skip_final_snapshot":     true,
			"deletion_protection":     false,
			"monitoring_interval":     0,
			"backup_retention_period": 0,
		},
	})

	// CRITICAL: Always destroy RDS, even if tests fail
	defer func() {
		t.Log("Destroying RDS infrastructure...")
		terraform.Destroy(t, rdsOptions)
	}()

	t.Log("Creating RDS infrastructure...")
	terraform.InitAndApply(t, rdsOptions)

	// Run assertions
	t.Run("ValidateOutputs", func(t *testing.T) {
		dbInstanceID := terraform.Output(t, rdsOptions, "db_instance_id")
		assert.NotEmpty(t, dbInstanceID, "DB instance ID should not be empty")

		dbEndpoint := terraform.Output(t, rdsOptions, "db_instance_endpoint")
		assert.NotEmpty(t, dbEndpoint, "DB endpoint should not be empty")

		dbPort := terraform.Output(t, rdsOptions, "db_instance_port")
		assert.Equal(t, "5432", dbPort, "DB port should be 5432")

		secretARN := terraform.Output(t, rdsOptions, "db_secret_arn")
		assert.NotEmpty(t, secretARN, "Secret ARN should not be empty")

		sgID := terraform.Output(t, rdsOptions, "db_security_group_id")
		assert.NotEmpty(t, sgID, "Security group ID should not be empty")
	})

	t.Run("ValidateAWSResources", func(t *testing.T) {
		dbInstanceID := terraform.Output(t, rdsOptions, "db_instance_id")
		secretARN := terraform.Output(t, rdsOptions, "db_secret_arn")

		ctx := context.Background()
		cfg, err := config.LoadDefaultConfig(ctx)
		require.NoError(t, err, "Failed to load AWS config")

		// Verify RDS instance
		rdsClient := rds.NewFromConfig(cfg)
		describeOutput, err := rdsClient.DescribeDBInstances(ctx, &rds.DescribeDBInstancesInput{
			DBInstanceIdentifier: &dbInstanceID,
		})
		require.NoError(t, err, "Failed to describe DB instance")
		require.Len(t, describeOutput.DBInstances, 1, "Should have exactly one DB instance")

		dbInstance := describeOutput.DBInstances[0]
		assert.Equal(t, "postgres", *dbInstance.Engine, "Engine should be postgres")
		assert.False(t, *dbInstance.PubliclyAccessible, "Instance should not be publicly accessible")
		assert.True(t, *dbInstance.StorageEncrypted, "Storage should be encrypted")
		assert.Equal(t, "testdb", *dbInstance.DBName, "DB name should match")

		// Verify Secrets Manager secret
		smClient := secretsmanager.NewFromConfig(cfg)
		secretOutput, err := smClient.DescribeSecret(ctx, &secretsmanager.DescribeSecretInput{
			SecretId: &secretARN,
		})
		require.NoError(t, err, "Failed to describe secret")
		assert.Contains(t, *secretOutput.Name, projectName, "Secret name should contain project name")
	})
}

// TestRDSWithCustomIdentifier tests custom DB identifier
func TestRDSWithCustomIdentifier(t *testing.T) {
	if os.Getenv("SKIP_INTEGRATION_TESTS") != "" {
		t.Skip("Skipping integration test (SKIP_INTEGRATION_TESTS is set)")
	}

	uniqueID := fmt.Sprintf("%d", time.Now().Unix())

	// Setup VPC
	vpcOptions, cleanupVPC := setupVPC(t, uniqueID)
	defer cleanupVPC()

	vpcID := terraform.Output(t, vpcOptions, "vpc_id")
	subnetIDs := terraform.OutputList(t, vpcOptions, "subnet_ids")
	vpcCIDR := terraform.Output(t, vpcOptions, "vpc_cidr")

	moduleDir := filepath.Join("..", "aws-rds")
	customIdentifier := fmt.Sprintf("custom-db-%s", uniqueID)

	rdsOptions := terraform.WithDefaultRetryableErrors(t, &terraform.Options{
		TerraformDir:    moduleDir,
		TerraformBinary: "terraform",
		Vars: map[string]interface{}{
			"vpc_id":                  vpcID,
			"subnet_ids":              subnetIDs,
			"allowed_cidr_blocks":     []string{vpcCIDR},
			"project_name":            fmt.Sprintf("tt-%s", uniqueID),
			"identifier":              customIdentifier,
			"environment":             "test",
			"db_name":                 "testdb",
			"db_username":             "testuser",
			"db_instance_class":       "db.t3.micro",
			"multi_az":                false,
			"skip_final_snapshot":     true,
			"deletion_protection":     false,
			"monitoring_interval":     0,
			"backup_retention_period": 0,
		},
	})

	defer func() {
		terraform.Destroy(t, rdsOptions)
	}()

	terraform.InitAndApply(t, rdsOptions)

	// Verify custom identifier was used
	ctx := context.Background()
	cfg, err := config.LoadDefaultConfig(ctx)
	require.NoError(t, err)

	rdsClient := rds.NewFromConfig(cfg)
	describeOutput, err := rdsClient.DescribeDBInstances(ctx, &rds.DescribeDBInstancesInput{
		DBInstanceIdentifier: &customIdentifier,
	})
	require.NoError(t, err, "Should find DB with custom identifier")
	assert.Len(t, describeOutput.DBInstances, 1)
}
