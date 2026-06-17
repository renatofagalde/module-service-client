package registry

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	ddbtypes "github.com/aws/aws-sdk-go-v2/service/dynamodb/types"

	"github.com/renatofagalde/module-service-client/pkg/domain"
)

// dynamoResolver le a service-registry. PK = "service" (S).
type dynamoResolver struct {
	db    *dynamodb.Client
	table string
}

func NewDynamoResolver(db *dynamodb.Client, table string) domain.Resolver {
	return &dynamoResolver{db: db, table: table}
}

type registryItem struct {
	Service string `dynamodbav:"service"`
	BaseURL string `dynamodbav:"base_url"`
}

func (r *dynamoResolver) Resolve(ctx context.Context, service string) (domain.Endpoint, error) {
	out, err := r.db.GetItem(ctx, &dynamodb.GetItemInput{
		TableName: aws.String(r.table),
		Key: map[string]ddbtypes.AttributeValue{
			"service": &ddbtypes.AttributeValueMemberS{Value: service},
		},
	})
	if err != nil {
		return domain.Endpoint{}, fmt.Errorf("%w: %v", domain.ErrResolve, err)
	}
	if out.Item == nil {
		return domain.Endpoint{}, fmt.Errorf("%w: %s", domain.ErrServiceNotRegistered, service)
	}

	var item registryItem
	if err := attributevalue.UnmarshalMap(out.Item, &item); err != nil {
		return domain.Endpoint{}, fmt.Errorf("%w: %v", domain.ErrResolve, err)
	}
	if item.BaseURL == "" {
		return domain.Endpoint{}, fmt.Errorf("%w: %s", domain.ErrServiceNotRegistered, service)
	}

	return domain.Endpoint{Service: service, BaseURL: item.BaseURL}, nil
}
