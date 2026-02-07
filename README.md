# Sistema de Gestión y Validación de Documentos Fiscales

Sistema de microservicios empresarial para gestión, validación automática y firma digital de documentos fiscales con cálculo de IGV (18%). Implementado con arquitectura hexagonal, DDD y patrones avanzados de diseño.

## Tabla de Contenidos

1. [Descripción General](#descripción-general)
2. [Arquitectura del Sistema](#arquitectura-del-sistema)
3. [Stack Tecnológico](#stack-tecnológico)
4. [Patrones y Principios](#patrones-y-principios)
5. [Estructura del Proyecto](#estructura-del-proyecto)
6. [Instalación y Configuración](#instalación-y-configuración)
7. [Documentación de la API](#documentación-de-la-api)
8. [Ejemplos de Uso](#ejemplos-de-uso)
9. [Modelo de Datos](#modelo-de-datos)
10. [Flujo de Procesamiento](#flujo-de-procesamiento)
11. [Validaciones](#validaciones)
12. [Seguridad](#seguridad)
13. [Monitoreo y Logs](#monitoreo-y-logs)
14. [Troubleshooting](#troubleshooting)

## Descripción General

Sistema distribuido que automatiza la gestión de documentos fiscales con las siguientes capacidades:

- Creación y gestión de documentos con múltiples items
- Cálculo automático de IGV (18%) por item y totales
- Validación asíncrona de coherencia de montos
- Firma digital con encriptación AES-256
- Trazabilidad completa del ciclo de vida del documento
- API REST con documentación Swagger interactiva

### Componentes Principales

**MS1 - Microservicio de Gestión de Documentos**
- API REST en puerto 5000
- Operaciones CRUD completas
- Publicación de eventos a RabbitMQ
- Persistencia en MongoDB
- Documentación Swagger UI

**MS2 - Microservicio de Validación y Firma**
- Worker asíncrono
- Consumidor de eventos RabbitMQ
- Validación de cálculos de IGV
- Generación de firmas digitales
- Actualización de estado en MongoDB

## Arquitectura del Sistema

### Diagrama de Componentes

```
┌─────────────────┐
│   Cliente HTTP  │
└────────┬────────┘
         │ HTTP REST
         ▼
┌─────────────────────────────────────────────────────────┐
│                    MS1 - API Gateway                     │
│  ┌──────────────────────────────────────────────────┐  │
│  │           Capa de Presentación (HTTP)            │  │
│  │  - Handlers (Gin)                                │  │
│  │  - Swagger UI                                    │  │
│  │  - Validación de entrada                         │  │
│  └──────────────────┬───────────────────────────────┘  │
│                     │                                    │
│  ┌──────────────────▼───────────────────────────────┐  │
│  │         Capa de Aplicación (Use Cases)           │  │
│  │  - CreateDocument                                │  │
│  │  - GetDocument                                   │  │
│  │  - UpdateDocument                                │  │
│  │  - DeleteDocument                                │  │
│  │  - VerifyDocument                                │  │
│  └──────────────────┬───────────────────────────────┘  │
│                     │                                    │
│  ┌──────────────────▼───────────────────────────────┐  │
│  │              Capa de Dominio                      │  │
│  │  Aggregates:                                     │  │
│  │    - Document (Root)                             │  │
│  │  Entities:                                       │  │
│  │    - Item, Validation                            │  │
│  │  Value Objects:                                  │  │
│  │    - DocumentID, RUC, Money, Quantity, Status    │  │
│  │  Events:                                         │  │
│  │    - DocumentCreatedEvent                        │  │
│  └──────────────────┬───────────────────────────────┘  │
│                     │                                    │
│  ┌──────────────────▼───────────────────────────────┐  │
│  │         Capa de Infraestructura                   │  │
│  │  - MongoDBRepository                             │  │
│  │  - RabbitMQPublisher                             │  │
│  └──────────────────┬───────────────────────────────┘  │
└────────────────────┬┴───────────────────────────────────┘
                     │
        ┌────────────┼────────────┐
        │            │            │
        ▼            ▼            ▼
   ┌─────────┐  ┌─────────┐  ┌─────────┐
   │ MongoDB │  │RabbitMQ │  │RabbitMQ │
   │         │  │  Queue  │  │  Queue  │
   └─────────┘  └────┬────┘  └─────────┘
                     │
                     │ Event: DocumentCreated
                     ▼
┌─────────────────────────────────────────────────────────┐
│              MS2 - Validation Worker                     │
│  ┌──────────────────────────────────────────────────┐  │
│  │         RabbitMQ Consumer (Listener)              │  │
│  └──────────────────┬───────────────────────────────┘  │
│                     │                                    │
│  ┌──────────────────▼───────────────────────────────┐  │
│  │         ProcessDocumentUseCase                    │  │
│  └──────────────────┬───────────────────────────────┘  │
│                     │                                    │
│  ┌──────────────────▼───────────────────────────────┐  │
│  │           Domain Services                         │  │
│  │  - ValidationService (IGV 18%)                   │  │
│  │  - SignatureService (AES-256)                    │  │
│  └──────────────────┬───────────────────────────────┘  │
│                     │                                    │
│  ┌──────────────────▼───────────────────────────────┐  │
│  │         MongoDBRepository                         │  │
│  │  - MarkAsValid()                                 │  │
│  │  - MarkAsInvalid()                               │  │
│  └──────────────────┬───────────────────────────────┘  │
└────────────────────┬┴───────────────────────────────────┘
                     │
                     ▼
                ┌─────────┐
                │ MongoDB │
                │ (Update)│
                └─────────┘
```

### Flujo de Comunicación

1. Cliente envía petición HTTP a MS1
2. MS1 procesa y persiste en MongoDB
3. MS1 publica evento a RabbitMQ
4. MS2 consume evento de la cola
5. MS2 valida y firma el documento
6. MS2 actualiza estado en MongoDB

### Características de la Arquitectura

**Desacoplamiento**
- Comunicación asíncrona vía eventos
- Microservicios independientes
- Bases de datos compartidas (patrón Database per Service simplificado)

**Escalabilidad**
- MS1 puede escalar horizontalmente para más requests HTTP
- MS2 puede tener múltiples workers consumiendo la cola
- RabbitMQ maneja el balanceo de carga automáticamente

**Resiliencia**
- Reintentos automáticos en RabbitMQ
- Healthchecks en Docker Compose
- Manejo de errores en cada capa

## Stack Tecnológico

### Lenguaje y Runtime
- **Go 1.21**: Lenguaje principal
  - Compilación estática
  - Concurrencia nativa con goroutines
  - Excelente rendimiento
  - Tipado fuerte

### Base de Datos
- **MongoDB 7.0**: Base de datos NoSQL
  - Esquema flexible para documentos
  - Índices automáticos
  - Consultas eficientes
  - Replicación y sharding ready

### Mensajería
- **RabbitMQ 3.12**: Message broker
  - Protocolo AMQP
  - Garantía de entrega
  - Dead letter queues
  - Management UI en puerto 15672

### Framework Web
- **Gin 1.9.1**: Framework HTTP
  - Alto rendimiento
  - Middleware extensible
  - Validación integrada
  - JSON binding automático

### Documentación
- **Swagger/OpenAPI 3.0**: Documentación interactiva
  - Generación automática desde código
  - UI interactiva para testing
  - Especificación estándar

### Containerización
- **Docker**: Containerización de servicios
- **Docker Compose**: Orquestación local
  - Networking automático
  - Volúmenes persistentes
  - Healthchecks

### Librerías Principales

```go
// MS1
github.com/gin-gonic/gin v1.9.1              // HTTP framework
github.com/google/uuid v1.5.0                // UUID generation
github.com/rabbitmq/amqp091-go v1.9.0        // RabbitMQ client
github.com/swaggo/gin-swagger v1.6.0         // Swagger integration
go.mongodb.org/mongo-driver v1.13.1          // MongoDB driver

// MS2
github.com/rabbitmq/amqp091-go v1.9.0        // RabbitMQ client
go.mongodb.org/mongo-driver v1.13.1          // MongoDB driver
```

## Patrones y Principios Aplicados

### Clean Architecture

Separación en capas concéntricas con dependencias unidireccionales hacia el dominio:

**Capa de Dominio (Núcleo)**
- Entidades y agregados
- Value objects inmutables
- Reglas de negocio puras
- Sin dependencias externas

**Capa de Aplicación**
- Casos de uso (use cases)
- Orquestación de lógica de negocio
- Interfaces (puertos)
- DTOs de entrada/salida

**Capa de Infraestructura (Externa)**
- Implementaciones concretas
- Adaptadores de base de datos
- Adaptadores de mensajería
- Frameworks y librerías

**Capa de Presentación**
- Controladores HTTP
- Serialización JSON
- Validación de entrada
- Manejo de errores HTTP

### Arquitectura Hexagonal (Ports & Adapters)

**Puertos (Interfaces)**
```go
// Puerto de salida - Repositorio
type DocumentRepository interface {
    Save(ctx context.Context, document *aggregates.Document) error
    FindByID(ctx context.Context, id string) (*aggregates.Document, error)
    FindAll(ctx context.Context) ([]*aggregates.Document, error)
    Update(ctx context.Context, document *aggregates.Document) error
    Delete(ctx context.Context, id string) error
}

// Puerto de salida - Event Publisher
type EventPublisher interface {
    PublishDocumentCreated(ctx context.Context, event *events.DocumentCreatedEvent) error
}
```

**Adaptadores (Implementaciones)**
- `MongoDBDocumentRepository`: Adaptador para MongoDB
- `RabbitMQPublisher`: Adaptador para RabbitMQ
- `DocumentHandler`: Adaptador HTTP (Gin)

**Beneficios**
- Testeable: Fácil crear mocks de interfaces
- Intercambiable: Cambiar MongoDB por PostgreSQL sin tocar dominio
- Mantenible: Cambios aislados por capa

### Domain-Driven Design (DDD)

**Agregados (Aggregates)**
```go
// Document es la raíz del agregado
type Document struct {
    id                  *valueobjects.DocumentID
    uuid                string
    issuerRUC           *valueobjects.RUC
    receiverRUC         *valueobjects.RUC
    issuedAt            time.Time
    totalWithoutTaxes   *valueobjects.Money
    totalIGV            *valueobjects.Money
    total               *valueobjects.Money
    items               []*entities.Item
    validation          *entities.Validation
}
```

**Entidades (Entities)**
- `Item`: Línea de detalle del documento
- `Validation`: Estado de validación y firma

**Value Objects (Objetos de Valor)**
- `DocumentID`: ID con formato ABCD-012345678
- `RUC`: Número de RUC con validación
- `Money`: Montos con redondeo a 2 decimales
- `Quantity`: Cantidades positivas
- `ValidationStatus`: Estados válidos del documento

**Características de Value Objects**
```go
// Inmutabilidad
type Money struct {
    amount float64  // privado, no modificable
}

// Validación en construcción
func NewMoney(amount float64) (*Money, error) {
    if amount < 0 {
        return nil, errors.New("amount cannot be negative")
    }
    rounded := math.Round(amount*100) / 100
    return &Money{amount: rounded}, nil
}

// Igualdad por valor
func (m *Money) Equals(other *Money) bool {
    return math.Abs(m.amount-other.amount) < 0.01
}
```

**Domain Services**
- `ValidationService`: Valida coherencia de cálculos
- `SignatureService`: Genera firmas digitales

**Domain Events**
- `DocumentCreatedEvent`: Evento de documento creado

### Principios SOLID

**Single Responsibility Principle (SRP)**
```go
// Cada caso de uso tiene una única responsabilidad
type CreateDocumentUseCase struct {
    repository repositories.DocumentRepository
    publisher  ports.EventPublisher
}

// Solo crea documentos
func (uc *CreateDocumentUseCase) Execute(ctx context.Context, input CreateDocumentInput) (*aggregates.Document, error)
```

**Open/Closed Principle (OCP)**
```go
// Abierto a extensión mediante interfaces
type EventPublisher interface {
    PublishDocumentCreated(ctx context.Context, event *events.DocumentCreatedEvent) error
}

// Cerrado a modificación - nuevos publishers no modifican casos de uso
```

**Liskov Substitution Principle (LSP)**
```go
// Cualquier implementación de DocumentRepository es intercambiable
var repo repositories.DocumentRepository
repo = persistence.NewMongoDBDocumentRepository(db)  // MongoDB
// repo = persistence.NewPostgreSQLRepository(db)    // PostgreSQL (futuro)
```

**Interface Segregation Principle (ISP)**
```go
// Interfaces específicas y cohesivas
type EventPublisher interface {
    PublishDocumentCreated(ctx context.Context, event *events.DocumentCreatedEvent) error
}

// No una interfaz gigante con todos los métodos de mensajería
```

**Dependency Inversion Principle (DIP)**
```go
// Casos de uso dependen de abstracciones (interfaces)
type CreateDocumentUseCase struct {
    repository repositories.DocumentRepository  // Interfaz, no implementación
    publisher  ports.EventPublisher             // Interfaz, no implementación
}

// Inyección de dependencias en construcción
func NewCreateDocumentUseCase(
    repository repositories.DocumentRepository,
    publisher ports.EventPublisher,
) *CreateDocumentUseCase
```

### Patrones de Diseño Adicionales

**Repository Pattern**
- Abstracción de persistencia
- Operaciones CRUD encapsuladas
- Independencia de tecnología de BD

**Factory Pattern**
```go
// Creación controlada de value objects
func NewDocumentID() (*DocumentID, error) {
    // Lógica de generación
    return &DocumentID{value: value}, nil
}
```

**Strategy Pattern**
- `ValidationService`: Estrategia de validación intercambiable
- `SignatureService`: Estrategia de firma intercambiable

**Event-Driven Architecture**
- Comunicación asíncrona
- Desacoplamiento temporal
- Escalabilidad horizontal

**CQRS (Simplificado)**
- Separación de comandos (Create, Update, Delete)
- Separación de queries (Get, List)
- Optimización independiente

## Estructura del Proyecto

```
.
├── docker-compose.yml          # Orquestación de servicios
├── Makefile                    # Comandos útiles
├── README.md                   # Este archivo
├── .gitignore
│
├── ms1/                        # Microservicio de Gestión
│   ├── Dockerfile
│   ├── go.mod
│   ├── go.sum
│   │
│   ├── cmd/
│   │   └── api/
│   │       ├── main.go         # Punto de entrada
│   │       └── docs/           # Swagger docs (generado)
│   │
│   └── internal/
│       ├── domain/             # Capa de Dominio
│       │   ├── aggregates/
│       │   │   └── document.go              # Agregado raíz
│       │   ├── entities/
│       │   │   ├── item.go                  # Entidad Item
│       │   │   └── validation.go            # Entidad Validation
│       │   ├── valueobjects/
│       │   │   ├── document_id.go           # VO: ID documento
│       │   │   ├── ruc.go                   # VO: RUC
│       │   │   ├── money.go                 # VO: Dinero
│       │   │   ├── quantity.go              # VO: Cantidad
│       │   │   └── validation_status.go     # VO: Estado
│       │   ├── repositories/
│       │   │   └── document_repository.go   # Interfaz repositorio
│       │   └── events/
│       │       └── document_created_event.go # Evento dominio
│       │
│       ├── application/        # Capa de Aplicación
│       │   ├── usecases/
│       │   │   ├── create_document_usecase.go
│       │   │   ├── get_document_usecase.go
│       │   │   ├── list_documents_usecase.go
│       │   │   ├── update_document_usecase.go
│       │   │   ├── delete_document_usecase.go
│       │   │   └── verify_document_usecase.go
│       │   └── ports/
│       │       └── event_publisher.go       # Puerto salida
│       │
│       └── infrastructure/     # Capa de Infraestructura
│           ├── persistence/
│           │   └── mongodb_document_repository.go  # Adaptador MongoDB
│           ├── messaging/
│           │   └── rabbitmq_publisher.go           # Adaptador RabbitMQ
│           └── http/
│               ├── router.go                       # Configuración rutas
│               ├── swagger_handler.go
│               └── handlers/
│                   ├── document_handler.go         # Controlador HTTP
│                   └── response_mapper.go          # Mapeo respuestas
│
└── ms2/                        # Microservicio de Validación
    ├── Dockerfile
    ├── go.mod
    ├── go.sum
    │
    ├── cmd/
    │   └── worker/
    │       └── main.go         # Punto de entrada worker
    │
    └── internal/
        ├── domain/
        │   ├── services/
        │   │   ├── validation_service.go    # Servicio validación IGV
        │   │   └── signature_service.go     # Servicio firma digital
        │   └── valueobjects/
        │       └── document_data.go         # DTO documento
        │
        ├── application/
        │   └── usecases/
        │       └── process_document_usecase.go  # Caso de uso principal
        │
        └── infrastructure/
            ├── persistence/
            │   └── mongodb_repository.go        # Repositorio MongoDB
            └── messaging/
                └── rabbitmq_consumer.go         # Consumidor RabbitMQ
```

### Convenciones de Código

**Nomenclatura**
- Paquetes: lowercase sin guiones bajos
- Tipos exportados: PascalCase
- Funciones/métodos exportados: PascalCase
- Variables privadas: camelCase
- Constantes: PascalCase o UPPER_CASE

**Organización**
- Un tipo principal por archivo
- Archivos nombrados según el tipo que contienen
- Tests en archivos `*_test.go`

**Comentarios**
- Código autoexplicativo sin comentarios innecesarios
- Documentación Swagger en handlers
- Comentarios solo para lógica compleja

## Instalación y Configuración

### Prerrequisitos

- Docker 20.10+
- Docker Compose 2.0+
- (Opcional) Make para comandos simplificados
- (Opcional) curl para testing

### Instalación Rápida

```bash
# Clonar repositorio
git clone <repository-url>
cd efact

# Levantar todos los servicios
docker-compose up --build

# O usando Make
make up
```

### Servicios Disponibles

Una vez iniciado, los servicios estarán disponibles en:

| Servicio | URL | Descripción |
|----------|-----|-------------|
| API REST | http://localhost:5000 | Endpoints de documentos |
| Swagger UI | http://localhost:5000/swagger/index.html | Documentación interactiva |
| RabbitMQ Management | http://localhost:15672 | Panel de administración |
| MongoDB | localhost:27017 | Base de datos |

**Credenciales RabbitMQ**
- Usuario: `admin`
- Password: `admin123`

### Variables de Entorno

**MS1 (API)**
```bash
MONGO_URI=mongodb://mongodb:27017          # URI de MongoDB
MONGO_DATABASE=documents_db                # Nombre de la base de datos
RABBITMQ_URI=amqp://admin:admin123@rabbitmq:5672/  # URI de RabbitMQ
SERVER_PORT=5000                           # Puerto del servidor HTTP
```

**MS2 (Worker)**
```bash
MONGO_URI=mongodb://mongodb:27017          # URI de MongoDB
MONGO_DATABASE=documents_db                # Nombre de la base de datos
RABBITMQ_URI=amqp://admin:admin123@rabbitmq:5672/  # URI de RabbitMQ
PRIVATE_KEY=your-secret-key                # Clave para firma digital
```

### Comandos Make Disponibles

```bash
make build          # Construir imágenes Docker
make up             # Levantar servicios
make down           # Detener servicios
make clean          # Detener y eliminar volúmenes
make logs-ms1       # Ver logs de MS1
make logs-ms2       # Ver logs de MS2
make restart        # Reiniciar servicios
make test-create    # Crear documento de prueba
make test-list      # Listar documentos
```

### Verificación de Instalación

```bash
# Verificar que todos los contenedores estén corriendo
docker-compose ps

# Debería mostrar:
# ms1_documents    running    0.0.0.0:5000->5000/tcp
# ms2_validation   running
# mongodb          running    0.0.0.0:27017->27017/tcp
# rabbitmq         running    0.0.0.0:5672->5672/tcp, 0.0.0.0:15672->15672/tcp

# Verificar salud de la API
curl http://localhost:5000/documents

# Debería retornar: []
```

## Documentación de la API

### Swagger UI (Recomendado)

La forma más fácil de explorar y probar la API es mediante Swagger UI:

```
http://localhost:5000/swagger/index.html
```

Swagger UI proporciona:
- Documentación interactiva de todos los endpoints
- Esquemas de request/response
- Posibilidad de ejecutar requests directamente
- Ejemplos de uso
- Códigos de respuesta HTTP

### Endpoints Disponibles

| Método | Endpoint | Descripción |
|--------|----------|-------------|
| POST | `/documents` | Crear nuevo documento |
| GET | `/documents` | Listar todos los documentos |
| GET | `/documents/{id}` | Obtener documento por ID |
| PUT | `/documents/{id}` | Actualizar documento |
| DELETE | `/documents/{id}` | Eliminar documento |
| POST | `/documents/verify` | Verificar firma de documento |

### Esquemas de Datos

**CreateDocumentRequest**
```json
{
  "issuer_ruc": "string (11 dígitos)",
  "receiver_ruc": "string (11 dígitos)",
  "items": [
    {
      "description": "string",
      "unit_price": "number (> 0)",
      "quantity": "integer (> 0)"
    }
  ]
}
```

**DocumentResponse**
```json
{
  "id": "ABCD-012345678",
  "uuid": "550e8400-e29b-41d4-a716-446655440000",
  "issuer_ruc": "20123456789",
  "receiver_ruc": "20987654321",
  "issued_at": "2026-02-07T10:30:00Z",
  "total_without_taxes": 3000.00,
  "total_igv": 540.00,
  "total": 3540.00,
  "items": [
    {
      "description": "Laptop HP",
      "unit_price": 1500.00,
      "quantity": 2,
      "total_price": 3000.00,
      "igv_total": 540.00
    }
  ],
  "validation": {
    "validated_at": "2026-02-07T10:30:05Z",
    "signature": "base64-encoded-signature",
    "status": "Válido"
  }
}
```

### Códigos de Respuesta HTTP

| Código | Descripción |
|--------|-------------|
| 200 | OK - Operación exitosa |
| 201 | Created - Recurso creado exitosamente |
| 204 | No Content - Eliminación exitosa |
| 400 | Bad Request - Datos de entrada inválidos |
| 404 | Not Found - Recurso no encontrado |
| 500 | Internal Server Error - Error del servidor |

## Ejemplos de Uso

### 1. Crear Documento

**Request:**
```bash
curl -X POST http://localhost:5000/documents \
  -H "Content-Type: application/json" \
  -d '{
    "issuer_ruc": "20123456789",
    "receiver_ruc": "20987654321",
    "items": [
      {
        "description": "Laptop HP Pavilion 15",
        "unit_price": 1500.00,
        "quantity": 2
      },
      {
        "description": "Mouse Logitech MX Master",
        "unit_price": 50.00,
        "quantity": 5
      }
    ]
  }'
```

**Response (201 Created):**
```json
{
  "id": "XYZW-123456789",
  "uuid": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
  "issuer_ruc": "20123456789",
  "receiver_ruc": "20987654321",
  "issued_at": "2026-02-07T10:30:00.123Z",
  "total_without_taxes": 3250.00,
  "total_igv": 585.00,
  "total": 3835.00,
  "items": [
    {
      "description": "Laptop HP Pavilion 15",
      "unit_price": 1500.00,
      "quantity": 2,
      "total_price": 3000.00,
      "igv_total": 540.00
    },
    {
      "description": "Mouse Logitech MX Master",
      "unit_price": 50.00,
      "quantity": 5,
      "total_price": 250.00,
      "igv_total": 45.00
    }
  ],
  "validation": {
    "status": "Pendiente"
  }
}
```

**Nota:** El documento se crea con estado "Pendiente". MS2 lo procesará asíncronamente en segundos.

### 2. Listar Documentos

**Request:**
```bash
curl http://localhost:5000/documents
```

**Response (200 OK):**
```json
[
  {
    "id": "XYZW-123456789",
    "uuid": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
    "issuer_ruc": "20123456789",
    "receiver_ruc": "20987654321",
    "issued_at": "2026-02-07T10:30:00.123Z",
    "total_without_taxes": 3250.00,
    "total_igv": 585.00,
    "total": 3835.00,
    "items": [...],
    "validation": {
      "validated_at": "2026-02-07T10:30:05.456Z",
      "signature": "dGVzdC1zaWduYXR1cmUtYmFzZTY0",
      "status": "Válido"
    }
  }
]
```

### 3. Obtener Documento Específico

**Request:**
```bash
curl http://localhost:5000/documents/XYZW-123456789
```

**Response (200 OK):**
```json
{
  "id": "XYZW-123456789",
  "uuid": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
  ...
}
```

**Error (404 Not Found):**
```json
{
  "error": "document not found"
}
```

### 4. Actualizar Documento

**Request:**
```bash
curl -X PUT http://localhost:5000/documents/XYZW-123456789 \
  -H "Content-Type: application/json" \
  -d '{
    "issuer_ruc": "20123456789",
    "receiver_ruc": "20999888777",
    "items": [
      {
        "description": "Producto Actualizado",
        "unit_price": 200.00,
        "quantity": 3
      }
    ]
  }'
```

**Response (200 OK):**
```json
{
  "id": "XYZW-123456789",
  "uuid": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
  "receiver_ruc": "20999888777",
  "total_without_taxes": 600.00,
  "total_igv": 108.00,
  "total": 708.00,
  ...
}
```

### 5. Eliminar Documento

**Request:**
```bash
curl -X DELETE http://localhost:5000/documents/XYZW-123456789
```

**Response (204 No Content):**
```
(Sin contenido)
```

### 6. Verificar Documento (Opcional)

**Request:**
```bash
curl -X POST http://localhost:5000/documents/verify \
  -H "Content-Type: application/json" \
  -d '{
    "uuid": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
    "signature": "dGVzdC1zaWduYXR1cmUtYmFzZTY0",
    "document": {
      "issuer_ruc": "20123456789",
      "receiver_ruc": "20987654321",
      "items": [...]
    }
  }'
```

**Response (200 OK):**
```json
{
  "valid": true
}
```

### Ejemplos con Errores

**Error de Validación (400 Bad Request):**
```bash
curl -X POST http://localhost:5000/documents \
  -H "Content-Type: application/json" \
  -d '{
    "issuer_ruc": "123",
    "receiver_ruc": "456",
    "items": []
  }'
```

**Response:**
```json
{
  "error": "RUC must be 11 digits"
}
```

**RUC Inválido:**
```json
{
  "error": "RUC must be 11 digits"
}
```

**Items Vacíos:**
```json
{
  "error": "Key: 'CreateDocumentRequest.Items' Error:Field validation for 'Items' failed on the 'min' tag"
}
```

**Precio Negativo:**
```json
{
  "error": "amount cannot be negative"
}
```

### Testing con Scripts

**Crear múltiples documentos:**
```bash
#!/bin/bash
for i in {1..5}; do
  curl -X POST http://localhost:5000/documents \
    -H "Content-Type: application/json" \
    -d "{
      \"issuer_ruc\": \"20123456789\",
      \"receiver_ruc\": \"20987654321\",
      \"items\": [{
        \"description\": \"Producto $i\",
        \"unit_price\": $((100 * i)),
        \"quantity\": $i
      }]
    }"
  echo ""
  sleep 1
done
```

**Monitorear creación y validación:**
```bash
#!/bin/bash
# Crear documento
RESPONSE=$(curl -s -X POST http://localhost:5000/documents \
  -H "Content-Type: application/json" \
  -d '{
    "issuer_ruc": "20123456789",
    "receiver_ruc": "20987654321",
    "items": [{
      "description": "Test Product",
      "unit_price": 100.00,
      "quantity": 1
    }]
  }')

# Extraer ID
DOC_ID=$(echo $RESPONSE | jq -r '.id')
echo "Documento creado: $DOC_ID"

# Esperar validación
echo "Esperando validación..."
for i in {1..10}; do
  sleep 1
  STATUS=$(curl -s http://localhost:5000/documents/$DOC_ID | jq -r '.validation.status')
  echo "Estado: $STATUS"
  if [ "$STATUS" != "Pendiente" ]; then
    break
  fi
done
```
```bash
POST /documents
Content-Type: application/json

{
  "issuer_ruc": "20123456789",
  "receiver_ruc": "20987654321",
  "items": [
    {
      "description": "Producto A",
      "unit_price": 100.00,
      "quantity": 2
    }
  ]
}
```

### Listar Documentos
```bash
GET /documents
```

### Obtener Documento
```bash
GET /documents/{id}
```

### Actualizar Documento
```bash
PUT /documents/{id}
Content-Type: application/json

{
  "issuer_ruc": "20123456789",
  "receiver_ruc": "20987654321",
  "items": [...]
}
```

### Eliminar Documento
```bash
DELETE /documents/{id}
```

### Verificar Documento
```bash
POST /documents/verify
Content-Type: application/json

{
  "uuid": "documento-uuid",
  "signature": "firma-base64",
  "document": {...}
}
```

## Modelo de Datos

### Documento
- ID Documento: Formato ABCD-012345678
- UUID: Generado automáticamente
- RUC Emisor: 11 dígitos
- RUC Receptor: 11 dígitos
- Fecha y hora de emisión
- Monto total sin impuestos
- IGV total (18%)
- Monto total
- Items (array)
- Validación

### Item
- Descripción
- Precio unitario
- Cantidad
- Precio total
- IGV total

### Validación
- Fecha y hora de validación
- Firma (encriptada con AES)
- Estado: Válido, Inválido, Pendiente

## Flujo de Validación

1. MS1 recibe solicitud de creación de documento
2. MS1 calcula totales y crea documento con estado "Pendiente"
3. MS1 persiste documento en MongoDB
4. MS1 publica evento "DocumentCreatedEvent" en RabbitMQ
5. MS2 consume evento de la cola
6. MS2 valida cálculos de IGV (18%)
7. Si es válido: MS2 genera hash SHA-256 y lo encripta con AES
8. MS2 actualiza documento en MongoDB con firma y estado
9. Si es inválido: MS2 marca documento como "Inválido"

## Validaciones Implementadas

- RUC: 11 dígitos numéricos
- Cantidad: Mayor a 0
- Precios: No negativos, redondeo a 2 decimales
- Cálculo de items: precio_total = precio_unitario * cantidad
- IGV por item: igv = precio_total * 0.18
- Total sin impuestos: suma de precios totales de items
- IGV total: suma de IGV de items
- Total general: total_sin_impuestos + igv_total

## Seguridad

- Firma digital mediante encriptación AES-256
- Hash SHA-256 del documento original
- Clave privada configurable mediante variable de entorno
- Validación de integridad de documentos

## Variables de Entorno

### MS1
- MONGO_URI: URI de conexión a MongoDB
- MONGO_DATABASE: Nombre de la base de datos
- RABBITMQ_URI: URI de conexión a RabbitMQ
- SERVER_PORT: Puerto del servidor HTTP

### MS2
- MONGO_URI: URI de conexión a MongoDB
- MONGO_DATABASE: Nombre de la base de datos
- RABBITMQ_URI: URI de conexión a RabbitMQ
- PRIVATE_KEY: Clave privada para firma digital

## Detener Servicios

```bash
docker-compose down
```

Para eliminar volúmenes:
```bash
docker-compose down -v
```


## Modelo de Datos

### Documento (Document)

Agregado raíz que representa un documento fiscal completo.

**Campos:**

| Campo | Tipo | Descripción | Ejemplo |
|-------|------|-------------|---------|
| id | DocumentID | Identificador único formato ABCD-012345678 | "XYZW-123456789" |
| uuid | string | UUID v4 para referencias externas | "550e8400-e29b-41d4-a716-446655440000" |
| issuer_ruc | RUC | RUC del emisor (11 dígitos) | "20123456789" |
| receiver_ruc | RUC | RUC del receptor (11 dígitos) | "20987654321" |
| issued_at | timestamp | Fecha y hora de emisión | "2026-02-07T10:30:00Z" |
| total_without_taxes | Money | Suma de precios totales de items | 3000.00 |
| total_igv | Money | Suma de IGV de todos los items | 540.00 |
| total | Money | Total general (sin impuestos + IGV) | 3540.00 |
| items | []Item | Lista de items del documento | [...] |
| validation | Validation | Estado de validación y firma | {...} |

### Cálculos de Ejemplo

**Escenario:** 2 Laptops a $1500 c/u + 5 Mouses a $50 c/u

**Item 1 - Laptop:**
```
unit_price = 1500.00
quantity = 2
total_price = 1500.00 * 2 = 3000.00
igv_total = 3000.00 * 0.18 = 540.00
```

**Item 2 - Mouse:**
```
unit_price = 50.00
quantity = 5
total_price = 50.00 * 5 = 250.00
igv_total = 250.00 * 0.18 = 45.00
```

**Totales del Documento:**
```
total_without_taxes = 3000.00 + 250.00 = 3250.00
total_igv = 540.00 + 45.00 = 585.00
total = 3250.00 + 585.00 = 3835.00
```


## Flujo de Procesamiento

### Flujo Completo de Creación y Validación

```
1. Cliente HTTP
   │
   │ POST /documents
   │ {issuer_ruc, receiver_ruc, items}
   ▼
2. MS1 - DocumentHandler
   │ Valida entrada
   │ Convierte a DTOs
   ▼
3. MS1 - CreateDocumentUseCase
   │ Crea value objects
   │ Crea entidades Item
   │ Calcula totales automáticamente
   │ Crea agregado Document
   ▼
4. MS1 - MongoDBRepository
   │ Persiste documento
   │ Estado: "Pendiente"
   ▼
5. MS1 - RabbitMQPublisher
   │ Publica DocumentCreatedEvent
   │ Queue: "document.created"
   ▼
6. RabbitMQ
   │ Almacena mensaje
   │ Espera consumidor
   ▼
7. MS2 - RabbitMQConsumer
   │ Consume mensaje
   │ Deserializa evento
   ▼
8. MS2 - ProcessDocumentUseCase
   │ Orquesta validación y firma
   ▼
9. MS2 - ValidationService
   │ Valida cálculos de items
   │ Valida totales generales
   │ Verifica IGV 18%
   ▼
10. ¿Válido?
    │
    ├─ SÍ ──────────────────┐
    │                       │
    │                       ▼
    │              MS2 - SignatureService
    │                │ Genera hash SHA-256
    │                │ Encripta con AES-256
    │                │ Codifica en base64
    │                ▼
    │              MS2 - MongoDBRepository
    │                │ UPDATE documento
    │                │ SET validation.status = "Válido"
    │                │ SET validation.signature = "..."
    │                │ SET validation.validated_at = NOW()
    │                ▼
    │              Documento Válido
    │
    └─ NO ──────────────────┐
                            │
                            ▼
                   MS2 - MongoDBRepository
                     │ UPDATE documento
                     │ SET validation.status = "Inválido"
                     │ SET validation.validated_at = NOW()
                     ▼
                   Documento Inválido
```

### Tiempos de Procesamiento

| Etapa | Tiempo Estimado |
|-------|-----------------|
| Creación en MS1 | < 100ms |
| Persistencia MongoDB | < 50ms |
| Publicación RabbitMQ | < 10ms |
| Consumo por MS2 | < 1s |
| Validación | < 50ms |
| Firma digital | < 100ms |
| Actualización MongoDB | < 50ms |
| **Total** | **~1-2 segundos** |

### Estados del Documento

```
┌─────────────┐
│  Pendiente  │ ← Estado inicial al crear
└──────┬──────┘
       │
       │ MS2 procesa
       │
       ▼
   ┌───────┐
   │¿Válido?│
   └───┬───┘
       │
   ┌───┴───┐
   │       │
   ▼       ▼
┌──────┐ ┌──────────┐
│Válido│ │ Inválido │ ← Estados finales
└──────┘ └──────────┘
```

## Validaciones

### Validaciones en MS1 (Creación)

**Validaciones de Entrada:**
```go
// RUC
- Exactamente 11 dígitos
- Solo caracteres numéricos
- No vacío

// Items
- Al menos 1 item
- Descripción no vacía
- Precio unitario > 0
- Cantidad > 0

// Cálculos automáticos
- total_price = unit_price * quantity
- igv_total = total_price * 0.18
- Redondeo a 2 decimales
```

**Ejemplo de Validación:**
```bash
# Request inválido
curl -X POST http://localhost:5000/documents \
  -d '{"issuer_ruc":"123","items":[]}'

# Response 400
{
  "error": "RUC must be 11 digits"
}
```

### Validaciones en MS2 (Procesamiento)

**Validación de Cálculos:**
```go
Para cada item:
  1. Verificar: item.total_price == item.unit_price * item.quantity
  2. Verificar: item.igv_total == item.total_price * 0.18
  3. Tolerancia: ±0.01 (por redondeo)

Para el documento:
  1. Verificar: doc.total_without_taxes == Σ(item.total_price)
  2. Verificar: doc.total_igv == Σ(item.igv_total)
  3. Verificar: doc.total == doc.total_without_taxes + doc.total_igv
```

**Casos de Invalidación:**
- Precio total de item no coincide con unit_price * quantity
- IGV de item no es 18% del precio total
- Total sin impuestos no es suma de precios de items
- Total IGV no es suma de IGV de items
- Total general no es suma de total sin impuestos + IGV

**Ejemplo de Documento Inválido:**
```json
{
  "items": [
    {
      "unit_price": 100.00,
      "quantity": 2,
      "total_price": 150.00,  // ❌ Debería ser 200.00
      "igv_total": 27.00      // ❌ Debería ser 36.00
    }
  ]
}
```

## Seguridad

### Firma Digital

**Algoritmo:**
1. Serializar documento a JSON
2. Generar hash SHA-256 del JSON
3. Encriptar hash con AES-256-CFB
4. Codificar resultado en base64

**Implementación:**
```go
// 1. Hash del documento
docBytes := json.Marshal(document)
hash := sha256.Sum256(docBytes)
hashStr := hex.EncodeToString(hash[:])

// 2. Encriptación AES
key := sha256.Sum256([]byte(privateKey))  // Clave de 32 bytes
block := aes.NewCipher(key[:])
iv := random(aes.BlockSize)               // Vector de inicialización
stream := cipher.NewCFBEncrypter(block, iv)
ciphertext := stream.XORKeyStream(plaintext)

// 3. Codificación base64
signature := base64.StdEncoding.EncodeToString(ciphertext)
```

**Características:**
- Clave privada configurable vía variable de entorno
- Vector de inicialización aleatorio por firma
- Firma única por documento
- No reversible sin clave privada

### Configuración de Seguridad

**Clave Privada (MS2):**
```bash
# En producción, usar clave fuerte
PRIVATE_KEY=tu-clave-secreta-muy-larga-y-compleja-aqui

# Generar clave aleatoria
openssl rand -base64 32
```

**Recomendaciones:**
- Cambiar clave por defecto en producción
- Rotar claves periódicamente
- Almacenar claves en secrets manager
- No commitear claves en repositorio

### Verificación de Firma

**Endpoint:** `POST /documents/verify`

**Proceso:**
1. Obtener documento de BD por UUID
2. Comparar firma almacenada con firma recibida
3. Verificar estado de validación
4. Retornar resultado

**Limitaciones Actuales:**
- No se verifica el hash del documento recibido
- Solo compara firmas almacenadas
- Implementación simplificada para demo

## Monitoreo y Logs

### Logs de MS1

```bash
# Ver logs en tiempo real
docker logs -f ms1_documents

# Logs típicos
2026/02/07 10:30:00 Server starting on port 5000
2026/02/07 10:30:00 Swagger UI available at http://localhost:5000/swagger/index.html
2026/02/07 10:30:15 [GIN] 2026/02/07 - 10:30:15 | 201 | 45.123ms | 172.18.0.1 | POST "/documents"
```

### Logs de MS2

```bash
# Ver logs en tiempo real
docker logs -f ms2_validation

# Logs típicos
2026/02/07 10:30:00 Worker started successfully
2026/02/07 10:30:00 Consumer started, waiting for messages...
2026/02/07 10:30:15 Processing document: a1b2c3d4-e5f6-7890-abcd-ef1234567890
2026/02/07 10:30:15 Document processed successfully: a1b2c3d4-e5f6-7890-abcd-ef1234567890
```

### RabbitMQ Management UI

Acceder a: `http://localhost:15672`

**Credenciales:**
- Usuario: `admin`
- Password: `admin123`

**Métricas Disponibles:**
- Mensajes en cola
- Tasa de publicación
- Tasa de consumo
- Mensajes no confirmados
- Conexiones activas

### MongoDB

```bash
# Conectar a MongoDB
docker exec -it mongodb mongosh

# Ver documentos
use documents_db
db.documents.find().pretty()

# Contar por estado
db.documents.aggregate([
  { $group: { _id: "$validation.status", count: { $sum: 1 } } }
])

# Documentos recientes
db.documents.find().sort({issued_at: -1}).limit(10)
```

### Healthchecks

**MS1:**
```bash
curl http://localhost:5000/documents
# 200 OK = Servicio saludable
```

**RabbitMQ:**
```bash
curl -u admin:admin123 http://localhost:15672/api/healthchecks/node
```

**MongoDB:**
```bash
docker exec mongodb mongosh --eval "db.adminCommand('ping')"
```

## Troubleshooting

### Problema: MS1 no inicia

**Síntomas:**
```
Error: Failed to connect to MongoDB
```

**Solución:**
```bash
# Verificar que MongoDB esté corriendo
docker-compose ps mongodb

# Ver logs de MongoDB
docker logs mongodb

# Reiniciar servicios
docker-compose restart
```

### Problema: MS2 no procesa documentos

**Síntomas:**
- Documentos quedan en estado "Pendiente"
- No hay logs en MS2

**Diagnóstico:**
```bash
# Ver logs de MS2
docker logs ms2_validation

# Verificar cola en RabbitMQ
# Ir a http://localhost:15672 → Queues → document.created
# Verificar mensajes pendientes
```

**Solución:**
```bash
# Reiniciar MS2
docker-compose restart ms2

# Verificar conexión a RabbitMQ
docker logs ms2_validation | grep "RabbitMQ"
```

### Problema: Error 400 al crear documento

**Síntomas:**
```json
{"error": "RUC must be 11 digits"}
```

**Causa:** RUC inválido

**Solución:**
```bash
# Usar RUC de 11 dígitos
curl -X POST http://localhost:5000/documents \
  -H "Content-Type: application/json" \
  -d '{
    "issuer_ruc": "20123456789",  # ✓ 11 dígitos
    "receiver_ruc": "20987654321", # ✓ 11 dígitos
    "items": [...]
  }'
```

### Problema: Swagger no carga

**Síntomas:**
```
Internal Server Error doc.json
```

**Solución:**
```bash
# Reconstruir con generación de docs
docker-compose down
docker-compose up --build

# Verificar que docs se generaron
docker exec ms1_documents ls -la /root/docs
```

### Problema: Documentos marcados como "Inválido"

**Causa:** Cálculos incorrectos en items

**Diagnóstico:**
```bash
# Ver documento
curl http://localhost:5000/documents/XYZW-123456789

# Verificar cálculos manualmente
# total_price debe ser unit_price * quantity
# igv_total debe ser total_price * 0.18
```

**Nota:** Si creas documentos mediante la API, los cálculos son automáticos y siempre correctos. Solo serían inválidos si se modifican directamente en MongoDB.

### Comandos Útiles

```bash
# Ver todos los contenedores
docker-compose ps

# Ver logs de todos los servicios
docker-compose logs -f

# Reiniciar todo
docker-compose restart

# Limpiar y empezar de cero
docker-compose down -v
docker-compose up --build

# Ejecutar comando en contenedor
docker exec -it ms1_documents sh

# Ver uso de recursos
docker stats
```

### Contacto y Soporte

Para reportar issues o contribuir al proyecto, por favor crear un issue en el repositorio.
