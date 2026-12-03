---
slug: /
---
# Introduction to lending-engine-core

Welcome to the documentation for **`lending-engine-core`**, an enterprise-grade, high-performance, and product-agnostic lending engine.

## What is lending-engine-core?

`lending-engine-core` is a Core Lending Engine designed to act as the single source of truth for credit account lifecycles, balance calculations, repayments, interest/penalty accruals, and transaction ledgers. 

Unlike traditional, legacy Core Banking Systems (CBS) which are rigid and tightly coupled to specific loan types, `lending-engine-core` is structured as an **agnostic engine**. It is built on a **Rich Domain Model** inside a clean **Modular Monolith** architecture. This allows a single deployment of the engine to support multiple credit products out-of-the-box by leveraging runtime configuration branching.

---

## Key Core Features

- 🔄 **Agnostic Repayment Structures**: Native support for **Installment/Term Loans**, **Bullet/PayLater (BNPL)**, and **Revolving Credit (Statement-Based)** from a unified codebase.
- ⚖️ **Repayment Waterfall Allocation**: Flexible repayment distribution utilizing FIFO schedule sorting and component prioritization (`PENALTY → FEE → INTEREST → PRINCIPAL`).
- 🕛 **Watermarked EOD Processing**: Highly optimized End-of-Day (EOD) calculation that calculates principal balance updates using a transaction watermark to avoid full-table scans.
- 🏛️ **Double-Entry Journaling**: Generates balanced double-entry accounting records (`journal_entries` and `journal_lines`) using configurable General Ledger (GL) mapping rules.
- 🔒 **Pessimistic Locking**: Prevents race conditions and double-repayments under high concurrency using database-level pessimistic locking (`SELECT ... FOR UPDATE`).
- 📬 **Transactional Outbox Pattern**: Ensures event-driven microservice integrations are reliable by atomically persisting outbox events within the main database transaction.
- 📈 **Immutable Ledgers**: Append-only transactional architecture. Financial records are never updated or deleted; errors are corrected via reversal entries.
- 🕋 **Multi-Tenant Ready**: Designed from the ground up to support multiple corporate entities within a single database deployment.

---

## Technology Stack

The `lending-engine-core` service is written in **Go** and utilizes:
- **Go (Golang)**: Core language for type safety and performance.
- **PostgreSQL**: Relational database for transactional integrity and pessimistic locking.
- **Redis**: In-memory cache for session and rate-limiting support.
- **RabbitMQ**: Message queue for asynchronous event delivery and EOD batch execution.
- **Uber Fx**: Dependency injection framework for modular service wiring.
- **OpenAPI / Swagger**: REST API documentation.
- **Scalar / Docusaurus**: Modern and interactive API reference client.
