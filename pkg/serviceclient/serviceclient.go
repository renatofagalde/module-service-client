package serviceclient

import (
	"context"
	"os"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"

	"github.com/renatofagalde/module-service-client/internal/registry"
	"github.com/renatofagalde/module-service-client/internal/transport"
	"github.com/renatofagalde/module-service-client/pkg/application"
)

const defaultTable = "service-registry"

// New monta o Client com um aws.Config ja carregado e o nome da tabela.
// Util pra testes (cfg apontando pro dynamodb-local) e injecao explicita.
func New(cfg aws.Config, table string) *application.Client {
	if table == "" {
		table = defaultTable
	}
	db := dynamodb.NewFromConfig(cfg)
	resolver := registry.NewCachedResolver(registry.NewDynamoResolver(db, table))
	caller := transport.NewHTTPCaller(nil)
	return application.NewClient(resolver, caller)
}

// NewFromEnv carrega tudo do ambiente: credenciais da execution role, regiao
// do AWS_REGION e, em local, endpoint do LocalStack via AWS_ENDPOINT_URL_DYNAMODB.
// O consumidor nao passa config. Crie UMA instancia no boot e compartilhe.
func NewFromEnv(ctx context.Context) (*application.Client, error) {
	cfg, err := awsconfig.LoadDefaultConfig(ctx)
	if err != nil {
		return nil, err
	}
	table := os.Getenv("SERVICE_REGISTRY_TABLE")
	if table == "" {
		table = defaultTable
	}
	return New(cfg, table), nil
}
