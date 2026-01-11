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

	assert.Contains(t, planOutput, "aws_rds_cluster.main")
	assert.Contains(t, planOutput, "aws_rds_cluster_instance.main")
	assert.Contains(t, planOutput, "aws_security_group.rds")
	assert.Contains(t, planOutput, "aws_db_subnet_group.main")
	assert.Contains(t, planOutput, "aws_secretsmanager_secret.db_password")
}

// TestTerraformPlanServerlessV2 tests Serverless v2 configuration
func TestTerraformPlanServerlessV2(t *testing.T) {
	t.Parallel()

	moduleDir := filepath.Join("..", "aws-rds")

	terraformOptions := &terraform.Options{
		TerraformDir:    moduleDir,
		TerraformBinary: "terraform",
		Vars: map[string]interface{}{
			"vpc_id":                     "vpc-12345678",
			"subnet_ids":                 []string{"subnet-11111111", "subnet-22222222"},
			"allowed_cidr_blocks":        []string{"10.0.0.0/16"},
			"project_name":               "terratest-serverless",
			"environment":                "test",
			"db_name":                    "testdb",
			"db_username":                "testuser",
			"serverless_v2":              true,
			"serverless_v2_min_capacity": 0.5,
			"serverless_v2_max_capacity": 8,
			"skip_final_snapshot":        true,
			"deletion_protection":        false,
		},
		PlanFilePath: filepath.Join(t.TempDir(), "tfplan"),
	}

	terraform.Init(t, terraformOptions)
	planOutput := terraform.Plan(t, terraformOptions)

	assert.Contains(t, planOutput, "serverlessv2_scaling_configuration")
	assert.Contains(t, planOutput, "db.serverless")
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

// TestTerraformPlanMultipleInstances tests multiple instance configuration
func TestTerraformPlanMultipleInstances(t *testing.T) {
	t.Parallel()

	moduleDir := filepath.Join("..", "aws-rds")

	terraformOptions := &terraform.Options{
		TerraformDir:    moduleDir,
		TerraformBinary: "terraform",
		Vars: map[string]interface{}{
			"vpc_id":              "vpc-12345678",
			"subnet_ids":          []string{"subnet-11111111", "subnet-22222222"},
			"allowed_cidr_blocks": []string{"10.0.0.0/16"},
			"project_name":        "terratest-multi",
			"environment":         "test",
			"db_name":             "testdb",
			"db_username":         "testuser",
			"instance_count":      3,
			"skip_final_snapshot": true,
			"deletion_protection": false,
		},
		PlanFilePath: filepath.Join(t.TempDir(), "tfplan"),
	}

	terraform.Init(t, terraformOptions)
	planOutput := terraform.Plan(t, terraformOptions)

	assert.Contains(t, planOutput, "aws_rds_cluster_instance.main[0]")
	assert.Contains(t, planOutput, "aws_rds_cluster_instance.main[1]")
	assert.Contains(t, planOutput, "aws_rds_cluster_instance.main[2]")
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

// setupAurora creates Aurora cluster and returns terraform options and cleanup function
func setupAurora(t *testing.T, uniqueID, vpcID string, subnetIDs []string, vpcCIDR string) (*terraform.Options, func()) {
	t.Helper()

	moduleDir := filepath.Join("..", "aws-rds")
	projectName := fmt.Sprintf("tt-%s", uniqueID)

	auroraOptions := &terraform.Options{
		TerraformDir:    moduleDir,
		TerraformBinary: "terraform",
		Vars: map[string]interface{}{
			"vpc_id":                              vpcID,
			"subnet_ids":                          subnetIDs,
			"allowed_cidr_blocks":                 []string{vpcCIDR},
			"project_name":                        projectName,
			"environment":                         "test",
			"db_name":                             "testdb",
			"db_username":                         "testuser",
			"db_instance_class":                   "db.r6g.large",
			"instance_count":                      1,
			"skip_final_snapshot":                 true,
			"deletion_protection":                 false,
			"monitoring_interval":                 0,
			"backup_retention_period":             1,
			"iam_database_authentication_enabled": true,
		},
	}

	terraform.InitAndApply(t, auroraOptions)

	cleanup := func() {
		t.Log("Destroying Aurora infrastructure...")
		terraform.Destroy(t, auroraOptions)
	}

	return auroraOptions, cleanup
}

// TestAuroraIntegration performs a full integration test creating Aurora and validating it
func TestAuroraIntegration(t *testing.T) {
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

	// Setup Aurora (uses private subnets)
	t.Log("Setting up Aurora infrastructure...")
	auroraOptions, cleanupAurora := setupAurora(t, uniqueID, vpcID, subnetIDs, vpcCIDR)
	defer cleanupAurora()

	clusterEndpoint := terraform.Output(t, auroraOptions, "cluster_endpoint")
	secretARN := terraform.Output(t, auroraOptions, "db_secret_arn")

	t.Logf("Aurora cluster created: %s", clusterEndpoint)

	// Load AWS config for API calls
	cfg, err := config.LoadDefaultConfig(ctx)
	require.NoError(t, err)

	// ========== Validation Tests ==========

	t.Run("ValidateOutputs", func(t *testing.T) {
		clusterID := terraform.Output(t, auroraOptions, "cluster_id")
		assert.NotEmpty(t, clusterID, "Cluster ID should not be empty")

		endpoint := terraform.Output(t, auroraOptions, "cluster_endpoint")
		assert.NotEmpty(t, endpoint, "Cluster endpoint should not be empty")

		readerEndpoint := terraform.Output(t, auroraOptions, "cluster_reader_endpoint")
		assert.NotEmpty(t, readerEndpoint, "Reader endpoint should not be empty")

		clusterPort := terraform.Output(t, auroraOptions, "cluster_port")
		assert.Equal(t, "5432", clusterPort, "Cluster port should be 5432")

		secret := terraform.Output(t, auroraOptions, "db_secret_arn")
		assert.NotEmpty(t, secret, "Secret ARN should not be empty")

		sgID := terraform.Output(t, auroraOptions, "security_group_id")
		assert.NotEmpty(t, sgID, "Security group ID should not be empty")
	})

	t.Run("ValidateAWSResources", func(t *testing.T) {
		clusterIdentifier := terraform.Output(t, auroraOptions, "cluster_identifier")

		rdsClient := rds.NewFromConfig(cfg)
		describeOutput, err := rdsClient.DescribeDBClusters(ctx, &rds.DescribeDBClustersInput{
			DBClusterIdentifier: &clusterIdentifier,
		})
		require.NoError(t, err, "Failed to describe Aurora cluster")
		require.Len(t, describeOutput.DBClusters, 1, "Should have exactly one cluster")

		cluster := describeOutput.DBClusters[0]
		assert.Equal(t, "aurora-postgresql", *cluster.Engine, "Engine should be aurora-postgresql")
		assert.True(t, *cluster.StorageEncrypted, "Storage should be encrypted")
		assert.Equal(t, "testdb", *cluster.DatabaseName, "DB name should match")
		assert.True(t, *cluster.IAMDatabaseAuthenticationEnabled, "IAM auth should be enabled")

		smClient := secretsmanager.NewFromConfig(cfg)
		secretOutput, err := smClient.DescribeSecret(ctx, &secretsmanager.DescribeSecretInput{
			SecretId: &secretARN,
		})
		require.NoError(t, err, "Failed to describe secret")
		assert.Contains(t, *secretOutput.Name, fmt.Sprintf("tt-%s", uniqueID), "Secret name should contain project name")
	})
}
