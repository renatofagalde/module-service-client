# module-service-client

Client Go genérico para chamadas síncronas entre microserviços. Ele resolve o host do serviço alvo numa tabela DynamoDB (`service-registry`), guarda o resultado em memória e dispara a chamada HTTP encaminhando o token e o correlation-id da requisição original.

O caso de uso típico é um serviço precisar consultar outro em tempo de request (leitura disparada por usuário vivo), sem cada serviço reimplementar resolução de URL, timeout, propagação de auth e logging.

## Como funciona

1. O serviço pede `Call(ctx, "app-pes", req, meta)`.
2. O módulo resolve `app-pes` na tabela `service-registry` e recebe a `base_url`.
3. A resolução é cacheada em memória. A partir do segundo acesso ao mesmo serviço, não há mais leitura no DynamoDB até o processo reciclar.
4. O módulo monta a URL final (`base_url` + `path`), encaminha os headers do `Meta` e executa a chamada com timeout.

## Características

- Resolução de host via DynamoDB `service-registry` (PK `service`, atributo `base_url`).
- Cache em memória, lazy e que não cacheia erro. Uma instância criada no boot e compartilhada funciona como singleton.
- Encaminha `Authorization`, `X-Correlation-ID`, `X-Company-ID` e `X-User-ID`.
- Separação de erros: `ErrServiceNotRegistered` e `ErrResolve` na resolução, `ErrServiceUnavailable` no transporte (timeout, conexão). Status 5xx do alvo volta como `Response` normal, a decisão de regra fica com o consumidor.
- Sem configuração no consumidor via `NewFromEnv`: credenciais vêm da execution role, região do `AWS_REGION` e, em local, o endpoint do LocalStack via `AWS_ENDPOINT_URL_DYNAMODB`.
- Clean Architecture: contratos em `domain`, caso de uso em `application`, implementações Dynamo e HTTP escondidas em `internal`.

## Estrutura

```
pkg/
  domain/          contratos (Resolver, Caller), tipos e erros
  application/     Client (usecase)
  serviceclient/   fachada: New e NewFromEnv
internal/
  registry/        resolver DynamoDB + cache
  transport/       caller HTTP
scripts/
  registry-set.sh  registra/atualiza uma URL na service-registry
tests/e2e/         testes (Testcontainers + httptest)
```

## Importando em outro projeto

```bash
go get github.com/renatofagalde/module-service-client
```

No boot da aplicação, crie uma instância e compartilhe. É o singleton, o cache vive nela:

```go
import (
    "context"

    sc "github.com/renatofagalde/module-service-client/pkg/serviceclient"
    "github.com/renatofagalde/module-service-client/pkg/domain"
)

client, err := sc.NewFromEnv(ctx)
if err != nil {
    // trata
}
```

Fazendo uma chamada. O `path` é dono do consumidor, o módulo só resolve o host:

```go
resp, err := client.Call(ctx, "app-pes",
    domain.Request{
        Method: "POST",
        Path:   "/pes/persons/batch",
        Body:   body,
    },
    domain.Meta{
        Authorization: authorizationHeader, // o token da requisicao que entrou
        CorrelationID: correlationID,
        CompanyID:     companyID,
        UserID:        userID,
    },
)
if err != nil {
    // ErrServiceUnavailable     -> alvo fora, trate como fail-closed (5xx)
    // ErrServiceNotRegistered   -> servico nao esta na registry
    return err
}

var out struct {
    Found    []PersonDTO `json:"found"`
    NotFound []string    `json:"not_found"`
}
if err := resp.DecodeJSON(&out); err != nil {
    return err
}
// regra do consumidor: not_found nao-vazio -> recusa o write
```

## A tabela service-registry

Uma tabela DynamoDB por ambiente, com chave de partição `service` (String) e o atributo `base_url`. Cada item mapeia o nome de um serviço para a URL base dele naquele ambiente:

```
service   = "app-pes"
base_url  = "https://<api-id>.execute-api.us-east-1.amazonaws.com/developer"
```

Como cada ambiente é uma conta AWS separada, qual tabela o serviço lê em runtime é decidido por onde ele roda. Não há ambiente embutido no código nem na chave.

## Registrando URLs

Use o `registry-set.sh`. Ele grava ou atualiza um serviço na tabela sem você precisar decorar o comando do DynamoDB:

```bash
./scripts/registry-set.sh <dev|prd> <service> <base_url>
```

Exemplo, registrando o app-pes em dev:

```bash
./scripts/registry-set.sh dev app-pes https://<api-id>.execute-api.us-east-1.amazonaws.com/developer
```

Saída:

```
[dev] app-pes -> https://<api-id>.execute-api.us-east-1.amazonaws.com/developer
```

### O que é o parâmetro dev|prd

Ele seleciona o ambiente alvo, e isso define o profile da AWS CLI usado e, por consequência, a conta e a tabela que recebem o registro:

- `dev` usa o profile `api-dev`, conta `235494XXXXXX`.
- `prd` usa o profile `api-prd`, conta `108782XXXXXX`.

Cada conta tem a sua própria tabela `service-registry`. Então `dev` grava na tabela da conta de desenvolvimento e `prd` na de produção. O parâmetro é o ambiente, nada além disso.

Guarde a `base_url` sem barra no final. O módulo monta a URL final de forma limpa, evitando barra dupla e o redirect 307 do API Gateway.

### Conferindo o que foi gravado

Item completo, mostra `service` e `base_url`:

```bash
aws dynamodb get-item --table-name service-registry --profile api-dev --region us-east-1 \
  --key '{"service":{"S":"app-pes"}}'
```

Só a `base_url`, em texto puro:

```bash
aws dynamodb get-item --table-name service-registry --profile api-dev --region us-east-1 \
  --key '{"service":{"S":"app-pes"}}' \
  --query 'Item.base_url.S' --output text
```

## IAM

O serviço que importa o módulo precisa de permissão de leitura na tabela. Adicione `dynamodb:GetItem` no ARN da `service-registry` ao role da Lambda consumidora:

```
arn:aws:dynamodb:us-east-1:235494806410:table/service-registry   (dev)
arn:aws:dynamodb:us-east-1:108782091697:table/service-registry   (prd)
```

## Local

Para apontar pro DynamoDB do LocalStack ou dynamodb-local, defina a variável antes de subir a aplicação:

```bash
export AWS_ENDPOINT_URL_DYNAMODB=http://localhost:4566
```

O SDK respeita isso sozinho, o módulo não precisa de código extra.

## Testes

```bash
go test ./tests/e2e/... -v
```

Os testes do resolver usam Testcontainers e sobem um container `amazon/dynamodb-local`, então o Docker precisa estar de pé. Os testes do caller usam `httptest` e não precisam de Docker.
