# Architecture Documentation

## Overview

The Product Update Service follows a hexagonal architecture pattern with clear separation of concerns.

### Domain Layer

* Contains business models and interfaces
* Defines the core business logic

### Application Layer

* Implements use cases and business rules
* Coordinates between domain and infrastructure

### Infrastructure Layer

* Handles technical concerns (storage, queues, etc.)
* Implements interfaces defined in domain layer

### API Layer

* Handles HTTP requests and responses
* Input validation and error handling

## Data Flow

1. HTTP Request → API Handler
2. API Handler → Application Service
3. Application Service → Event Queue
4. Worker Pool → Event Processing
5. Worker → Storage Update
