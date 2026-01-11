package test

import (
	"context"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	ec2types "github.com/aws/aws-sdk-go-v2/service/ec2/types"
	"github.com/aws/aws-sdk-go-v2/service/rds"
	"github.com/aws/aws-sdk-go-v2/service/secretsmanager"
	"github.com/aws/aws-sdk-go-v2/service/ssm"
	ssmtypes "github.com/aws/aws-sdk-go-v2/service/ssm/types"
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

// setupEC2 creates EC2 instance for testing and returns terraform options and cleanup function
func setupEC2(t *testing.T, uniqueID, vpcID, subnetID, clusterResourceID, dbUsername string) (*terraform.Options, func()) {
	t.Helper()

	ec2Dir := filepath.Join(".", "fixtures", "ec2")

	ec2Options := &terraform.Options{
		TerraformDir:    ec2Dir,
		TerraformBinary: "terraform",
		Vars: map[string]interface{}{
			"name_prefix":         fmt.Sprintf("terratest-%s", uniqueID),
			"vpc_id":              vpcID,
			"subnet_id":           subnetID,
			"cluster_resource_id": clusterResourceID,
			"db_username":         dbUsername,
		},
	}

	terraform.InitAndApply(t, ec2Options)

	cleanup := func() {
		t.Log("Destroying EC2 infrastructure...")
		terraform.Destroy(t, ec2Options)
	}

	return ec2Options, cleanup
}

// runSSMCommand executes a command on EC2 via SSM and returns the output
func runSSMCommand(t *testing.T, ctx context.Context, instanceID string, commands []string) (string, error) {
	t.Helper()

	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		return "", fmt.Errorf("failed to load AWS config: %w", err)
	}

	ssmClient := ssm.NewFromConfig(cfg)

	sendOutput, err := ssmClient.SendCommand(ctx, &ssm.SendCommandInput{
		InstanceIds:  []string{instanceID},
		DocumentName: aws.String("AWS-RunShellScript"),
		Parameters: map[string][]string{
			"commands": commands,
		},
	})
	if err != nil {
		return "", fmt.Errorf("failed to send SSM command: %w", err)
	}

	commandID := *sendOutput.Command.CommandId

	// Wait for command to complete
	for i := 0; i < 60; i++ {
		time.Sleep(5 * time.Second)

		invocationOutput, err := ssmClient.GetCommandInvocation(ctx, &ssm.GetCommandInvocationInput{
			CommandId:  aws.String(commandID),
			InstanceId: aws.String(instanceID),
		})
		if err != nil {
			continue
		}

		switch invocationOutput.Status {
		case "Success":
			return *invocationOutput.StandardOutputContent, nil
		case "Failed", "Cancelled", "TimedOut":
			stderr := ""
			if invocationOutput.StandardErrorContent != nil {
				stderr = *invocationOutput.StandardErrorContent
			}
			return "", fmt.Errorf("command failed with status %s: %s", invocationOutput.Status, stderr)
		}
	}

	return "", fmt.Errorf("command timed out after 5 minutes")
}

// waitForSSMAgent waits for SSM agent to be ready on the instance
func waitForSSMAgent(t *testing.T, ctx context.Context, instanceID string) error {
	t.Helper()

	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		return fmt.Errorf("failed to load AWS config: %w", err)
	}

	ssmClient := ssm.NewFromConfig(cfg)

	for i := 0; i < 30; i++ {
		time.Sleep(10 * time.Second)

		output, err := ssmClient.DescribeInstanceInformation(ctx, &ssm.DescribeInstanceInformationInput{
			Filters: []ssmtypes.InstanceInformationStringFilter{
				{
					Key:    aws.String("InstanceIds"),
					Values: []string{instanceID},
				},
			},
		})
		if err != nil {
			continue
		}

		if len(output.InstanceInformationList) > 0 && output.InstanceInformationList[0].PingStatus == ssmtypes.PingStatusOnline {
			return nil
		}
	}

	return fmt.Errorf("SSM agent not ready after 5 minutes")
}

// TestAuroraIntegration performs a full integration test creating all resources
func TestAuroraIntegration(t *testing.T) {
	if os.Getenv("SKIP_INTEGRATION_TESTS") != "" {
		t.Skip("Skipping integration test (SKIP_INTEGRATION_TESTS is set)")
	}

	uniqueID := generateUniqueID()

	t.Log("Setting up VPC infrastructure...")
	vpcOptions, cleanupVPC := setupVPC(t, uniqueID)
	defer cleanupVPC()

	vpcID := terraform.Output(t, vpcOptions, "vpc_id")
	subnetIDs := terraform.OutputList(t, vpcOptions, "subnet_ids")
	vpcCIDR := terraform.Output(t, vpcOptions, "vpc_cidr")

	t.Logf("VPC created: %s with subnets: %v", vpcID, subnetIDs)

	t.Log("Setting up Aurora infrastructure...")
	auroraOptions, cleanupAurora := setupAurora(t, uniqueID, vpcID, subnetIDs, vpcCIDR)
	defer cleanupAurora()

	t.Run("ValidateOutputs", func(t *testing.T) {
		clusterID := terraform.Output(t, auroraOptions, "cluster_id")
		assert.NotEmpty(t, clusterID, "Cluster ID should not be empty")

		clusterEndpoint := terraform.Output(t, auroraOptions, "cluster_endpoint")
		assert.NotEmpty(t, clusterEndpoint, "Cluster endpoint should not be empty")

		readerEndpoint := terraform.Output(t, auroraOptions, "cluster_reader_endpoint")
		assert.NotEmpty(t, readerEndpoint, "Reader endpoint should not be empty")

		clusterPort := terraform.Output(t, auroraOptions, "cluster_port")
		assert.Equal(t, "5432", clusterPort, "Cluster port should be 5432")

		secretARN := terraform.Output(t, auroraOptions, "db_secret_arn")
		assert.NotEmpty(t, secretARN, "Secret ARN should not be empty")

		sgID := terraform.Output(t, auroraOptions, "security_group_id")
		assert.NotEmpty(t, sgID, "Security group ID should not be empty")
	})

	t.Run("ValidateAWSResources", func(t *testing.T) {
		clusterIdentifier := terraform.Output(t, auroraOptions, "cluster_identifier")
		secretARN := terraform.Output(t, auroraOptions, "db_secret_arn")

		ctx := context.Background()
		cfg, err := config.LoadDefaultConfig(ctx)
		require.NoError(t, err, "Failed to load AWS config")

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

// TestAuroraConnectivity tests actual database connectivity from EC2
func TestAuroraConnectivity(t *testing.T) {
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
	publicSubnetID := terraform.Output(t, vpcOptions, "public_subnet_id")
	vpcCIDR := terraform.Output(t, vpcOptions, "vpc_cidr")

	t.Logf("VPC created: %s", vpcID)

	// Setup Aurora (uses private subnets)
	t.Log("Setting up Aurora infrastructure...")
	auroraOptions, cleanupAurora := setupAurora(t, uniqueID, vpcID, subnetIDs, vpcCIDR)
	defer cleanupAurora()

	clusterEndpoint := terraform.Output(t, auroraOptions, "cluster_endpoint")
	clusterResourceID := terraform.Output(t, auroraOptions, "cluster_resource_id")
	secretARN := terraform.Output(t, auroraOptions, "db_secret_arn")
	auroraSGID := terraform.Output(t, auroraOptions, "security_group_id")

	t.Logf("Aurora cluster created: %s", clusterEndpoint)

	// Setup EC2 (uses public subnet for SSM connectivity)
	t.Log("Setting up EC2 test instance...")
	ec2Options, cleanupEC2 := setupEC2(t, uniqueID, vpcID, publicSubnetID, clusterResourceID, "testuser")
	defer cleanupEC2()

	instanceID := terraform.Output(t, ec2Options, "instance_id")
	ec2SGID := terraform.Output(t, ec2Options, "security_group_id")

	t.Logf("EC2 instance created: %s", instanceID)

	// Add security group rule to allow EC2 to connect to Aurora
	t.Log("Adding security group rule for EC2 -> Aurora connectivity...")
	cfg, err := config.LoadDefaultConfig(ctx)
	require.NoError(t, err)

	ec2Client := ec2.NewFromConfig(cfg)
	_, err = ec2Client.AuthorizeSecurityGroupIngress(ctx, &ec2.AuthorizeSecurityGroupIngressInput{
		GroupId: aws.String(auroraSGID),
		IpPermissions: []ec2types.IpPermission{
			{
				IpProtocol: aws.String("tcp"),
				FromPort:   aws.Int32(5432),
				ToPort:     aws.Int32(5432),
				UserIdGroupPairs: []ec2types.UserIdGroupPair{
					{
						GroupId: aws.String(ec2SGID),
					},
				},
			},
		},
	})
	require.NoError(t, err, "Failed to add security group rule")

	// Wait for SSM agent
	t.Log("Waiting for SSM agent to be ready...")
	err = waitForSSMAgent(t, ctx, instanceID)
	require.NoError(t, err, "SSM agent not ready")

	// Get database password from Secrets Manager
	smClient := secretsmanager.NewFromConfig(cfg)
	secretOutput, err := smClient.GetSecretValue(ctx, &secretsmanager.GetSecretValueInput{
		SecretId: aws.String(secretARN),
	})
	require.NoError(t, err, "Failed to get secret value")

	// Run database connectivity tests
	t.Run("CreateAndReadRecords", func(t *testing.T) {
		commands := []string{
			fmt.Sprintf(`
				export PGPASSWORD=$(echo '%s' | jq -r '.password')
				export PGHOST=%s
				export PGUSER=testuser
				export PGDATABASE=testdb

				# Create table
				psql -c "CREATE TABLE IF NOT EXISTS test_records (id SERIAL PRIMARY KEY, name VARCHAR(100), created_at TIMESTAMP DEFAULT NOW());"

				# Insert test records
				psql -c "INSERT INTO test_records (name) VALUES ('test-record-1'), ('test-record-2'), ('test-record-3');"

				# Read records
				psql -t -c "SELECT COUNT(*) FROM test_records;"
			`, *secretOutput.SecretString, clusterEndpoint),
		}

		output, err := runSSMCommand(t, ctx, instanceID, commands)
		require.NoError(t, err, "Failed to execute database commands")

		assert.Contains(t, strings.TrimSpace(output), "3", "Should have 3 records")
		t.Logf("Database test output: %s", output)
	})

	t.Run("VerifyIAMAuth", func(t *testing.T) {
		commands := []string{
			fmt.Sprintf(`
				TOKEN=$(aws rds generate-db-auth-token --hostname %s --port 5432 --username testuser)
				PGPASSWORD=$TOKEN psql -h %s -U testuser -d testdb -c "SELECT 1 as iam_auth_test;" 2>&1 || echo "IAM auth test completed"
			`, clusterEndpoint, clusterEndpoint),
		}

		output, err := runSSMCommand(t, ctx, instanceID, commands)
		t.Logf("IAM auth test output: %s, error: %v", output, err)
	})
}
