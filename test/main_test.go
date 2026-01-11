package test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/rds"
	"github.com/aws/aws-sdk-go-v2/service/secretsmanager"
	"github.com/gruntwork-io/terratest/modules/terraform"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// copyTerraformFiles copies the module files to a temp directory for testing
func copyTerraformFiles(t *testing.T, sourceDir string) string {
	t.Helper()

	tempDir, err := os.MkdirTemp("", "terraform-test-*")
	require.NoError(t, err, "Failed to create temp directory")

	// Copy all .tf files from source to temp
	entries, err := os.ReadDir(sourceDir)
	require.NoError(t, err, "Failed to read source directory")

	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".tf" {
			continue
		}

		srcPath := filepath.Join(sourceDir, entry.Name())
		dstPath := filepath.Join(tempDir, entry.Name())

		content, err := os.ReadFile(srcPath)
		require.NoError(t, err, "Failed to read file: %s", srcPath)

		err = os.WriteFile(dstPath, content, 0644)
		require.NoError(t, err, "Failed to write file: %s", dstPath)
	}

	return tempDir
}

// TestTerraformValidate validates the Terraform configuration syntax
func TestTerraformValidate(t *testing.T) {
	t.Parallel()

	moduleDir := filepath.Join("..", "aws-rds")

	terraformOptions := terraform.WithDefaultRetryableErrors(t, &terraform.Options{
		TerraformDir: moduleDir,
	})

	terraform.Init(t, terraformOptions)
	terraform.Validate(t, terraformOptions)
}

// TestTerraformPlan tests that a plan can be generated with valid variables
func TestTerraformPlan(t *testing.T) {
	t.Parallel()

	moduleDir := filepath.Join("..", "aws-rds")

	terraformOptions := terraform.WithDefaultRetryableErrors(t, &terraform.Options{
		TerraformDir: moduleDir,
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

	// Verify plan contains expected resources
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
		TerraformDir: moduleDir,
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

	// Find the RDS instance in the plan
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
		TerraformDir: moduleDir,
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

	// Monitoring role should not be in the plan when disabled
	assert.NotContains(t, planOutput, "aws_iam_role.rds_monitoring[0]")
}

// TestTerraformPlanStorageConfiguration tests storage configuration
func TestTerraformPlanStorageConfiguration(t *testing.T) {
	t.Parallel()

	moduleDir := filepath.Join("..", "aws-rds")

	terraformOptions := terraform.WithDefaultRetryableErrors(t, &terraform.Options{
		TerraformDir: moduleDir,
		Vars: map[string]interface{}{
			"vpc_id":                   "vpc-12345678",
			"subnet_ids":               []string{"subnet-11111111", "subnet-22222222"},
			"allowed_cidr_blocks":      []string{"10.0.0.0/16"},
			"project_name":             "terratest-storage",
			"environment":              "test",
			"db_name":                  "testdb",
			"db_username":              "testuser",
			"db_allocated_storage":     50,
			"db_max_allocated_storage": 200,
			"storage_type":             "gp3",
			"skip_final_snapshot":      true,
			"deletion_protection":      false,
		},
		PlanFilePath: filepath.Join(t.TempDir(), "tfplan"),
	})

	terraform.Init(t, terraformOptions)
	planStruct := terraform.InitAndPlanAndShowWithStruct(t, terraformOptions)

	for _, resource := range planStruct.ResourcePlannedValuesMap {
		if resource.Type == "aws_db_instance" {
			allocatedStorage := resource.AttributeValues["allocated_storage"].(float64)
			maxAllocatedStorage := resource.AttributeValues["max_allocated_storage"].(float64)
			storageType := resource.AttributeValues["storage_type"].(string)

			assert.Equal(t, float64(50), allocatedStorage, "Allocated storage should be 50 GB")
			assert.Equal(t, float64(200), maxAllocatedStorage, "Max allocated storage should be 200 GB")
			assert.Equal(t, "gp3", storageType, "Storage type should be gp3")
		}
	}
}

// TestTerraformApplyAndDestroy performs an integration test (requires real AWS credentials)
// Skip this test in CI by setting SKIP_INTEGRATION_TESTS=true
func TestTerraformApplyAndDestroy(t *testing.T) {
	if os.Getenv("SKIP_INTEGRATION_TESTS") != "" {
		t.Skip("Skipping integration test")
	}

	// Requires pre-existing VPC and subnets
	vpcID := os.Getenv("TEST_VPC_ID")
	subnetIDs := os.Getenv("TEST_SUBNET_IDS") // comma-separated
	if vpcID == "" || subnetIDs == "" {
		t.Skip("TEST_VPC_ID and TEST_SUBNET_IDS must be set for integration tests")
	}

	moduleDir := filepath.Join("..", "aws-rds")

	terraformOptions := terraform.WithDefaultRetryableErrors(t, &terraform.Options{
		TerraformDir: moduleDir,
		Vars: map[string]interface{}{
			"vpc_id":                   vpcID,
			"subnet_ids":               []string{subnetIDs},
			"allowed_cidr_blocks":      []string{"10.0.0.0/8"},
			"project_name":             fmt.Sprintf("terratest-%d", os.Getpid()),
			"environment":              "test",
			"db_name":                  "testdb",
			"db_username":              "testuser",
			"db_instance_class":        "db.t3.micro",
			"multi_az":                 false,
			"skip_final_snapshot":      true,
			"deletion_protection":      false,
			"monitoring_interval":      0,
			"backup_retention_period":  0,
		},
	})

	defer terraform.Destroy(t, terraformOptions)

	terraform.InitAndApply(t, terraformOptions)

	// Validate outputs
	dbInstanceID := terraform.Output(t, terraformOptions, "db_instance_id")
	assert.NotEmpty(t, dbInstanceID, "DB instance ID should not be empty")

	dbEndpoint := terraform.Output(t, terraformOptions, "db_instance_endpoint")
	assert.NotEmpty(t, dbEndpoint, "DB endpoint should not be empty")

	secretARN := terraform.Output(t, terraformOptions, "db_secret_arn")
	assert.NotEmpty(t, secretARN, "Secret ARN should not be empty")

	// Verify resources exist in AWS
	ctx := context.Background()
	cfg, err := config.LoadDefaultConfig(ctx)
	require.NoError(t, err, "Failed to load AWS config")

	// Check RDS instance
	rdsClient := rds.NewFromConfig(cfg)
	describeOutput, err := rdsClient.DescribeDBInstances(ctx, &rds.DescribeDBInstancesInput{
		DBInstanceIdentifier: &dbInstanceID,
	})
	require.NoError(t, err, "Failed to describe DB instance")
	assert.Len(t, describeOutput.DBInstances, 1, "Should have exactly one DB instance")

	dbInstance := describeOutput.DBInstances[0]
	assert.Equal(t, "postgres", *dbInstance.Engine, "Engine should be postgres")
	assert.False(t, *dbInstance.PubliclyAccessible, "Instance should not be publicly accessible")
	assert.True(t, *dbInstance.StorageEncrypted, "Storage should be encrypted")

	// Check Secrets Manager secret
	smClient := secretsmanager.NewFromConfig(cfg)
	secretOutput, err := smClient.DescribeSecret(ctx, &secretsmanager.DescribeSecretInput{
		SecretId: &secretARN,
	})
	require.NoError(t, err, "Failed to describe secret")
	assert.NotNil(t, secretOutput.Name, "Secret should exist")
}

// TestSecurityGroupRules validates the security group configuration in the plan
func TestSecurityGroupRules(t *testing.T) {
	t.Parallel()

	moduleDir := filepath.Join("..", "aws-rds")

	terraformOptions := terraform.WithDefaultRetryableErrors(t, &terraform.Options{
		TerraformDir: moduleDir,
		Vars: map[string]interface{}{
			"vpc_id":              "vpc-12345678",
			"subnet_ids":          []string{"subnet-11111111", "subnet-22222222"},
			"allowed_cidr_blocks": []string{"10.0.0.0/16", "192.168.0.0/24"},
			"project_name":        "terratest-sg",
			"environment":         "test",
			"db_name":             "testdb",
			"db_username":         "testuser",
			"skip_final_snapshot": true,
			"deletion_protection": false,
		},
		PlanFilePath: filepath.Join(t.TempDir(), "tfplan"),
	})

	terraform.Init(t, terraformOptions)
	planStruct := terraform.InitAndPlanAndShowWithStruct(t, terraformOptions)

	for _, resource := range planStruct.ResourcePlannedValuesMap {
		if resource.Type == "aws_security_group" {
			// Verify VPC ID
			vpcID := resource.AttributeValues["vpc_id"].(string)
			assert.Equal(t, "vpc-12345678", vpcID, "Security group should be in correct VPC")

			// Verify ingress rules
			ingress := resource.AttributeValues["ingress"].([]interface{})
			assert.Len(t, ingress, 1, "Should have one ingress rule")

			ingressRule := ingress[0].(map[string]interface{})
			assert.Equal(t, float64(5432), ingressRule["from_port"], "From port should be 5432")
			assert.Equal(t, float64(5432), ingressRule["to_port"], "To port should be 5432")
			assert.Equal(t, "tcp", ingressRule["protocol"], "Protocol should be tcp")
		}
	}
}

// TestCustomIdentifier tests that custom identifier is used when provided
func TestCustomIdentifier(t *testing.T) {
	t.Parallel()

	moduleDir := filepath.Join("..", "aws-rds")

	terraformOptions := terraform.WithDefaultRetryableErrors(t, &terraform.Options{
		TerraformDir: moduleDir,
		Vars: map[string]interface{}{
			"vpc_id":              "vpc-12345678",
			"subnet_ids":          []string{"subnet-11111111", "subnet-22222222"},
			"allowed_cidr_blocks": []string{"10.0.0.0/16"},
			"project_name":        "terratest",
			"environment":         "test",
			"db_name":             "testdb",
			"db_username":         "testuser",
			"identifier":          "my-custom-db-identifier",
			"skip_final_snapshot": true,
			"deletion_protection": false,
		},
		PlanFilePath: filepath.Join(t.TempDir(), "tfplan"),
	})

	terraform.Init(t, terraformOptions)
	planStruct := terraform.InitAndPlanAndShowWithStruct(t, terraformOptions)

	for _, resource := range planStruct.ResourcePlannedValuesMap {
		if resource.Type == "aws_db_instance" {
			identifier := resource.AttributeValues["identifier"].(string)
			assert.Equal(t, "my-custom-db-identifier", identifier, "Custom identifier should be used")
		}
	}
}

// TestTagsAreApplied tests that tags are correctly applied to all resources
func TestTagsAreApplied(t *testing.T) {
	t.Parallel()

	moduleDir := filepath.Join("..", "aws-rds")

	terraformOptions := terraform.WithDefaultRetryableErrors(t, &terraform.Options{
		TerraformDir: moduleDir,
		Vars: map[string]interface{}{
			"vpc_id":              "vpc-12345678",
			"subnet_ids":          []string{"subnet-11111111", "subnet-22222222"},
			"allowed_cidr_blocks": []string{"10.0.0.0/16"},
			"project_name":        "terratest-tags",
			"environment":         "production",
			"db_name":             "testdb",
			"db_username":         "testuser",
			"skip_final_snapshot": true,
			"deletion_protection": false,
			"tags": map[string]string{
				"Team":       "Platform",
				"CostCenter": "12345",
			},
		},
		PlanFilePath: filepath.Join(t.TempDir(), "tfplan"),
	})

	terraform.Init(t, terraformOptions)
	planStruct := terraform.InitAndPlanAndShowWithStruct(t, terraformOptions)

	for _, resource := range planStruct.ResourcePlannedValuesMap {
		if resource.Type == "aws_db_instance" {
			tags := resource.AttributeValues["tags"].(map[string]interface{})

			assert.Equal(t, "production", tags["Environment"], "Environment tag should be applied")
			assert.Equal(t, "Platform", tags["Team"], "Custom Team tag should be applied")
			assert.Equal(t, "12345", tags["CostCenter"], "Custom CostCenter tag should be applied")
		}
	}
}
