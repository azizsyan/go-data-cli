# GO DATA CLI — Remote Dataset Fetching

## Overview

V3 supports remote CSV dataset processing using direct CSV URLs.

---

## Supported Sources

### GitHub Raw CSV

Example:

```text
https://raw.githubusercontent.com/...
```

### Direct CSV URLs

Any publicly accessible CSV file URL.

---

## Unsupported Sources

### Kaggle Dataset Pages

Kaggle dataset pages are HTML webpages and not direct CSV files.

### Google Drive Preview Links

Google Drive preview URLs are not fully supported because they often return HTML pages instead of raw CSV streams.

---

## Remote Fetch Workflow

```text
Remote URL
     ↓
URL Detection
     ↓
Dataset Download
     ↓
Temporary File Storage
     ↓
Streaming CSV Processing
```

---

## Temporary Dataset Handling

Remote datasets are temporarily stored in:

```text
processed/temp/
```

before processing.

---

## Engineering Concepts

This system explores:
- HTTP file fetching
- remote dataset handling
- URL validation
- content-type validation
- temporary file management