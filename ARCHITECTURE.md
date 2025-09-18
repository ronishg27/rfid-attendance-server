# Architecture Guide

## Data Flow

HTTP Request -> Handler -> Service -> Repository -> Database

## Layer Responsibilities

- **Handlers:** HTTP concerns only. Use `response.RespondWithSuccess/Error`.
- **Services:** Pure business logic. Can use multiple repositories.
- **Repositories:** Pure database access. One repository per entity.

## Dependency Injection

- All dependencies are collected in the `routes.App` struct.
- All dependencies are initialized in `routes.NewApp()`.
- All dependencies are injected into handlers via the `app` object in `routes.SetupRoutes`.

## Testing Strategy

- Handlers: Test HTTP input/output, mock the service layer.
- Services: Test business logic, mock the repository layer.
- Repositories: Test against a test database (integration tests).
