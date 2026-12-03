# Go Database

A collection of practical database exercises
using Go, MySQL, GORM, and Docker.

## Overview

This repository documents my learning journey
in backend development with Go, focusing on
database integration, SQL operations, ORM,
relationships, and transactions.

## Technologies

- Go (Golang)
- MySQL 8.0
- GORM
- database/sql
- Docker
- Docker Compose
- Environment variables

## Project Structure

| Directory | Topic |
|---|---|
| 01-database-sql | Native SQL operations |
| 02-gorm-crud | CRUD operations |
| 03-gorm-associations | GORM associations |
| 04-multiple-associations | Multiple relationships |
| 05-category-products | Categories and products |
| 06-gorm-preloading | Eager loading |
| 07-category-relationships | Category relationships |
| 10-gorm-transactions | Database transactions |

## Getting Started

### Requirements

- Go
- Docker
- Docker Compose

### Environment Setup

```bash
cp .env.example .env
```

Configure your local credentials in the .env file.
Make sure DB_DSN uses the same database credentials.

### Start MySQL

```bash
docker compose up -d
```

### Load Environment Variables

```bash
set -a
source .env
set +a
```

### Build an Exercise

```bash
cd 01-database-sql
go build .
```

## Validation

- All eight exercises compiled successfully.
- MySQL container startup verified.
- Go and MySQL connectivity verified.

Individual database operations may require
additional setup and testing.

## Security

Database credentials are managed through
environment variables. Local .env files
are excluded from version control.

## Purpose

This repository contains educational exercises
developed during my Go backend studies.
