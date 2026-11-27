# University Admissions Recommendation System

A Go-based educational decision-support prototype that helps prospective applicants explore university specializations using subject assessments, statistical analysis and historical-style admissions data.

## Features
- Applicant registration, timed subject assessments and scoring.
- Ranked specialization recommendations using percentile-based fit and cosine similarity.
- Linear-regression-based admission model and historical-style admissions distributions.
- Administrative tools for importing questions, admissions history and grouping rules.

## Application walkthrough

The original interface is in Tajik. The screenshots show a local demonstration using synthetic data; match percentages are model outputs, not validated admission probabilities.

| Feature | What the demonstration shows |
| --- | --- |
| Registration | A 40-question, 40-minute assessment across four subjects |
| Timed assessment | Multiple-choice questions, progress tracking and navigation |
| Physics assessment | Support for questions with diagrams |
| Results | Overall score, per-subject scores and a radar chart |
| Recommendations | Five ranked specializations with fit scores and example 2022–2024 admission ranges |

## Screenshots

### Applicant registration

![Applicant registration](docs/screenshots/01-homepage.png)

### Timed assessment

![Timed assessment](docs/screenshots/02-timed-assessment.png)

### Diagram-based questions

![Diagram-based questions](docs/screenshots/03-physics-assessment.png)

### Subject scores and radar chart

![Subject scores and radar chart](docs/screenshots/04-results-dashboard.png)

### Ranked specializations

![Ranked specializations](docs/screenshots/05-recommendations-top.png)

### Remaining recommendations

![Remaining recommendations](docs/screenshots/06-recommendations-continued.png)

## Technology
Go 1.23 · Gin · HTML/CSS/JavaScript · CSV and JSON storage. PostgreSQL migrations and import utilities are included; the main application uses a file-backed store. Neural-network and random-forest files are baseline placeholders, not independently trained models.

## Run locally
1. Install Go 1.23 or later.
2. Run `go mod download`.
3. Copy `.env.example` to `.env` and set a unique `ADMIN_PASS` for administrative access.
4. Run `go run .` from the repository root and open http://localhost:8080.
5. Run `go test ./...` to check included tests.

The data directory includes demonstration CSVs, question assets, a saved model and a JSON runtime store. The project author confirms the datasets are synthetic. Do not enter real personal information into the demonstration. Optional PostgreSQL migrations are in `migrations/`.

## Structure
- `internal/ml/` — regression and statistics
- `internal/reco/` — recommendation engine
- `internal/service/` — assessment and ranking
- `internal/repo/` — persistence
- `static/` — browser interface
- `data/` — demonstration inputs
- `cmd/` — import, seed and model tools

## Portfolio context
This educational prototype explores data-driven academic guidance (potential SDG 4 and SDG 9 alignment). It is not an official admissions decision or an accuracy guarantee. The portfolio cleanup removed generated dependencies, binaries and local environment files, disabled the default admin password and removed a cookie-based authentication bypass. Public data-directory access is restricted to question illustration folders. Runtime files remain local demo data; review intellectual property and access controls before public deployment. Tests and end-to-end setup have not been verified during this cleanup.
