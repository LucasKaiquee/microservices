# Microserviços com gRPC

Este projeto implementa uma arquitetura de microserviços em Go utilizando gRPC para comunicação entre serviços. O projeto segue a **arquitetura hexagonal** (ports and adapters) para manter a separação de responsabilidades e facilitar testes e manutenção.

## 📌 Importante: Repositórios Separados

Este projeto está dividido em **dois repositórios no GitHub**:

1. Esse repositório - Contém os três microserviços (Order, Payment, Shipping)
2. **[microservices-proto](https://github.com/LucasKaiquee/microservices-proto)** - Contém as definições Protobuf (.proto) compartilhadas

### Como Clonar Ambos os Repositórios

Para trabalhar com o projeto completo, você precisa clonar **ambos os repositórios** com a estrutura correta:

```bash
# 1. Crie uma pasta para o projeto
mkdir microservices-projeto
cd microservices-projeto

# 2. Clone esse repositório principal

# 3. Clone o repositório de protobuf como um subdiretório
git clone https://github.com/LucasKaiquee/microservices-proto

# 4. Resultado final (estrutura esperada)
microservices-projeto/
├── microservices/
│   ├── order/
│   ├── payment/
│   ├── shipping/
│   ├── init.sql
│   ├── docker-compose.yml
│   └── README.md
└── microservices-proto/
    ├── order/
    ├── payment/
    ├── shipping/
    ├── golang/
    └── run.sh
```

## 📋 Visão Geral

O sistema é composto por três microserviços principais:

### 1. **Serviço de Pedidos (Order Service)**
- Responsável por criar e gerenciar pedidos de compra
- Valida a existência dos produtos no inventário antes de processar o pedido
- Integra-se com o serviço de pagamento para processar transações
- Chamá o serviço de shipping após pagamento bem-sucedido
- **Porta gRPC**: 50051

### 2. **Serviço de Pagamento (Payment Service)**
- Processa pagamentos de pedidos
- Armazena informações de transações
- Valida limite máximo de pagamento (R$ 1000)
- **Porta gRPC**: 50052

### 3. **Serviço de Envio (Shipping Service)**
- Calcula prazos de entrega com base na quantidade de itens
- **Fórmula de cálculo**: Mínimo 1 dia + 1 dia adicional a cada 5 unidades
- Exemplos:
  - 1-5 itens → 1 dia
  - 6-10 itens → 2 dias
  - 11-15 itens → 3 dias
- **Porta gRPC**: 50053

## 🏗️ Arquitetura Hexagonal

Cada microserviço segue este padrão de camadas:

```
internal/
├── application/
│   └── core/
│       ├── api/          # Lógica de negócio
│       └── domain/       # Entidades de domínio
├── adapters/
│   ├── db/               # Adaptador de banco de dados
│   ├── grpc/             # Adaptador gRPC (servidor)
│   └── [service]/        # Adaptadores de clientes (ex: payment, shipping)
└── ports/                # Interfaces (contratos)
```

## 🗄️ Banco de Dados

### Estrutura:
- **Banco "order"**: Contém tabelas de pedidos e produtos
- **Banco "payment"**: Contém tabela de pagamentos
- **Banco "shipping"**: Contém tabela de envios

### Tabelas Principais:

#### Products (Inventário)
```sql
CREATE TABLE products (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    product_code VARCHAR(255) UNIQUE NOT NULL,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    price FLOAT NOT NULL,
    stock INT NOT NULL
);
```

Produtos pré-cadastrados para teste:
- `PROD-001`: Laptop ($1200.00)
- `PROD-002`: Mouse ($25.00)
- `PROD-003`: Keyboard ($100.00)
- `PROD-004`: Monitor ($450.00)
- `PROD-005`: USB-C Cable ($15.00)

## 🚀 Como Executar

### Pré-requisitos:
- Docker e Docker Compose instalados
- Git (para clonar os repositórios)

### Opção 1: Com Docker Compose

```bash
# 1. Navegue até a pasta microservices
cd microservices

# 2. Inicie todos os serviços e banco de dados
docker-compose up -d

# 3. Verifique o status dos containers
docker-compose ps

# 4. Veja os logs de um serviço
docker-compose logs -f order      # Order Service
docker-compose logs -f payment    # Payment Service
docker-compose logs -f shipping   # Shipping Service

# 5. Para parar os serviços
docker-compose down

# 6. Para limpar tudo (incluindo volumes)
docker-compose down -v
```

### Opção 2: Executar Localmente (Desenvolvimento)

#### 1. Regenerar Arquivos Protobuf (se necessário)

Se você alterou algum arquivo `.proto` em `microservices-proto`, regenere os arquivos Go:

```bash
# Navegue para o repositório microservices-proto
cd ../microservices-proto

# Execute o script de geração (se disponível)
./run.sh

# Ou manualmente com protoc:
# Instale as ferramentas
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

# Gere o código para cada serviço
protoc --go_out=./golang --go_opt=paths=source_relative \
  --go-grpc_out=./golang --go-grpc_opt=paths=source_relative \
  order/order.proto

protoc --go_out=./golang --go_opt=paths=source_relative \
  --go-grpc_out=./golang --go-grpc_opt=paths=source_relative \
  payment/payment.proto

protoc --go_out=./golang --go_opt=paths=source_relative \
  --go-grpc_out=./golang --go-grpc_opt=paths=source_relative \
  shipping/shipping.proto

# Volte para o repositório microservices
cd ../microservices
```

#### 2. Iniciar o Banco de Dados
```bash
# Via Docker (apenas MySQL)
docker run -d \
  --name mysql-dev \
  -e MYSQL_ROOT_PASSWORD=root \
  -e MYSQL_DATABASE=order \
  -p 3306:3306 \
  -v ./init.sql:/docker-entrypoint-initdb.d/init.sql \
  mysql:8.0
```

#### 3. Executar cada serviço em um terminal separado

**Terminal 1 - Payment Service:**
```bash
cd microservices/payment
export ENV=development
export APPLICATION_PORT=50052
export DATA_SOURCE_URL="root:root@tcp(127.0.0.1:3306)/payment?charset=utf8mb4&parseTime=True&loc=Local"
go run ./cmd/main.go
```

**Terminal 2 - Shipping Service:**
```bash
cd microservices/shipping
export ENV=development
export APPLICATION_PORT=50053
export DATA_SOURCE_URL="root:root@tcp(127.0.0.1:3306)/shipping?charset=utf8mb4&parseTime=True&loc=Local"
go run ./cmd/main.go
```

**Terminal 3 - Order Service:**
```bash
cd microservices/order
export ENV=development
export APPLICATION_PORT=50051
export DATA_SOURCE_URL="root:root@tcp(127.0.0.1:3306)/order?charset=utf8mb4&parseTime=True&loc=Local"
export PAYMENT_SERVICE_URL="127.0.0.1:50052"
export SHIPPING_SERVICE_URL="127.0.0.1:50053"
go run ./cmd/main.go
```

## 📡 Testando os Serviços

### Exemplos de Requisições:

#### 1. Criar um Pedido
```bash
grpcurl -plaintext \
  -d '{
    "costumer_id": 1,
    "order_items": [
      {"product_code": "PROD-001", "quantity": 2, "unit_price": 1200.00},
      {"product_code": "PROD-002", "quantity": 3, "unit_price": 25.00}
    ],
    "total_price": 2475.00
  }' \
  localhost:50051 \
  Order/Create
```

#### 2. Criar um Pagamento (Direto)
```bash
grpcurl -plaintext \
  -d '{
    "user_id": 1,
    "order_id": 1,
    "total_price": 2475.00
  }' \
  localhost:50052 \
  Payment/Create
```

#### 3. Criar um Envio (Direto)
```bash
grpcurl -plaintext \
  -d '{
    "order_id": 1,
    "items": [
      {"product_code": "PROD-001", "quantity": 2},
      {"product_code": "PROD-002", "quantity": 3}
    ]
  }' \
  localhost:50053 \
  Shipping/Create
```

## ✅ Fluxo Completo de Funcionamento

1. **Cliente cria um pedido (Order Service)**
   - Order Service valida se os produtos existem no banco
   - Se algum produto não existe → retorna erro
   - Se válido → salva o pedido com status "Pending"

2. **Order Service chama Payment Service**
   - Payment Service processa o pagamento
   - Se pagamento falhar → Order status muda para "Canceled"
   - Se pagamento suceder → Order status muda para "Paid"

3. **Order Service chama Shipping Service (apenas após pagamento bem-sucedido)**
   - Shipping Service calcula o prazo de entrega
   - Salva informações de envio no banco
   - Order status muda para "Shipped"

4. **Resposta ao cliente**
   - Order retorna ID do pedido e status final

## 🧪 Tratamento de Erros

O projeto implementa tratamento robusto de erros usando gRPC status codes:

- `NotFound` (404): Produto não encontrado no inventário
- `InvalidArgument` (400): Validações de negócio falharam (ex: pedido com mais de 50 itens)
- `Unavailable` (503): Serviço temporariamente indisponível (com retry automático)
- `DeadlineExceeded` (504): Serviço demorou muito para responder

## 📦 Dependências Principais

- `gorm.io/gorm`: ORM para Go
- `gorm.io/driver/mysql`: Driver MySQL para GORM
- `google.golang.org/grpc`: Framework gRPC
- `google.golang.org/protobuf`: Protocol Buffers
- `github.com/grpc-ecosystem/go-grpc-middleware`: Middlewares gRPC (retry)

## 🔧 Variáveis de Ambiente

### Order Service
- `ENV`: environment (development/production)
- `APPLICATION_PORT`: Porta gRPC (padrão: 50051)
- `DATA_SOURCE_URL`: Connection string MySQL
- `PAYMENT_SERVICE_URL`: URL do serviço de pagamento (ex: payment:50052)
- `SHIPPING_SERVICE_URL`: URL do serviço de shipping (ex: shipping:50053)

### Payment Service
- `ENV`: environment
- `APPLICATION_PORT`: Porta gRPC (padrão: 50052)
- `DATA_SOURCE_URL`: Connection string MySQL

### Shipping Service
- `ENV`: environment
- `APPLICATION_PORT`: Porta gRPC (padrão: 50053)
- `DATA_SOURCE_URL`: Connection string MySQL

## 👨‍💻 Autor

Lucas Kaique

**Última atualização**: Janeiro 2026
