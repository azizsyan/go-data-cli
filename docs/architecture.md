# GO DATA CLI — Architecture

## Overview

GO DATA CLI is a scalable CSV processing toolkit built with Go.

The project uses a modular architecture to support:
- streaming dataset processing
- validation workflows
- cleaning pipelines
- remote dataset fetching
- reusable internal packages

---

## Project Structure

```bash
go_data_cli/
│
├── cli_v1/
├── cli_v2/
├── cli_v3/
│
├── docs/
├── LICENSE
└── README.md
```

---

## CLI V3 Structure

```bash
cli_v3/
│
├── cmd/
│
├── internal/
│   ├── csv/
│   └── fetch/
│
├── pkg/
│   └── utils/
│
├── processed/
├── sample-data/
├── screenshots/
│
├── go.mod
├── README.md
└── main.go
```

---

## Architecture Design

The application follows a modular CLI architecture:

- `cmd/`
  Handles CLI commands using Cobra.

- `internal/csv/`
  Contains CSV processing logic:
  - streaming
  - validation
  - cleaning
  - history tracking

- `internal/fetch/`
  Handles remote dataset downloading.

- `pkg/utils/`
  Contains reusable utility functions.

---

## Streaming Processing

Instead of loading datasets fully into memory using:

```go
ReadAll()
```

the application processes datasets row-by-row using:

```go
Read()
```

This improves:
- memory efficiency
- scalability
- large dataset support

---

## Processing Workflow

Dataset processing flow:

```text
Dataset Input
      ↓
Streaming Reader
      ↓
Validation / Cleaning
      ↓
Processed Dataset Output
      ↓
History Logging
```

---

## Engineering Goals

This project explores:
- scalable CLI development
- streaming systems
- preprocessing pipelines
- data engineering workflows
- modular backend architecture