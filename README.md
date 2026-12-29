# Belajar Pemrograman Go

# Roadmap Belajar GO (GOLANG)

**Dari Pemula hingga Mahir - Go Backend & Fullstack Engineering**

**Target:** Beginner → Intermediate → Advanced → Production-Ready  
**Durasi:** 12 Bulan  
**Alokasi waktu:** 7–10 jam per minggu  
**Bahasa:** Go  
**Fokus:** Backend Engineering, Fullstack Development, Software Architecture, dan Production Engineering.

---

# 0. Dashboard Progres Belajar

Bagian ini merupakan ringkasan posisi belajar saat ini. Perbarui setiap kali menyelesaikan satu materi.

## 0.1. Status Pembelajaran Saat Ini

| Informasi           | Status                                        |
| ------------------- | --------------------------------------------- |
| Fase aktif          | Fase 2 - Go Language Fundamentals             |
| Materi aktif        | 2.5 - Arrays, Slices & Maps                   |
| Submateri aktif     | 2.5.2.3 - Mengakses dan Mengubah Elemen Slice |
| Status              | SEDANG DIPELAJARI                             |
| Materi berikutnya   | 2.5.2.4 - Menghapus Elemen Slice              |
| Project aktif       | Inventory Management CLI                      |
| Bahasa pembelajaran | Go                                            |

## 0.2. Progres Fase

| Fase | Materi                                    | Status            |
| ---- | ----------------------------------------- | ----------------- |
| 1    | Programming Fundamentals & Go Environment | BELUM DIMULAI     |
| 2    | Go Language Fundamentals                  | SEDANG DIPELAJARI |
| 3    | Intermediate Go                           | BELUM DIMULAI     |
| 4    | Advanced Go & Concurrency                 | BELUM DIMULAI     |
| 5    | Software Engineering & Architecture       | BELUM DIMULAI     |
| 6    | Database Engineering                      | BELUM DIMULAI     |
| 7    | Backend Development & REST API            | BELUM DIMULAI     |
| 8    | Advanced Backend Engineering              | BELUM DIMULAI     |
| 9    | Testing & Quality Engineering             | BELUM DIMULAI     |
| 10   | DevOps & Production Deployment            | BELUM DIMULAI     |
| 11   | Fullstack Integration                     | BELUM DIMULAI     |
| 12   | Advanced Projects & Professional Skills   | BELUM DIMULAI     |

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
11. Mampu menggunakan framework Go tanpa kehilangan pemahaman terhadap Go fundamental.

---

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

# FASE 1 - Programming Fundamentals & Go Environment

**Durasi: Minggu 1–2**

## 1.1. Mengenal Go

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

- Go SDK.
- Visual Studio Code atau GoLand.
- Go extension.
- Git.
- Terminal Linux.
- Debugger.
- Go Playground.

Perintah dasar:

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

- Go workspace.
- Go modules.
- `go.mod`.
- `go.sum`.
- Package management.
- Import packages.
- External dependencies.

## 1.4. Program Pertama

- Package declaration.
- Import.
- Entry point.
- Function.
- Statement.
- Comments.
- Exported dan unexported identifiers.

### Project Fase 1

Aplikasi CLI sederhana:

- Hello World.
- Kalkulator.
- Konversi mata uang.
- Konversi temperatur.
- Menghitung luas bangun datar.

---

# FASE 2 - Go Language Fundamentals

**Durasi: Minggu 3–6**

## 2.1. Variables & Constants

- Variable declaration.
- Short variable declaration.
- Constants.
- Zero values.
- Type inference.
- Multiple variable declaration.
- Scope.

## 2.2. Data Types

- Boolean.
- String.
- Integer.
- Unsigned integer.
- Floating-point.
- Complex numbers.
- Byte.
- Rune.
- Type conversion.

## 2.3. Operators

- Arithmetic operators.
- Comparison operators.
- Logical operators.
- Assignment operators.
- Bitwise operators.
- Increment dan decrement.

## 2.4. Control Structures

- `if`.
- `else`.
- `switch`.
- `for`.
- `range`.
- `break`.
- `continue`.
- `goto` - cukup memahami penggunaannya.

## 2.5. Arrays, Slices & Maps

### 2.5.1. Arrays

- Array declaration.
- Array initialization.
- Fixed length.
- Mengakses elemen Array.
- Mengubah elemen Array.
- Array iteration.
- Array comparison.
- Perbedaan Array dan Slice.

### 2.5.2. Slices

#### 2.5.2.1. Dasar-dasar Slice

- Slice declaration.
- Slice initialization.
- Nil Slice.
- Empty Slice.
- `make()`.
- `len()`.
- `cap()`.
- Perbedaan Array dan Slice.
- Slice descriptor.
- Underlying array.

#### 2.5.2.2. Menambahkan Elemen dengan `append()`

- Basic `append()`.
- Menambahkan satu elemen.
- Menambahkan beberapa elemen.
- Menggabungkan dua Slice menggunakan `...`.
- Return value dari `append()`.
- Hubungan `append()`, `len()`, dan `cap()`.
- Capacity growth.
- Underlying array allocation.
- Slice aliasing.

#### 2.5.2.3. Mengakses dan Mengubah Elemen Slice

- Mengakses elemen menggunakan index.
- Mengubah nilai elemen.
- Mengakses elemen pertama.
- Mengakses elemen terakhir.
- Iterasi menggunakan `for`.
- Iterasi menggunakan `range`.
- Index dan `len()`.
- Memahami `index out of range`.

#### 2.5.2.4. Menghapus Elemen Slice

- Menghapus elemen berdasarkan index.
- Menggabungkan bagian Slice.
- Menghapus elemen pertama.
- Menghapus elemen terakhir.
- Memahami perubahan length.
- Memahami efek terhadap underlying array.

#### 2.5.2.5. Menyalin Slice dengan `copy()`

- Fungsi `copy()`.
- Menyalin Slice.
- Perbedaan assignment dan `copy()`.
- Memahami independensi data.
- Shallow copy.

#### 2.5.2.6. Slice Expression

- `slice[low:high]`.
- Menentukan batas index.
- Mengambil sebagian elemen.
- Full slice expression.
- Berbagi underlying array.
- Pengaruh perubahan elemen terhadap Slice lain.

#### 2.5.2.7. Praktik Slice - POS & Inventory

- Daftar produk.
- Daftar harga.
- Menambahkan produk.
- Mengubah harga produk.
- Menghapus produk.
- Menyalin daftar produk.
- Mengambil sebagian daftar produk.

### 2.5.3. Maps

- Map declaration.
- Map initialization.
- `make()`.
- Insert dan update.
- Mengakses nilai berdasarkan key.
- Memeriksa keberadaan key.
- Delete.
- Map iteration.
- Zero-value behavior.
- Nil Map.
- Map dan Slice.
- Penggunaan Map untuk lookup.

### Project Materi 2.5

Buat aplikasi Inventory Management CLI menggunakan Array, Slice, dan Map tanpa database.

Fitur:

- Tambah produk.
- Edit produk.
- Hapus produk.
- Cari produk.
- Daftar produk.
- Kategori produk.
- Perhitungan stok.
- Perhitungan nilai persediaan.

## 2.6. Functions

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

## 2.7. Structs & Methods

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

- Memory address.
- Pointer declaration.
- Address operator `&`.
- Dereference operator `*`.
- Nil pointers.
- Pointer receivers.
- Pointer semantics.

## 2.9. Error Handling

- Error interface.
- `errors.New`.
- `fmt.Errorf`.
- Error wrapping.
- `errors.Is`.
- `errors.As`.
- Custom errors.
- Error propagation.

## 2.10. Defer, Panic & Recover

- `defer`.
- Execution order.
- `panic`.
- `recover`.
- Resource cleanup.
- Kapan panic layak digunakan.

### Project Fase 2

Aplikasi CLI Inventory Management dengan penyimpanan sementara menggunakan Slice dan Map.

---

# FASE 3 - Intermediate Go

**Durasi: Minggu 7–10**

## 3.1. Interfaces

- Interface declaration.
- Implicit implementation.
- Interface composition.
- Empty interface (`any`).
- Type assertion.
- Type switch.
- Interface embedding.
- Nil interface pitfalls.
- Interface design principles.

## 3.2. Generics

- Type parameters.
- Type constraints.
- Generic functions.
- Generic types.
- Comparable constraint.
- Type sets.
- Generic interfaces.

## 3.3. Packages

- Package organization.
- Package naming.
- Import aliases.
- Internal packages.
- Visibility.
- Initialization.
- Dependency management.
- Menghindari cyclic dependencies.

## 3.4. Standard Library

Kenali package penting:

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

- Create, read, write, dan delete files.
- Directory handling.
- File permissions.
- Buffered reading.
- CSV processing.
- JSON file processing.

## 3.6. JSON & Serialization

- Marshal.
- Unmarshal.
- Struct tags.
- JSON validation.
- Custom marshaling.
- Custom unmarshaling.
- Omitempty.
- Unknown fields.

## 3.7. Reflection

- `reflect.Type`.
- `reflect.Value`.
- Struct field inspection.
- Tags inspection.
- Dynamic values.
- Reflection limitations.

### Project Fase 3

Product Catalog CLI dengan generic utility functions, interface abstraction, JSON persistence, CSV export, dan package separation.

---

# FASE 4 - Advanced Go & Concurrency

**Durasi: Minggu 11–14**

## 4.1. Concurrency Fundamentals

- Concurrency.
- Parallelism.
- Sequential execution.
- CPU-bound tasks.
- I/O-bound tasks.
- Goroutine scheduling.

## 4.2. Goroutines

- Goroutine declaration.
- Goroutine lifecycle.
- Goroutine scheduling.
- Goroutine leaks.
- Synchronization.

## 4.3. Channels

- Channel declaration.
- Buffered channels.
- Unbuffered channels.
- Send dan receive.
- Channel closing.
- Range over channels.
- Select statement.
- Directional channels.

## 4.4. Synchronization

- `sync.Mutex`.
- `sync.RWMutex`.
- `sync.WaitGroup`.
- `sync.Once`.
- `sync.Cond`.
- `sync.Map`.
- `sync/atomic`.

## 4.5. Context

- Context propagation.
- Cancellation.
- Timeout.
- Deadline.
- Context values.
- Request lifecycle.
- Graceful cancellation.

## 4.6. Concurrency Patterns

- Worker pool.
- Fan-out.
- Fan-in.
- Pipeline.
- Producer-consumer.
- Rate limiting.
- Semaphore.
- Bounded concurrency.

## 4.7. Race Condition & Deadlock

- Race conditions.
- Data races.
- Deadlocks.
- Goroutine leaks.
- Shared memory.
- Race detector.
- Lock contention.

## 4.8. Go Memory Model

- Stack dan heap.
- Escape analysis.
- Garbage collector.
- Allocation behavior.
- Memory profiling.
- Synchronization guarantees.
- Happens-before relationships.

### Project Fase 4

Concurrent File Processor menggunakan worker pool, channels, dan context cancellation.

---

# FASE 5 - Software Engineering & Architecture

**Durasi: Minggu 15–18**

## 5.1. Software Design Principles

- SOLID.
- DRY.
- KISS.
- YAGNI.
- Separation of Concerns.
- Dependency Inversion.
- Composition over Inheritance.
- Encapsulation.
- Cohesion dan coupling.

## 5.2. Clean Architecture

- Entities.
- Use Cases.
- Interface Adapters.
- Infrastructure.
- Dependency Rule.
- Dependency Injection.
- Ports and Adapters.

## 5.3. Domain-Driven Design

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

## 5.5. Project Structure

- `cmd`.
- `internal`.
- `pkg`.
- Domain-oriented packages.
- Feature-oriented packages.
- Configuration management.
- Dependency boundaries.

## 5.6. Configuration Management

- Environment variables.
- Configuration struct.
- Configuration validation.
- Secrets management.
- Development configuration.
- Production configuration.

### Project Fase 5

Modular Monolith POS Domain dengan Product, Customer, Sale, dan Inventory domains.

---

# FASE 6 - Database Engineering

**Durasi: Minggu 19–22**

## 6.1. Database Fundamentals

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

- SELECT, INSERT, UPDATE, DELETE.
- JOIN.
- GROUP BY.
- HAVING.
- Subqueries.
- CTE.
- Window functions.
- Transactions.
- Index optimization.

## 6.3. Go Database Integration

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

- `sqlc`.
- `pgx`.
- `goose`.
- MySQL driver.
- PostgreSQL driver.

## 6.5. Database Advanced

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

- Redis data types.
- Strings, Hashes, Lists, Sets, Sorted Sets.
- TTL.
- Caching strategies.
- Cache invalidation.
- Distributed locks.
- Pub/Sub.

### Project Fase 6

Implementasikan database pada POS domain: Product, Customer, Unit, Sale, Sale Details, dan Inventory Movements.

---

# FASE 7 - Backend Development & REST API

**Durasi: Minggu 23–28**

## 7.1. HTTP Fundamentals

- HTTP protocol.
- HTTP methods.
- HTTP status codes.
- Headers.
- Cookies.
- Request dan response body.
- Content types.
- CORS.
- HTTPS.
- HTTP caching.

## 7.2. Go HTTP Server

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

- Standard library routing.
- Route parameters.
- Route groups.
- Middleware chains.
- Chi.
- Gin.
- Echo.

## 7.4. REST API Design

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

- OpenAPI.
- Swagger UI.
- API schema.
- Request/response definitions.
- API contract.
- Code generation.

### Project Fase 7

POS REST API dengan Authentication, User Management, Product, Customer, Sales, Inventory, dan Reporting.

---

# FASE 8 - Advanced Backend Engineering

**Durasi: Minggu 29–34**

## 8.1. Asynchronous Processing

- Background workers.
- Job queues.
- Producer-consumer.
- Retry strategies.
- Exponential backoff.
- Dead-letter queues.
- Job scheduling.
- Idempotent jobs.

## 8.2. Message Brokers

- Message queues.
- Pub/Sub.
- Event-driven architecture.
- Delivery guarantees.
- Consumer groups.
- Message acknowledgment.
- RabbitMQ.
- Apache Kafka.

## 8.3. gRPC

- Protocol Buffers.
- Service definitions.
- RPC methods.
- Unary RPC.
- Streaming.
- Interceptors.
- Error handling.

## 8.4. WebSocket & Realtime

- WebSocket protocol.
- Connection management.
- Heartbeat.
- Reconnection.
- Broadcasting.
- Room management.
- Concurrent connections.

## 8.5. Microservices

- Monolith vs modular monolith.
- Microservices architecture.
- Service boundaries.
- API Gateway.
- Service discovery.
- Inter-service communication.
- Distributed transactions.
- Saga pattern.
- Circuit breaker.
- Eventual consistency.

## 8.6. Performance Engineering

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

Kembangkan POS Backend dengan Background Jobs, Redis, RabbitMQ, WebSocket, dan gRPC.

---

# FASE 9 - Testing & Quality Engineering

**Durasi: Minggu 35–37**

## 9.1. Unit Testing

- `testing` package.
- Test functions.
- Table-driven tests.
- Subtests.
- Test helpers.
- Test coverage.

## 9.2. Mocking

- Interface-based mocking.
- Test doubles.
- Stubs.
- Fakes.
- Dependency injection for testing.

## 9.3. Integration Testing

- Database integration tests.
- HTTP integration tests.
- External dependency testing.
- Docker-based test environments.
- Test fixtures.

## 9.4. Advanced Testing

- Benchmark tests.
- Fuzz testing.
- Race detection.
- Property-based testing.
- Contract testing.
- End-to-end testing.

## 9.5. Code Quality

- `gofmt`.
- `go vet`.
- `staticcheck`.
- `golangci-lint`.
- Code review.
- Test coverage analysis.

### Project Fase 9

Testing suite untuk seluruh POS Backend.

---

# FASE 10 - DevOps & Production Deployment

**Durasi: Minggu 38–40**

## 10.1. Linux Fundamentals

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

- Docker images.
- Containers.
- Dockerfile.
- Multi-stage builds.
- Docker Compose.
- Container networking.
- Volumes.
- Container security.

## 10.3. CI/CD

- Git workflows.
- GitHub Actions.
- Automated tests.
- Automated builds.
- Deployment pipelines.
- Environment management.
- Release management.

## 10.4. Reverse Proxy

- Nginx.
- Reverse proxy.
- TLS/SSL.
- HTTPS.
- Load balancing.
- Upstream configuration.

## 10.5. Observability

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

- Secrets management.
- TLS.
- Input validation.
- SQL injection prevention.
- Rate limiting.
- Authentication security.
- Authorization security.
- Dependency vulnerability scanning.

### Project Fase 10

Deploy POS Backend ke Linux VPS menggunakan Docker, Nginx, HTTPS, CI/CD, logging, monitoring, dan database backup.

---

# FASE 11 - Fullstack Integration

**Durasi: Minggu 41–46**

## 11.1. React Integration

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

- OpenAPI specification.
- API schema.
- Request DTO.
- Response DTO.
- Error contract.
- API versioning.
- Generated API clients.

## 11.4. Authentication Across Platforms

Integrasikan authentication untuk React Web, Flutter Android, Flutter iOS, dan Go Backend.

## 11.5. Realtime Integration

- Realtime sales updates.
- Inventory updates.
- Notifications.
- User activity.
- WebSocket connection management.

### Project Fase 11

Fullstack POS Application menggunakan Go, React, Flutter, dan relational database.

---

# FASE 12 - Advanced Projects & Professional Skills

**Durasi: Minggu 47–52**

## 12.1. Advanced Go Topics

- Go runtime internals.
- Scheduler.
- Garbage collector internals.
- Memory model.
- Escape analysis.
- Advanced profiling.
- Assembly fundamentals.
- CGO.
- Cross compilation.
- Go WebAssembly.

## 12.2. Advanced Architecture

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

- TCP/IP.
- UDP.
- DNS.
- HTTP/2.
- HTTP/3.
- TLS.
- Connection pooling.
- Network programming.

## 12.4. Professional Engineering

- Technical documentation.
- Code review.
- Design review.
- Architecture Decision Records (ADR).
- Technical debt management.
- Refactoring.
- Performance optimization.
- Production incident handling.

## 12.5. Framework Exploration

- Gin.
- Echo.
- Chi.
- Fiber.
- Laravel Go.

Pelajari framework setelah memahami Go fundamental dan backend engineering. Periksa dokumentasi dan status rilis sebelum menggunakannya untuk aplikasi production.

### Project Akhir

Bangun aplikasi bisnis production-ready dengan Go Backend, React Web, Flutter Mobile, relational database, Redis, background workers, messaging, REST API, WebSocket, automated testing, Docker, CI/CD, monitoring, dan production deployment.

---

# 3. Rekomendasi Teknologi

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

---

# 5. Metode Belajar

| Aktivitas           | Alokasi |
| ------------------- | ------: |
| Membaca dokumentasi |     20% |
| Memahami konsep     |     20% |
| Coding dan latihan  |     40% |
| Membangun project   |     20% |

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

## Alur Belajar Setiap Submateri

Gunakan alur berikut untuk setiap materi:

1. Penjelasan konsep.
2. Sintaks dan contoh kode.
3. Penjelasan cara kerja kode.
4. Perbandingan dengan PHP jika relevan.
5. Latihan mandiri.
6. Review dan koreksi kode.
7. Evaluasi pemahaman.
8. Tandai materi sebagai selesai.
9. Lanjut ke materi berikutnya.

**Aturan:** Jangan melanjutkan ke submateri berikutnya sebelum latihan materi saat ini selesai direview.

---

# 6. Checklist Evaluasi Kompetensi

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

| Bidang              | Target                        |
| ------------------- | ----------------------------- |
| Backend Engineering | Advanced Go Backend           |
| Architecture        | Clean Architecture & DDD      |
| Fullstack           | Go + React + Flutter          |
| Infrastructure      | Docker, Linux, CI/CD          |
| Distributed Systems | Messaging dan Microservices   |
| Performance         | Profiling dan Optimization    |
| Framework           | Framework Go sesuai kebutuhan |

Tidak perlu terburu-buru mempelajari bahasa pemrograman baru. Lebih baik memiliki satu bahasa yang benar-benar dikuasai daripada banyak bahasa yang hanya dipahami di permukaan.

---

# 8. Target Akhir

Pada akhir roadmap, targetnya bukan sekadar mampu menulis program Go.

Anda harus mampu:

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
