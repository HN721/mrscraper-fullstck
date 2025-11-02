# MrScrapper Microservices Test Challenge

This repository contains a **microservice-based application** built using **NestJS** (for `product-service`) and **Golang** (for `order-service`).  
It demonstrates **event-driven communication**, **Redis caching**, and **clean architecture** principles and testing using k6.

---

## 🚀 Overview

### Services Implemented
| Service | Language | Description |
|----------|-----------|-------------|
| **product-service** | NestJS (TypeScript) | Manages products, cache, and emits events when new products are created |
| **order-service** | Go  | Handles order creation and consumes product events |

### Communication
- **Message Broker:** RabbitMQ (Event-driven communication)
- **Cache:** Redis
- **Database:** MySQL
- **Testing:** K6 LoadTest

---

## 🧱 Architecture

Follows **Clean Architecture** layering:

controller → service → repository → entity (domain model)


Each module has clear separation of concerns:
- **Controller:** handles HTTP requests/responses  
- **Service:** contains business logic  
- **Repository:** database operations (via TypeORM)  
- **Entity:** data model (maps to database table)  
- **Redis Module:** caching layer  
- **RabbitMQ Module:** event publisher/subscriber  

---

## 📁 Folder Structure


```
test-challenge/
│
├── docker-compose.yml
│
├── product-service/
│   ├── Dockerfile
│   ├── .env
│   ├── package.json
│   ├── tsconfig.json
│   └── src/
│       ├── main.ts
│       ├── app.module.ts
│       │
│       ├── Product/
│       │   ├── dto/
│       │   │   └── create-product.dto.ts
│       │   ├── entities/
│       │   │   └── product.entity.ts
│       │   ├── product.controller.ts
│       │   ├── product.service.ts
│       │   ├── product.repository.ts
│       │   └── product.module.ts
│       │
│       ├── redis/
│       │   ├── redis.service.ts
│       │   └── redis.module.ts
│       │
│       ├── rabbitmq/
│       │   ├── rabbitmq.service.ts
│       │   └── rabbitmq.module.ts
│       │
│       ├── app.controller.ts
│       ├── app.service.ts
│       └── app.controller.spec.ts
│
├── order-service/
│   ├── cmd/
│   │   └── main.go
│   │
│   ├── config/
│   │   └── config.go
│   │
│   ├── internal/
│   │   ├── cache/
│   │   │   └── redis_cache.go
│   │   │
│   │   ├── domain/
│   │   │   └── order.go
│   │   │
│   │   ├── dto/
│   │   │   └── order_dto.go
│   │   │
│   │   ├── repository/
│   │   │   └── order_repo.go
│   │   │
│   │   ├── service/
│   │   │   └── order_service.go
│   │   │
│   │   ├── transport/
│   │   │   ├── http/
│   │   │   │   ├── order_handler.go
│   │   │   │   
│   │   │   │
│   │   │   ├── messaging/
│   │   │   │   ├── rabbitmq.go
│   │   │   │  
│   │   │   │
│   │   │   └── worker/
│   │   │       └── processor.go
│   │   │
│   │   └── utils/
│   │       └── logger.go
│   │
│   ├── migrations/
│   │   └── 001_create_orders_table.sql
│   │
│   ├── testing/
│   │  └── k6_test.js
│   │   
│   │
│   ├── Dockerfile
│   ├── go.mod
│   ├── go.sum
│   ├── .env
│   └── README.md
│
└── README.md

```

---

## ⚙️ Environment Variables

File: `product-service/.env`

```env
DB_HOST=mysql
DB_PORT=3306
DB_USER=user
DB_PASS=password
DB_NAME=product_db

REDIS_HOST=redis
REDIS_PORT=6379

RABBITMQ_URL=amqp://guest:guest@rabbitmq:5672
PORT=8001

🐳 Run with Docker Compose

Make sure you have Docker and Docker Compose installed.

1️⃣ Build & Run All Services
docker-compose up --build
```

This will start:
```
MySQL (port 3306)

Redis (port 6379)

RabbitMQ + Management UI (ports 5672, 15672)

product-service (port 8001)
order-service (port 8002)

```