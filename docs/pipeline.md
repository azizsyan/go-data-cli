# GO DATA CLI — Processing Pipeline

## Validation Pipeline

Validation workflow:

```text
Dataset
   ↓
Stream Reader
   ↓
Row Validation
   ↓
Validation Report
```

---

## Cleaning Pipeline

Cleaning workflow:

```text
Dataset
   ↓
Cleaning Operations
   ↓
Processed Output
   ↓
Versioned Dataset
```

---

## Supported Cleaning Operations

- fill missing values
- remove duplicate rows
- remove empty rows

---

## Versioned Processing

Every cleaning operation creates a new processed dataset.

Example:

```text
processed/
├── cleaned_v1_fill-na.csv
├── cleaned_v2_remove-duplicates.csv
└── cleaned_v3_remove-missing.csv
```

---

## History Logging

Every operation is logged into:

```text
history.log
```

Including:
- operation type
- input dataset
- output dataset
- WIB timestamp

---

## Engineering Concepts

This workflow explores:
- preprocessing pipelines
- audit trail systems
- data lineage
- scalable processing workflows