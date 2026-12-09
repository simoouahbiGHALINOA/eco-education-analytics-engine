# eco-education-analytics-engine

A deterministic Go analytics library for course completion, assessment performance, and cohort trends over monthly reporting periods.

## What it computes

`internal/analyticsengine.Analyze` accepts lesson-progress and assessment records and returns:

- Cohort completion as total completed lessons ? total assigned lessons (weighted by lesson counts).
- Cohort assessment average as the arithmetic mean of each assessment's normalized percentage score.
- Chronologically ordered monthly cohort trends with completion- and assessment-point deltas from the prior observed month.
- Learner counts across the union of progress and assessment participants, including cohorts that have only assessment data.
- Validation for IDs, `YYYY-MM` periods, duplicates, progress bounds, and finite assessment scores within their maximums.

This is a stateless library; it performs no network, storage, or student-data retention.

## Run

```powershell
go run ./cmd/demo
```

## Validate

```powershell
gofmt -w .
go vet ./...
go test ./...
go build ./...
```

## Architecture

See [docs/architecture.md](docs/architecture.md). A static product overview is at [docs/index.html](docs/index.html).
