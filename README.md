# Belajar Pemrograman GO

# ROADMAP BELAJAR GO (GOLANG)

## Dari Pemula hingga Mahir — Go Backend & Fullstack Engineering

**Target:** Beginner → Intermediate → Advanced → Production-Ready  
**Durasi:** 12 Bulan  
**Alokasi waktu:** 7–10 jam per minggu  
**Bahasa:** Go (Golang)  
**Fokus:** Backend Engineering, Fullstack Development, Software Architecture, dan Production Engineering.

---

# 1. Tujuan Pembelajaran

Setelah menyelesaikan roadmap ini, target kemampuan yang ingin dicapai adalah:

1. Memahami bahasa pemrograman Go secara fundamental.
2. Mampu menulis kode Go yang idiomatis, efisien, dan mudah dipelihara.
3. Memahami memory management, pointers, interfaces, dan concurrency.
4. Mampu membangun REST API dan backend application menggunakan Go.
5. Mampu mengelola database relasional dan NoSQL.
6. Mampu menerapkan Clean Architecture dan Domain-Driven Design (DDD).
7. Mampu membangun sistem asynchronous processing dan distributed services.
8. Mampu melakukan unit testing, integration testing, dan performance testing.
9. Mampu melakukan deployment aplikasi Go ke production.
10. Mampu mengintegrasikan Go dengan React dan Flutter.
11. Mampu menggunakan framework Go, termasuk Laravel Go, tanpa kehilangan pemahaman terhadap Go fundamental.

# 2. Gambaran Roadmap

| Fase | Materi                                    | Durasi   |
| ---- | ----------------------------------------- | -------- |
| 1    | Programming Fundamentals & Go Environment | 2 minggu |
| 2    | Go Language Fundamentals                  | 4 minggu |
| 3    | Intermediate Go                           | 4 minggu |
| 4    | Advanced Go & Concurrency                 | 4 minggu |
| 5    | Software Engineering & Architecture       | 4 minggu |
| 6    | Database Engineering                      | 4 minggu |
| 7    | Backend Development & REST API            | 6 minggu |
| 8    | Advanced Backend Engineering              | 6 minggu |
| 9    | Testing & Quality Engineering             | 3 minggu |
| 10   | DevOps & Production Deployment            | 3 minggu |
| 11   | Fullstack Integration                     | 6 minggu |
| 12   | Advanced Projects & Professional Skills   | 4 minggu |

Total: sekitar 52 minggu.

---

# FASE 1 — Programming Fundamentals & Go Environment

**Durasi: Minggu 1–2**

## 1.1. Mengenal Go

Pelajari:

- Sejarah dan tujuan pengembangan Go.
- Karakteristik Go.
- Compiled language.
- Static typing.
- Garbage collection.
- Go compiler.
- Go runtime.
- Perbedaan Go dengan PHP, JavaScript, dan Dart.
- Kapan menggunakan Go.

## 1.2. Development Environment

Persiapkan:

- Go SDK.
- Visual Studio Code atau GoLand.
- Go extension.
- Git.
- Terminal Linux.
- Debugger.
- Go Playground.

Pelajari perintah dasar:

```bash
go version
go env
go help
go run
go build
go install
go test
go fmt
go vet
```

## 1.3. Go Modules

Pelajari:

- Go workspace.
- Go modules.
- `go.mod`.
- `go.sum`.
- Package management.
- Import packages.
- External dependencies.

Praktik:

```bash
mkdir belajar-go
cd belajar-go

go mod init example.com/belajar-go

go run .
```

## 1.4. Program Pertama

Pelajari struktur program Go:

```go
package main

import "fmt"

func main() {
    fmt.Println("Hello, Go!")
}
```

Pahami:

- Package declaration.
- Import.
- Entry point.
- Function.
- Statement.
- Comments.
- Exported dan unexported identifiers.

### Project Fase 1

Buat aplikasi CLI sederhana:

- Hello World.
- Kalkulator.
- Konversi mata uang.
- Konversi temperatur.
- Program menghitung luas bangun datar.

**Target kelulusan:**

- [ ] Dapat menginstal dan mengonfigurasi Go.
- [ ] Memahami cara menjalankan program Go.
- [ ] Memahami Go Modules.
- [ ] Dapat membuat program CLI sederhana.
- [ ] Memahami perbedaan proses compile dan run.

---

# FASE 2 — Go Language Fundamentals

**Durasi: Minggu 3–6**

Fase ini merupakan fondasi utama. Jangan terburu-buru masuk ke framework.

## 2.1. Variables & Constants

Pelajari:

- Variable declaration.
- Short variable declaration.
- Constants.
- Zero values.
- Type inference.
- Multiple variable declaration.
- Scope.

Contoh:

```go
package main

import "fmt"

func main() {
    var name string = "Saiful"
    age := 30

    const version = "1.0.0"

    fmt.Println(name, age, version)
}
```

## 2.2. Data Types

Pelajari:

- Boolean.
- String.
- Integer.
- Unsigned integer.
- Floating-point.
- Complex numbers.
- Byte.
- Rune.
- Type conversion.
- Type assertion.

Pahami perbedaan `byte` dan `rune`, terutama ketika bekerja dengan teks Unicode.

## 2.3. Operators

Pelajari:

- Arithmetic operators.
- Comparison operators.
- Logical operators.
- Assignment operators.
- Bitwise operators.
- Increment dan decrement.

## 2.4. Control Structures

Pelajari:

- `if`.
- `else`.
- `switch`.
- `for`.
- `range`.
- `break`.
- `continue`.
- `goto` (cukup memahami penggunaannya).

Perhatikan bahwa Go menggunakan `for` sebagai struktur perulangan utama.

## 2.5. Arrays, Slices & Maps

Pelajari secara mendalam:

**Arrays**

- Fixed length.
- Array declaration.
- Array iteration.
- Array comparison.

**Slices**

- Slice declaration.
- Length dan capacity.
- Append.
- Copy.
- Slicing.
- Nil slice.
- Slice backing array.
- Memory behavior.

**Maps**

- Map declaration.
- Insert dan update.
- Delete.
- Lookup.
- Map iteration.
- Zero-value behavior.

## 2.6. Functions

Pelajari:

- Function declaration.
- Parameters.
- Return values.
- Multiple return values.
- Named return values.
- Variadic functions.
- Anonymous functions.
- Closures.
- Recursive functions.
- First-class functions.

Contoh:

```go
func calculate(a, b float64) (float64, error) {
    if b == 0 {
        return 0, errors.New("division by zero")
    }

    return a / b, nil
}
```

## 2.7. Structs & Methods

Pelajari:

- Struct declaration.
- Struct fields.
- Struct initialization.
- Nested structs.
- Struct embedding.
- Struct tags.
- Methods.
- Pointer receivers.
- Value receivers.

## 2.8. Pointers

Pelajari:

- Memory address.
- Pointer declaration.
- Address operator `&`.
- Dereference operator `*`.
- Nil pointers.
- Pointer receivers.
- Pointer semantics.

Pahami perbedaan pointer di Go dengan reference dan object handling di PHP.

## 2.9. Error Handling

Pelajari:

- Error interface.
- `errors.New`.
- `fmt.Errorf`.
- Error wrapping.
- `errors.Is`.
- `errors.As`.
- Custom errors.
- Error propagation.

Go tidak menggunakan exception handling seperti PHP. Pola utamanya adalah mengembalikan error secara eksplisit.

## 2.10. Defer, Panic & Recover

Pelajari:

- `defer`.
- Execution order.
- `panic`.
- `recover`.
- Resource cleanup.
- Kapan panic layak digunakan.

### Project Fase 2

Buat aplikasi CLI **Inventory Management**.

Fitur:

- Tambah produk.
- Edit produk.
- Hapus produk.
- Cari produk.
- Daftar produk.
- Kategori produk.
- Perhitungan stok.
- Perhitungan nilai persediaan.

Gunakan slice dan map terlebih dahulu tanpa database.

**Target kelulusan:**

- [ ] Memahami tipe data Go.
- [ ] Mampu menggunakan struct dan methods.
- [ ] Memahami pointers.
- [ ] Mampu menggunakan slices dan maps.
- [ ] Mampu membuat fungsi dengan multiple return values.
- [ ] Memahami explicit error handling.
- [ ] Mampu membuat aplikasi CLI sederhana.

---

# FASE 3 — Intermediate Go

**Durasi: Minggu 7–10**

## 3.1. Interfaces

Pelajari:

- Interface declaration.
- Implicit interface implementation.
- Interface composition.
- Empty interface (`any`).
- Type assertion.
- Type switch.
- Interface embedding.
- Nil interface pitfalls.
- Interface design principles.

Contoh:

```go
type ProductRepository interface {
    FindByID(id string) (*Product, error)
    Create(product *Product) error
}
```

Pahami bagaimana interface digunakan untuk abstraction dan dependency inversion.

## 3.2. Generics

Pelajari:

- Type parameters.
- Type constraints.
- Generic functions.
- Generic types.
- Comparable constraint.
- Type sets.
- Generic interfaces.

Contoh:

```go
func Contains[T comparable](items []T, target T) bool {
    for _, item := range items {
        if item == target {
            return true
        }
    }

    return false
}
```

Pelajari kapan generics berguna dan kapan interface biasa lebih sederhana.

## 3.3. Packages

Pelajari:

- Package organization.
- Package naming.
- Import aliases.
- Internal packages.
- Visibility.
- Initialization.
- Package dependency management.
- Avoiding cyclic dependencies.

## 3.4. Standard Library

Kenali package penting berikut:

| Package         | Kegunaan                |
| --------------- | ----------------------- |
| `fmt`           | Formatting              |
| `strings`       | String manipulation     |
| `strconv`       | Type conversion         |
| `time`          | Date dan time           |
| `math`          | Mathematical operations |
| `sort`          | Sorting                 |
| `slices`        | Slice operations        |
| `maps`          | Map operations          |
| `encoding/json` | JSON                    |
| `os`            | Operating system        |
| `io`            | Input/output            |
| `bufio`         | Buffered I/O            |
| `path/filepath` | File paths              |
| `net/url`       | URL parsing             |
| `regexp`        | Regular expressions     |
| `log/slog`      | Structured logging      |

## 3.5. File Handling

Pelajari:

- Create files.
- Read files.
- Write files.
- Delete files.
- Directory handling.
- File permissions.
- Buffered reading.
- CSV processing.
- JSON file processing.

## 3.6. JSON & Serialization

Pelajari:

- Marshal.
- Unmarshal.
- Struct tags.
- JSON validation.
- Custom marshaling.
- Custom unmarshaling.
- Omitempty.
- Unknown fields.

## 3.7. Reflection

Pelajari:

- `reflect.Type`.
- `reflect.Value`.
- Struct field inspection.
- Tags inspection.
- Dynamic values.
- Reflection limitations.

Tidak perlu terlalu sering menggunakan reflection. Pahami konsepnya dan kapan penggunaannya dibutuhkan.

### Project Fase 3

Buat aplikasi **Product Catalog CLI** dengan:

- Generic utility functions.
- Interface abstraction.
- JSON persistence.
- CSV export.
- File import.
- Custom error types.
- Package separation.

**Target kelulusan:**

- [ ] Memahami interface dan implicit implementation.
- [ ] Memahami generics.
- [ ] Dapat mengorganisasi package.
- [ ] Mampu menggunakan standard library.
- [ ] Mampu membaca dan menulis JSON.
- [ ] Mampu melakukan file processing.
- [ ] Memahami reflection.

---

# FASE 4 — Advanced Go & Concurrency

**Durasi: Minggu 11–14**

Salah satu alasan utama mempelajari Go adalah kemampuan menangani concurrency secara efisien.

## 4.1. Concurrency Fundamentals

Pahami perbedaan:

- Concurrency.
- Parallelism.
- Sequential execution.
- CPU-bound tasks.
- I/O-bound tasks.
- Goroutine scheduling.

## 4.2. Goroutines

Pelajari:

- Goroutine declaration.
- Goroutine lifecycle.
- Goroutine scheduling.
- Goroutine leaks.
- Synchronization.

Contoh:

```go
go func() {
    fmt.Println("Running concurrently")
}()
```

## 4.3. Channels

Pelajari:

- Channel declaration.
- Buffered channels.
- Unbuffered channels.
- Send dan receive.
- Channel closing.
- Range over channels.
- Select statement.
- Directional channels.

## 4.4. Synchronization

Pelajari:

- `sync.Mutex`.
- `sync.RWMutex`.
- `sync.WaitGroup`.
- `sync.Once`.
- `sync.Cond`.
- `sync.Map`.
- `sync/atomic`.

## 4.5. Context

Pelajari:

- Context propagation.
- Context cancellation.
- Timeout.
- Deadline.
- Context values.
- Request lifecycle.
- Graceful cancellation.

## 4.6. Concurrency Patterns

Pelajari:

- Worker pool.
- Fan-out.
- Fan-in.
- Pipeline.
- Producer-consumer.
- Rate limiting.
- Semaphore.
- Bounded concurrency.

## 4.7. Race Condition & Deadlock

Pelajari:

- Race conditions.
- Data races.
- Deadlocks.
- Goroutine leaks.
- Shared memory.
- Race detector.
- Lock contention.

Gunakan:

```bash
go test -race ./...
```

## 4.8. Go Memory Model

Pelajari:

- Stack dan heap.
- Escape analysis.
- Garbage collector.
- Allocation behavior.
- Memory profiling.
- Synchronization guarantees.
- Happens-before relationships.

### Project Fase 4

Buat aplikasi **Concurrent File Processor**.

Fitur:

- Membaca banyak file secara bersamaan.
- Memproses data menggunakan worker pool.
- Menghitung total data.
- Menghasilkan laporan.
- Menggunakan channels.
- Menggunakan context cancellation.
- Menghindari race conditions.

**Target kelulusan:**

- [ ] Memahami goroutines.
- [ ] Memahami channels.
- [ ] Mampu menggunakan mutex dan wait groups.
- [ ] Mampu menggunakan context.
- [ ] Mampu membangun worker pool.
- [ ] Memahami race conditions dan deadlocks.
- [ ] Mampu menggunakan race detector.

---

# FASE 5 — Software Engineering & Architecture

**Durasi: Minggu 15–18**

Fase ini sangat penting untuk membangun aplikasi berukuran menengah hingga besar.

## 5.1. Software Design Principles

Pelajari:

- SOLID.
- DRY.
- KISS.
- YAGNI.
- Separation of Concerns.
- Dependency Inversion.
- Composition over Inheritance.
- Encapsulation.
- Cohesion dan coupling.

Jangan menerapkan SOLID secara mekanis. Sesuaikan dengan karakteristik Go.

## 5.2. Clean Architecture

Pelajari:

- Entities.
- Use Cases.
- Interface Adapters.
- Infrastructure.
- Dependency Rule.
- Dependency Injection.
- Ports and Adapters.

## 5.3. Domain-Driven Design

Pelajari:

- Domain.
- Subdomain.
- Bounded Context.
- Entity.
- Value Object.
- Aggregate.
- Aggregate Root.
- Repository.
- Domain Service.
- Application Service.
- Domain Events.
- Ubiquitous Language.

## 5.4. Design Patterns

Pelajari pola yang relevan:

- Factory.
- Strategy.
- Adapter.
- Decorator.
- Observer.
- Repository.
- Unit of Work.
- Dependency Injection.
- Functional Options.
- Middleware.

Pahami bahwa Go lebih mengutamakan composition daripada inheritance.

## 5.5. Project Structure

Pelajari:

- Standard Go project layout.
- `cmd`.
- `internal`.
- `pkg`.
- Domain-oriented packages.
- Feature-oriented packages.
- Configuration management.
- Dependency boundaries.

Contoh struktur:

```text
application/
├── cmd/
│   └── api/
│       └── main.go
│
├── internal/
│   ├── domain/
│   │   ├── product/
│   │   ├── customer/
│   │   └── sale/
│   │
│   ├── application/
│   │   ├── product/
│   │   ├── customer/
│   │   └── sale/
│   │
│   ├── infrastructure/
│   │   ├── database/
│   │   ├── cache/
│   │   └── logging/
│   │
│   └── interfaces/
│       └── http/
│           ├── handlers/
│           ├── middleware/
│           └── routes/
│
├── migrations/
├── tests/
├── go.mod
└── go.sum
```

## 5.6. Configuration Management

Pelajari:

- Environment variables.
- Configuration struct.
- Configuration validation.
- Secrets management.
- Development configuration.
- Production configuration.

### Project Fase 5

Buat **Modular Monolith POS Domain**.

Implementasikan:

- Product domain.
- Customer domain.
- Sale domain.
- Inventory domain.
- Repository interfaces.
- Use cases.
- Entities.
- Value Objects.
- Domain events.

Belum perlu membuat HTTP API. Fokus pada domain dan application logic.

**Target kelulusan:**

- [ ] Memahami Clean Architecture.
- [ ] Memahami DDD.
- [ ] Mampu merancang domain.
- [ ] Mampu mengelola dependency.
- [ ] Mampu menentukan batas antar-package.
- [ ] Mampu membuat modular monolith.

---

# FASE 6 — Database Engineering

**Durasi: Minggu 19–22**

## 6.1. Database Fundamentals

Pelajari:

- Relational database.
- Primary key.
- Foreign key.
- Unique constraints.
- Indexes.
- Normalization.
- Transactions.
- ACID.
- Isolation levels.
- Query optimization.

## 6.2. SQL

Kuasai:

- SELECT.
- INSERT.
- UPDATE.
- DELETE.
- JOIN.
- GROUP BY.
- HAVING.
- Subqueries.
- CTE.
- Window functions.
- Transactions.
- Index optimization.

## 6.3. Go Database Integration

Pelajari:

- `database/sql`.
- Database drivers.
- Connection pooling.
- Prepared statements.
- Query execution.
- Query scanning.
- Transaction management.
- Context-aware queries.
- SQL injection prevention.

## 6.4. Database Tools

Pelajari:

- `sqlc`.
- `pgx`.
- `goose`.
- MySQL driver.
- PostgreSQL driver.

Pahami perbedaan ORM dan SQL-first approach.

Jangan hanya mengandalkan ORM. Kemampuan menulis dan mengoptimalkan SQL tetap penting.

## 6.5. Database Advanced

Pelajari:

- Transaction isolation.
- Optimistic locking.
- Pessimistic locking.
- Deadlock handling.
- Database indexing.
- Query profiling.
- Pagination.
- Cursor pagination.
- Connection pool tuning.

## 6.6. Redis

Pelajari:

- Redis data types.
- Strings.
- Hashes.
- Lists.
- Sets.
- Sorted sets.
- TTL.
- Caching strategies.
- Cache invalidation.
- Distributed locks.
- Pub/Sub.

### Project Fase 6

Implementasikan database pada POS domain:

- Product.
- Customer.
- Unit.
- Sale.
- Sale details.
- Inventory movements.

Persyaratan:

- Database migration.
- Repository implementation.
- Transaction handling.
- SQL optimization.
- Unit testing repository.
- Data consistency.

**Target kelulusan:**

- [ ] Mampu mengintegrasikan Go dengan MySQL.
- [ ] Mampu menggunakan PostgreSQL.
- [ ] Memahami database/sql.
- [ ] Memahami transaction dan isolation.
- [ ] Mampu menggunakan SQLC atau query builder.
- [ ] Mampu menggunakan Redis.
- [ ] Mampu melakukan query optimization.

---

# FASE 7 — Backend Development & REST API

**Durasi: Minggu 23–28**

## 7.1. HTTP Fundamentals

Pelajari:

- HTTP protocol.
- HTTP methods.
- HTTP status codes.
- Headers.
- Cookies.
- Request body.
- Response body.
- Content types.
- CORS.
- HTTPS.
- HTTP caching.

## 7.2. Go HTTP Server

Kuasai:

- `net/http`.
- HTTP Handler.
- HandlerFunc.
- ServeMux.
- Request.
- ResponseWriter.
- Middleware.
- HTTP Server configuration.
- Graceful shutdown.

## 7.3. Routing

Pelajari:

- Standard library routing.
- Route parameters.
- Route groups.
- Middleware chains.
- Route naming conventions.

Framework routing yang dapat dipelajari:

- Chi.
- Gin.
- Echo.

Mulailah dari `net/http`, kemudian pelajari satu router pihak ketiga.

## 7.4. REST API Design

Pelajari:

- REST principles.
- Resource naming.
- CRUD endpoints.
- Request validation.
- Response structure.
- Error response.
- Pagination.
- Sorting.
- Filtering.
- Search.
- Versioning.
- Idempotency.

## 7.5. Authentication & Authorization

Pelajari:

- Authentication.
- Authorization.
- Password hashing.
- bcrypt.
- Argon2.
- JWT.
- Refresh tokens.
- Session authentication.
- RBAC.
- Permission-based authorization.
- OAuth 2.0.
- OpenID Connect.

## 7.6. Middleware

Buat middleware untuk:

- Authentication.
- Authorization.
- Request logging.
- Request ID.
- CORS.
- Rate limiting.
- Recovery.
- Request timeout.
- IP restrictions.

## 7.7. API Documentation

Pelajari:

- OpenAPI.
- Swagger UI.
- API schema.
- Request/response definitions.
- API contract.
- Code generation.

### Project Fase 7

Bangun **POS REST API**.

Modul:

- Authentication.
- User management.
- Role dan permissions.
- Product management.
- Category management.
- Customer management.
- Sales transaction.
- Inventory.
- Reporting.

Persyaratan:

- RESTful API.
- Request validation.
- Consistent response format.
- Authentication.
- Authorization.
- Pagination.
- Filtering.
- Database transactions.
- API documentation.

**Target kelulusan:**

- [ ] Mampu membangun REST API menggunakan Go.
- [ ] Mampu membuat middleware.
- [ ] Mampu membuat authentication.
- [ ] Mampu menerapkan RBAC.
- [ ] Mampu membuat dokumentasi OpenAPI.
- [ ] Mampu menangani request dan response secara konsisten.

---

# FASE 8 — Advanced Backend Engineering

**Durasi: Minggu 29–34**

## 8.1. Asynchronous Processing

Pelajari:

- Background workers.
- Job queues.
- Producer-consumer.
- Retry strategies.
- Exponential backoff.
- Dead-letter queues.
- Job scheduling.
- Idempotent jobs.

## 8.2. Message Brokers

Pelajari konsep:

- Message queues.
- Pub/Sub.
- Event-driven architecture.
- Message delivery guarantees.
- Consumer groups.
- Message acknowledgment.

Teknologi:

- RabbitMQ.
- Apache Kafka.

Tidak harus mempelajari keduanya sekaligus. Mulai dengan RabbitMQ, kemudian pelajari Kafka jika kebutuhan project mengarah ke event streaming.

## 8.3. gRPC

Pelajari:

- Protocol Buffers.
- Service definitions.
- RPC methods.
- Unary RPC.
- Server streaming.
- Client streaming.
- Bidirectional streaming.
- Interceptors.
- gRPC error handling.

## 8.4. WebSocket & Realtime

Pelajari:

- WebSocket protocol.
- Connection management.
- Heartbeat.
- Reconnection.
- Broadcasting.
- Room management.
- Concurrent connections.
- Realtime event delivery.

## 8.5. Microservices

Pelajari:

- Monolith vs modular monolith.
- Microservices architecture.
- Service boundaries.
- API Gateway.
- Service discovery.
- Inter-service communication.
- Distributed transactions.
- Saga pattern.
- Circuit breaker.
- Retry dan timeout.
- Eventual consistency.

Pahami bahwa microservices bukan selalu solusi terbaik. Mulai dari modular monolith dan pisahkan service jika ada alasan arsitektural yang jelas.

## 8.6. Performance Engineering

Pelajari:

- CPU profiling.
- Memory profiling.
- Benchmarking.
- Allocation profiling.
- Garbage collection tuning.
- pprof.
- Load testing.
- Latency.
- Throughput.
- Bottleneck analysis.

### Project Fase 8

Kembangkan POS Backend dengan:

- Background job untuk laporan.
- Queue untuk notifikasi.
- WebSocket untuk realtime sales updates.
- Redis caching.
- RabbitMQ untuk asynchronous messaging.
- gRPC untuk komunikasi antarservice.
- Performance monitoring.

**Target kelulusan:**

- [ ] Mampu membangun background workers.
- [ ] Mampu mengintegrasikan message broker.
- [ ] Memahami gRPC.
- [ ] Mampu membuat WebSocket server.
- [ ] Memahami event-driven architecture.
- [ ] Memahami microservices.
- [ ] Mampu melakukan performance profiling.

---

# FASE 9 — Testing & Quality Engineering

**Durasi: Minggu 35–37**

## 9.1. Unit Testing

Pelajari:

- `testing` package.
- Test functions.
- Table-driven tests.
- Subtests.
- Test helpers.
- Assertions.
- Test coverage.

## 9.2. Mocking

Pelajari:

- Interface-based mocking.
- Test doubles.
- Stubs.
- Fakes.
- Dependency injection for testing.

## 9.3. Integration Testing

Pelajari:

- Database integration tests.
- HTTP integration tests.
- External dependency testing.
- Docker-based test environments.
- Test fixtures.

## 9.4. Advanced Testing

Pelajari:

- Benchmark tests.
- Fuzz testing.
- Race detection.
- Property-based testing.
- Contract testing.
- End-to-end testing.

## 9.5. Code Quality

Kuasai:

- `gofmt`.
- `go vet`.
- `staticcheck`.
- `golangci-lint`.
- Code review.
- Test coverage analysis.

### Project Fase 9

Buat testing suite untuk seluruh POS Backend.

Target:

- Domain unit tests.
- Application use case tests.
- Repository integration tests.
- HTTP handler tests.
- Authentication tests.
- Concurrency tests.
- Benchmark tests.

**Target kelulusan:**

- [ ] Mampu membuat unit tests.
- [ ] Mampu membuat integration tests.
- [ ] Memahami mocking.
- [ ] Mampu melakukan benchmarking.
- [ ] Mampu menggunakan race detector.
- [ ] Mampu menerapkan static analysis.

---

# FASE 10 — DevOps & Production Deployment

**Durasi: Minggu 38–40**

## 10.1. Linux Fundamentals

Pelajari:

- Linux filesystem.
- File permissions.
- Process management.
- Environment variables.
- Shell scripting.
- System services.
- Networking.
- SSH.
- Firewall.

## 10.2. Docker

Pelajari:

- Docker images.
- Containers.
- Dockerfile.
- Multi-stage builds.
- Docker Compose.
- Container networking.
- Volumes.
- Container security.

## 10.3. CI/CD

Pelajari:

- Git workflows.
- GitHub Actions.
- Automated tests.
- Automated builds.
- Deployment pipelines.
- Environment management.
- Release management.

## 10.4. Reverse Proxy

Pelajari:

- Nginx.
- Reverse proxy.
- TLS/SSL.
- HTTPS.
- Load balancing.
- Upstream configuration.

## 10.5. Observability

Pelajari:

- Structured logging.
- Metrics.
- Distributed tracing.
- OpenTelemetry.
- Prometheus.
- Grafana.
- Error tracking.
- Health checks.
- Readiness dan liveness checks.

## 10.6. Production Security

Pelajari:

- Secrets management.
- TLS.
- Input validation.
- SQL injection prevention.
- Rate limiting.
- Authentication security.
- Authorization security.
- Dependency vulnerability scanning.
- Secure configuration.

### Project Fase 10

Deploy POS Backend ke Linux VPS.

Persyaratan:

- Dockerized application.
- MySQL atau PostgreSQL.
- Redis.
- Nginx.
- HTTPS.
- CI/CD.
- Automated testing.
- Centralized logging.
- Monitoring.
- Database backup.

**Target kelulusan:**

- [ ] Mampu melakukan deployment Go.
- [ ] Mampu menggunakan Docker.
- [ ] Mampu mengonfigurasi Nginx.
- [ ] Mampu mengatur CI/CD.
- [ ] Mampu menerapkan HTTPS.
- [ ] Mampu melakukan monitoring.
- [ ] Mampu mengelola aplikasi production.

---

# FASE 11 — Fullstack Integration

**Durasi: Minggu 41–46**

Pada tahap ini, gunakan seluruh kemampuan yang sudah dipelajari.

## 11.1. React Integration

Pelajari:

- REST API integration.
- Fetch API.
- Axios.
- TypeScript.
- Authentication flow.
- Token management.
- API error handling.
- Pagination.
- File uploads.
- WebSocket integration.
- State management.

## 11.2. Flutter Integration

Pelajari:

- HTTP client.
- Dio.
- REST API integration.
- JSON serialization.
- Authentication.
- Token refresh.
- Secure storage.
- Error handling.
- File uploads.
- WebSocket.
- Offline handling.

## 11.3. API Contract

Pelajari:

- OpenAPI specification.
- API schema.
- Request DTO.
- Response DTO.
- Error contract.
- API versioning.
- Generated API clients.

## 11.4. Authentication Across Platforms

Rancang satu authentication system yang dapat digunakan oleh:

- React Web.
- Flutter Android.
- Flutter iOS.
- Go Backend.

Pahami perbedaan penggunaan cookie-based sessions dan token-based authentication.

## 11.5. Realtime Integration

Implementasikan:

- Realtime sales updates.
- Inventory updates.
- Notification.
- User activity.
- WebSocket connection management.

### Project Fase 11

Bangun **Fullstack POS Application**.

Arsitektur:

```text
pos-system/
│
├── backend/
│   └── Go
│
├── frontend/
│   └── React + TypeScript
│
├── mobile/
│   └── Flutter + Dart
│
├── infrastructure/
│   ├── docker/
│   └── nginx/
│
└── documentation/
    └── openapi/
```

Fitur aplikasi:

1. Authentication.
2. User management.
3. Role dan permissions.
4. Product management.
5. Category management.
6. Customer management.
7. Inventory management.
8. Sales transaction.
9. Payment management.
10. Reporting.
11. Realtime notifications.
12. Activity logs.

**Target kelulusan:**

- [ ] Go API dapat digunakan React.
- [ ] Go API dapat digunakan Flutter.
- [ ] Authentication berjalan di kedua platform.
- [ ] API contract terdokumentasi.
- [ ] Realtime notification berjalan.
- [ ] Aplikasi dapat digunakan melalui deployment production.

---

# FASE 12 — Advanced Projects & Professional Skills

**Durasi: Minggu 47–52**

Fase terakhir bertujuan meningkatkan kemampuan dari sekadar backend developer menjadi software engineer yang mampu merancang dan mengembangkan sistem secara menyeluruh.

## 12.1. Advanced Go Topics

Pelajari:

- Go runtime internals.
- Scheduler.
- Garbage collector internals.
- Memory model.
- Escape analysis.
- Advanced profiling.
- Assembly fundamentals.
- CGO.
- Foreign Function Interface.
- Cross compilation.
- Go WebAssembly.

Tidak semua topik harus dikuasai secara mendalam. Prioritaskan sesuai kebutuhan project.

## 12.2. Advanced Architecture

Pelajari:

- Distributed systems.
- Event-driven architecture.
- CQRS.
- Event sourcing.
- Saga pattern.
- Outbox pattern.
- Distributed locking.
- Resilience patterns.
- High availability.
- Scalability.

## 12.3. Advanced Networking

Pelajari:

- TCP/IP.
- UDP.
- DNS.
- HTTP/2.
- HTTP/3.
- TLS.
- Connection pooling.
- Network programming.

## 12.4. Professional Engineering

Pelajari:

- Technical documentation.
- Code review.
- Design review.
- Architecture decision records (ADR).
- Technical debt management.
- Refactoring.
- Performance optimization.
- Production incident handling.

## 12.5. Framework Exploration

Setelah memahami Go fundamental dan backend engineering, eksplorasi framework berikut:

| Framework  | Fokus                                |
| ---------- | ------------------------------------ |
| Laravel Go | Laravel-style full-stack development |
| Gin        | HTTP API development                 |
| Echo       | Web application                      |
| Chi        | Lightweight HTTP routing             |
| Fiber      | Express-style web development        |

Jangan mempelajari semuanya sekaligus. Pilih berdasarkan kebutuhan aplikasi.

### Project Akhir

Bangun sebuah aplikasi bisnis production-ready dengan arsitektur yang dapat dikembangkan dalam jangka panjang.

Persyaratan:

- Go Backend.
- React Web.
- Flutter Mobile.
- Relational Database.
- Redis.
- Background Workers.
- Message Broker.
- REST API.
- WebSocket.
- Authentication dan Authorization.
- Automated Testing.
- Docker.
- CI/CD.
- Monitoring.
- Production Deployment.

**Target kelulusan:**

- [ ] Mampu merancang arsitektur aplikasi.
- [ ] Mampu menentukan teknologi sesuai kebutuhan.
- [ ] Mampu membangun backend berskala menengah hingga besar.
- [ ] Mampu mengoptimalkan aplikasi.
- [ ] Mampu menangani production issues.
- [ ] Mampu melakukan code review.
- [ ] Mampu membuat dokumentasi teknis.

---

# 3. Rekomendasi Teknologi yang Perlu Dikuasai

Berikut daftar teknologi yang menjadi target penguasaan selama roadmap.

| Kategori          | Teknologi               | Prioritas |
| ----------------- | ----------------------- | --------- |
| Language          | Go                      | Wajib     |
| Standard Library  | net/http                | Wajib     |
| Routing           | Chi                     | Tinggi    |
| Database          | MySQL                   | Wajib     |
| Database          | PostgreSQL              | Tinggi    |
| SQL               | SQLC                    | Tinggi    |
| Migration         | Goose                   | Tinggi    |
| Cache             | Redis                   | Tinggi    |
| Validation        | go-playground/validator | Tinggi    |
| Authentication    | JWT / Sessions          | Wajib     |
| Testing           | testing                 | Wajib     |
| Logging           | slog                    | Wajib     |
| API Documentation | OpenAPI                 | Tinggi    |
| Realtime          | WebSocket               | Tinggi    |
| RPC               | gRPC                    | Menengah  |
| Messaging         | RabbitMQ                | Menengah  |
| Messaging         | Kafka                   | Lanjutan  |
| Container         | Docker                  | Wajib     |
| CI/CD             | GitHub Actions          | Tinggi    |
| Reverse Proxy     | Nginx                   | Tinggi    |
| Monitoring        | Prometheus / Grafana    | Menengah  |
| Tracing           | OpenTelemetry           | Menengah  |

---

# 4. Referensi Belajar Resmi

Utamakan dokumentasi resmi dan praktik langsung.

## Go Fundamentals

1. [Go Official Documentation](https://go.dev/doc/)
2. [A Tour of Go](https://go.dev/tour/)
3. [Effective Go](https://go.dev/doc/effective_go)
4. [Go by Example](https://gobyexample.com/)
5. [Go Standard Library](https://pkg.go.dev/std)

## Go Advanced

1. [Go Blog](https://go.dev/blog/)
2. [Go Memory Model](https://go.dev/ref/mem)
3. [Go Code Review Comments](https://go.dev/wiki/CodeReviewComments)
4. [Go Concurrency Patterns](https://go.dev/blog/pipelines)
5. [Go Diagnostics](https://go.dev/doc/diagnostics)

## Backend Development

1. [Go HTTP Package](https://pkg.go.dev/net/http)
2. [Go Database Documentation](https://go.dev/doc/database/)
3. [Chi Router](https://github.com/go-chi/chi)
4. [SQLC](https://sqlc.dev/)
5. [Goose](https://github.com/pressly/goose)
6. [Redis Documentation](https://redis.io/docs/)

## Software Engineering

1. [The Twelve-Factor App](https://12factor.net/)
2. [Microsoft Architecture Guides](https://learn.microsoft.com/en-us/azure/architecture/)
3. [OpenAPI Specification](https://spec.openapis.org/oas/latest.html)
4. [Docker Documentation](https://docs.docker.com/)
5. [OpenTelemetry Documentation](https://opentelemetry.io/docs/)

## Laravel Go

1. [Laravel Go](https://laravel.com/go)
2. [Laravel Official Blog](https://laravel.com/blog)

Catatan: Pelajari Laravel Go setelah memahami Go fundamental. Periksa dokumentasi dan status rilis framework sebelum menggunakannya untuk aplikasi production.

---

# 5. Metode Belajar yang Direkomendasikan

Jangan hanya membaca dokumentasi atau menonton tutorial. Gunakan komposisi berikut:

| Aktivitas           | Alokasi |
| ------------------- | ------: |
| Membaca dokumentasi |     20% |
| Memahami konsep     |     20% |
| Coding dan latihan  |     40% |
| Membangun project   |     20% |

## Jadwal Mingguan

Contoh jadwal belajar 10 jam per minggu:

| Hari   | Aktivitas              | Durasi |
| ------ | ---------------------- | -----: |
| Senin  | Membaca dokumentasi    |  1 jam |
| Selasa | Mempelajari konsep     |  1 jam |
| Rabu   | Coding exercises       |  2 jam |
| Kamis  | Coding exercises       |  1 jam |
| Jumat  | Review dan refactoring |  1 jam |
| Sabtu  | Project development    |  3 jam |
| Minggu | Evaluasi dan istirahat |  1 jam |

## Aturan Belajar

1. Jangan menyalin kode tanpa memahami cara kerjanya.
2. Utamakan dokumentasi resmi.
3. Setiap materi harus disertai latihan.
4. Buat project kecil untuk setiap fase.
5. Biasakan menulis unit tests.
6. Gunakan Git sejak awal.
7. Pelajari idiom Go, jangan memaksakan pola Laravel PHP.
8. Biasakan membaca source code library.
9. Lakukan refactoring setelah project selesai.
10. Jangan berpindah framework sebelum memahami fundamental.

---

# 6. Checklist Evaluasi Kompetensi

Gunakan checklist berikut untuk mengevaluasi kemampuan setelah menyelesaikan roadmap.

## Beginner

- [ ] Menguasai syntax Go.
- [ ] Memahami data types.
- [ ] Memahami functions.
- [ ] Memahami struct dan methods.
- [ ] Memahami pointers.
- [ ] Memahami slices dan maps.
- [ ] Memahami interfaces.
- [ ] Memahami error handling.
- [ ] Mampu membuat CLI application.

## Intermediate

- [ ] Menguasai Go Modules.
- [ ] Menguasai standard library.
- [ ] Memahami generics.
- [ ] Memahami concurrency.
- [ ] Menguasai goroutines dan channels.
- [ ] Memahami context.
- [ ] Mampu menggunakan database.
- [ ] Mampu membuat REST API.
- [ ] Mampu membuat middleware.
- [ ] Mampu melakukan unit testing.

## Advanced

- [ ] Memahami Clean Architecture.
- [ ] Memahami DDD.
- [ ] Mampu membangun modular monolith.
- [ ] Mampu membangun background workers.
- [ ] Mampu menggunakan Redis.
- [ ] Mampu menggunakan message brokers.
- [ ] Mampu menggunakan gRPC.
- [ ] Mampu membangun WebSocket server.
- [ ] Mampu melakukan performance profiling.
- [ ] Mampu melakukan integration testing.

## Production-Ready

- [ ] Mampu membangun backend production.
- [ ] Mampu mengintegrasikan React.
- [ ] Mampu mengintegrasikan Flutter.
- [ ] Mampu menggunakan Docker.
- [ ] Mampu mengatur CI/CD.
- [ ] Mampu melakukan deployment.
- [ ] Mampu melakukan monitoring.
- [ ] Mampu menangani production issues.
- [ ] Mampu merancang arsitektur aplikasi.
- [ ] Mampu melakukan technical review.

---

# 7. Strategi Setelah Menguasai Go

Setelah menyelesaikan roadmap, pertahankan fokus pada Go dan ekosistemnya.

Saya merekomendasikan arah pengembangan berikut:

| Bidang              | Target                              |
| ------------------- | ----------------------------------- |
| Backend Engineering | Advanced Go Backend                 |
| Architecture        | Clean Architecture & DDD            |
| Fullstack           | Go + React + Flutter                |
| Infrastructure      | Docker, Linux, CI/CD                |
| Distributed Systems | Messaging dan Microservices         |
| Performance         | Profiling dan Optimization          |
| Framework           | Laravel Go dan framework Go lainnya |

Tidak perlu terburu-buru mempelajari bahasa pemrograman baru. Lebih baik memiliki satu bahasa yang benar-benar dikuasai daripada banyak bahasa yang hanya dipahami di permukaan.

---

# 8. Target Akhir

Pada akhir 12 bulan, targetnya bukan sekadar mampu menulis program Go.

Anda harus sudah mampu:

1. Merancang software architecture.
2. Mengembangkan backend dari awal.
3. Membuat REST API dan realtime services.
4. Mengelola database dan asynchronous processing.
5. Mengembangkan aplikasi React dan Flutter dengan satu backend Go.
6. Melakukan automated testing.
7. Melakukan deployment dan maintenance.
8. Mengoptimalkan performa aplikasi.
9. Menangani masalah production.
10. Mengembangkan software dengan standar engineering yang baik.

**Prinsip utama roadmap ini:**

> Learn Go deeply, build software continuously, and master software engineering beyond the programming language.

Go adalah alat. Tujuan akhirnya adalah menjadi engineer yang mampu merancang, membangun, dan memelihara software berkualitas production.
