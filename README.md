# 🚀 Gopher-Notif: Scalable Notification Service

[![Go Version](https://img.shields.io/badge/Go-1.25+-00ADD8?style=flat&logo=go)](https://golang.org/)
[![Architecture: Clean](https://img.shields.io/badge/Architecture-Clean/Hexagonal-green)](https://blog.cleancoder.com/uncle-bob/2012/08/13/the-clean-architecture.html)
[![Message Queue: RabbitMQ](https://img.shields.io/badge/Messaging-RabbitMQ-orange?logo=rabbitmq)](https://www.rabbitmq.com/)

**Gopher-Notif** is a high-performance, distributed notification service built in Go. It demonstrates best practices in modern backend engineering, including **Clean Architecture (Hexagonal)**, **Asynchronous Processing**, and **Dependency Inversion**.

The service is designed to be highly extensible, allowing developers to plug in new delivery channels (Email, SMS, Webhooks, Push) and storage backends with minimal effort.

---

## 🏗️ Architecture Overview

The project follows the **Hexagonal Architecture** (Ports and Adapters) pattern to ensure a strict separation between business logic and infrastructure.

```mermaid
graph TD
    subgraph "External World"
        Client[HTTP Client]
        RabbitMQ[(RabbitMQ)]
        DB[(In-Memory/DB)]
        Providers[External Providers: Twilio, SendGrid]
    end

    subgraph "Ports (Interfaces)"
        MQ_Port[MessageQueue Interface]
        Repo_Port[Repository Interface]
        Prov_Port[Provider Interface]
    end

    subgraph "Application (Use Cases)"
        SendUC[SendNotificationUseCase]
        ProcUC[ProcessNotificationUseCase]
    end

    subgraph "Domain (Entities)"
        Notif[Notification Entity]
    end

    Client -->|POST /notifications| SendUC
    SendUC --> MQ_Port
    MQ_Port -->|Publish| RabbitMQ
    
    RabbitMQ -->|Consume| ProcUC
    ProcUC --> Prov_Port
    ProcUC --> Repo_Port
    
    Prov_Port --> Providers
    Repo_Port --> DB
```

### Key Engineering Highlights
- **Decoupled Messaging**: Uses RabbitMQ to ensure that API response times are not impacted by external provider latencies.
- **Concurrent Workers**: The worker service can be scaled horizontally to handle massive notification loads.
- **Interface-Driven Design**: Every external dependency is abstracted via Go interfaces (`ports`), making the system easy to test and migrate.
- **Mockable Infrastructure**: Includes mock providers for development and testing without incurring costs or external dependencies.

---

## 🛠️ Tech Stack

- **Lanuage**: [Go](https://go.dev/) (v1.25+)
- **HTTP Framework**: [Gin Gonic](https://gin-gonic.com/)
- **Messaging**: [RabbitMQ](https://www.rabbitmq.com/)
- **Configuration & Logging**: Integrated infrastructure layer for scalable config management.
- **Containerization**: Docker & Docker Compose for rapid environment setup.

---

## 📂 Project Structure

```bash
.
├── cmd/
│   ├── api/                # HTTP Server entry point
│   └── worker/             # Background worker entry point
├── internal/
│   ├── domain/             # Core business logic & entities (Pure Go)
│   ├── application/        # Application logic & Use cases
│   ├── ports/              # Interface definitions (Hexagonal Ports)
│   ├── adapters/           # External implementations (Hexagonal Adapters)
│   │   ├── http/           # REST Handlers
│   │   ├── queue/          # RabbitMQ integration
│   │   ├── providers/      # Email/SMS Service integrations
│   │   └── storage/        # Database/Memory implementations
│   └── infrastructure/     # Cross-cutting concerns (Logger, Config)
├── pkg/                    # Shared utility libraries
└── docker-compose.yml       # Dev infrastructure
```

---

## 🚀 Getting Started

### Prerequisites
- [Go](https://go.dev/doc/install) (1.25+)
- [Docker](https://docs.docker.com/get-docker/) & [Docker Compose](https://docs.docker.com/compose/install/)

### Installation & Run

1. **Clone the repository**:
   ```bash
   git clone https://github.com/eslam/notification-service.git
   cd notification-service
   ```

2. **Start Infrastructure (RabbitMQ)**:
   ```bash
   docker-compose up -d
   ```

3. **Run the API Server**:
   ```bash
   go run cmd/api/main.go
   ```

4. **Run the Worker**:
   ```bash
   go run cmd/worker/main.go
   ```

### 🧪 Testing the API

Send a notification request:

```bash
curl -X POST http://localhost:8080/notifications \
-H "Content-Type: application/json" \
-d '{
    "user_id": "user_123",
    "channel": "email",
    "subject": "Welcome!",
    "content": "Hello Gopher! Your account is ready."
}'
```

---

## 🗺️ Roadmap

- [ ] Persistence layer (PostgreSQL / MongoDB)
- [ ] Real-world provider integrations (Twilio, AWS SES)
- [ ] User preference service (Channel opt-in/opt-out)
- [ ] Rate limiting per user/channel
- [ ] Retry logic with exponential backoff

---

## 🤝 Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

---

## 📄 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.