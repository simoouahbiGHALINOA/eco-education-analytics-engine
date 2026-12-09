# Education Analytics Engine Architecture

## Purpose

The analytics engine converts lesson-progress and assessment observations into reproducible cohort indicators and monthly trends. It has no database, network client, scheduler, or mutable process state; callers provide the records to analyze.

## Domain flow

1. Callers create `analyticsengine.Dataset` records with cohort, learner, course/assessment, and `YYYY-MM` period identifiers.
2. `Analyze` validates required IDs, month format, unique progress and assessment identities, lesson totals, and finite assessment scores between zero and each assessment's maximum.
3. Progress completion is weighted across lessons: `100 * sum(completed) / sum(total)`. Scores are normalized per assessment and cohort averages use the arithmetic mean of those percentages.
4. Cohort summaries aggregate all supplied periods. Period points are sorted chronologically and include completion/assessment deltas from the previous observed period; the first point has `HasPrevious == false`.
5. Cohort learner counts are the union of learners present in either record type. A cohort with assessment-only data remains in the report.

Periods with no assessments have an average of zero; therefore the assessment delta describes the observed period metric, not a significance estimate. Assessment means treat each assessment equally after normalization; they are not weighted by maximum points.

## Packages

- `internal/analyticsengine`: typed records, validation, cohort aggregation, and period trend calculations.
- `cmd/demo`: sample two-period analysis.
- `docs/index.html`: static GitHub Pages overview.

## Boundaries

The output is descriptive, not a causal or predictive model. The engine does not calculate rankings, infer demographic traits, persist learner identifiers, or recommend interventions. Deploying systems remain responsible for access control, consent, data minimization, and appropriate interpretation.
