package e2e

import (
	"context"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	ddbtypes "github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"

	"github.com/renatofagalde/module-service-client/internal/registry"
	"github.com/renatofagalde/module-service-client/pkg/domain"
)

const registryTable = "service-registry"

func startDynamoLocal(ctx context.Context, t *testing.T) (*dynamodb.Client, func()) {
	t.Helper()

	req := testcontainers.ContainerRequest{
		Image:        "amazon/dynamodb-local:latest",
		ExposedPorts: []string{"8000/tcp"},
		WaitingFor:   wait.ForListeningPort("8000/tcp").WithStartupTimeout(60 * time.Second),
	}
	container, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: req,
		Started:          true,
	})
	require.NoError(t, err)

	endpoint, err := container.PortEndpoint(ctx, "8000/tcp", "http")
	require.NoError(t, err)

	cfg, err := awsconfig.LoadDefaultConfig(ctx,
		awsconfig.WithRegion("us-east-1"),
		awsconfig.WithCredentialsProvider(
			credentials.NewStaticCredentialsProvider("test", "test", "")),
	)
	require.NoError(t, err)

	db := dynamodb.NewFromConfig(cfg, func(o *dynamodb.Options) {
		o.BaseEndpoint = aws.String(endpoint)
	})

	_, err = db.CreateTable(ctx, &dynamodb.CreateTableInput{
		TableName: aws.String(registryTable),
		AttributeDefinitions: []ddbtypes.AttributeDefinition{
			{AttributeName: aws.String("service"), AttributeType: ddbtypes.ScalarAttributeTypeS},
		},
		KeySchema: []ddbtypes.KeySchemaElement{
			{AttributeName: aws.String("service"), KeyType: ddbtypes.KeyTypeHash},
		},
		BillingMode: ddbtypes.BillingModePayPerRequest,
	})
	require.NoError(t, err)

	require.NoError(t, dynamodb.NewTableExistsWaiter(db).Wait(ctx,
		&dynamodb.DescribeTableInput{TableName: aws.String(registryTable)},
		30*time.Second))

	return db, func() { _ = container.Terminate(ctx) }
}

func putService(ctx context.Context, t *testing.T, db *dynamodb.Client, service, baseURL string) {
	t.Helper()
	_, err := db.PutItem(ctx, &dynamodb.PutItemInput{
		TableName: aws.String(registryTable),
		Item: map[string]ddbtypes.AttributeValue{
			"service":  &ddbtypes.AttributeValueMemberS{Value: service},
			"base_url": &ddbtypes.AttributeValueMemberS{Value: baseURL},
		},
	})
	require.NoError(t, err)
}

func TestResolver_ResolvesRegisteredService(t *testing.T) {
	ctx := context.Background()
	db, cleanup := startDynamoLocal(ctx, t)
	defer cleanup()

	putService(ctx, t, db, "app-pes", "https://pes.example.com/developer")

	resolver := registry.NewDynamoResolver(db, registryTable)
	ep, err := resolver.Resolve(ctx, "app-pes")

	require.NoError(t, err)
	assert.Equal(t, "https://pes.example.com/developer", ep.BaseURL)
}

func TestResolver_NotRegistered(t *testing.T) {
	ctx := context.Background()
	db, cleanup := startDynamoLocal(ctx, t)
	defer cleanup()

	resolver := registry.NewDynamoResolver(db, registryTable)
	_, err := resolver.Resolve(ctx, "does-not-exist")

	assert.ErrorIs(t, err, domain.ErrServiceNotRegistered)
}

func TestCachedResolver_CachesAfterFirstHit(t *testing.T) {
	ctx := context.Background()
	db, cleanup := startDynamoLocal(ctx, t)
	defer cleanup()

	putService(ctx, t, db, "app-pes", "https://pes.example.com/developer")

	cached := registry.NewCachedResolver(registry.NewDynamoResolver(db, registryTable))

	ep1, err := cached.Resolve(ctx, "app-pes")
	require.NoError(t, err)
	assert.Equal(t, "https://pes.example.com/developer", ep1.BaseURL)

	// apaga do Dynamo; se ainda resolver, veio do cache
	_, err = db.DeleteItem(ctx, &dynamodb.DeleteItemInput{
		TableName: aws.String(registryTable),
		Key: map[string]ddbtypes.AttributeValue{
			"service": &ddbtypes.AttributeValueMemberS{Value: "app-pes"},
		},
	})
	require.NoError(t, err)

	ep2, err := cached.Resolve(ctx, "app-pes")
	require.NoError(t, err)
	assert.Equal(t, "https://pes.example.com/developer", ep2.BaseURL, "deveria vir do cache")
}
