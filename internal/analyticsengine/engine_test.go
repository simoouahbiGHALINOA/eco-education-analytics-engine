package analyticsengine

import (
	"errors"
	"math"
	"testing"
)

func TestAnalyzeComputesCompletionAssessmentAndCohortTrends(t *testing.T) {
	report, err := Analyze(Dataset{
		Progress: []ProgressRecord{
			{CohortID: "cohort-b", LearnerID: "learner-1", CourseID: "math", Period: "2026-02", CompletedLessons: 8, TotalLessons: 10},
			{CohortID: "cohort-b", LearnerID: "learner-2", CourseID: "math", Period: "2026-01", CompletedLessons: 10, TotalLessons: 10},
			{CohortID: "cohort-b", LearnerID: "learner-1", CourseID: "math", Period: "2026-01", CompletedLessons: 5, TotalLessons: 10},
			{CohortID: "cohort-b", LearnerID: "learner-2", CourseID: "math", Period: "2026-02", CompletedLessons: 0, TotalLessons: 10},
		},
		Assessments: []AssessmentRecord{
			{CohortID: "cohort-b", LearnerID: "learner-1", AssessmentID: "exam-2", Period: "2026-02", Score: 90, MaxScore: 100},
			{CohortID: "cohort-b", LearnerID: "learner-2", AssessmentID: "exam-1", Period: "2026-01", Score: 40, MaxScore: 50},
			{CohortID: "cohort-b", LearnerID: "learner-1", AssessmentID: "exam-1", Period: "2026-01", Score: 80, MaxScore: 100},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Cohorts) != 1 || report.Cohorts[0].Learners != 2 {
		t.Fatalf("unexpected cohort summary: %#v", report.Cohorts)
	}
	summary := report.Cohorts[0]
	if math.Abs(summary.CompletionRate-57.5) > 0.0001 || math.Abs(summary.AssessmentAverage-(250.0/3)) > 0.0001 {
		t.Fatalf("unexpected overall rates: %#v", summary)
	}
	if len(report.Trends) != 1 || len(report.Trends[0].Periods) != 2 {
		t.Fatalf("unexpected trend periods: %#v", report.Trends)
	}
	jan, feb := report.Trends[0].Periods[0], report.Trends[0].Periods[1]
	if jan.Period != "2026-01" || jan.CompletionRate != 75 || jan.AssessmentAverage != 80 || jan.HasPrevious {
		t.Fatalf("unexpected January baseline: %#v", jan)
	}
	if feb.Period != "2026-02" || feb.CompletionRate != 40 || feb.AssessmentAverage != 90 || !feb.HasPrevious || feb.CompletionDelta != -35 || feb.AssessmentDelta != 10 {
		t.Fatalf("unexpected February trend: %#v", feb)
	}
}

func TestAnalyzeIncludesAssessmentOnlyCohorts(t *testing.T) {
	report, err := Analyze(Dataset{Assessments: []AssessmentRecord{{CohortID: "cohort-z", LearnerID: "learner-9", AssessmentID: "quiz", Period: "2026-03", Score: 4, MaxScore: 5}}})
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Cohorts) != 1 || report.Cohorts[0].CompletionRate != 0 || report.Cohorts[0].AssessmentAverage != 80 || report.Cohorts[0].Learners != 1 {
		t.Fatalf("unexpected assessment-only cohort: %#v", report.Cohorts)
	}
}

func TestAnalyzeRejectsInvalidAndDuplicateRecords(t *testing.T) {
	cases := []struct {
		name    string
		dataset Dataset
	}{
		{name: "completed exceeds total", dataset: Dataset{Progress: []ProgressRecord{{CohortID: "c", LearnerID: "l", CourseID: "x", Period: "2026-01", CompletedLessons: 3, TotalLessons: 2}}}},
		{name: "invalid period", dataset: Dataset{Progress: []ProgressRecord{{CohortID: "c", LearnerID: "l", CourseID: "x", Period: "Jan 2026", TotalLessons: 1}}}},
		{name: "score above maximum", dataset: Dataset{Assessments: []AssessmentRecord{{CohortID: "c", LearnerID: "l", AssessmentID: "a", Period: "2026-01", Score: 11, MaxScore: 10}}}},
		{name: "non-finite score", dataset: Dataset{Assessments: []AssessmentRecord{{CohortID: "c", LearnerID: "l", AssessmentID: "a", Period: "2026-01", Score: math.NaN(), MaxScore: 10}}}},
		{name: "duplicate progress", dataset: Dataset{Progress: []ProgressRecord{{CohortID: "c", LearnerID: "l", CourseID: "x", Period: "2026-01", TotalLessons: 1}, {CohortID: "c", LearnerID: "l", CourseID: "x", Period: "2026-01", TotalLessons: 1}}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := Analyze(tc.dataset); !errors.Is(err, ErrInvalidDataset) {
				t.Fatalf("Analyze() error = %v, want ErrInvalidDataset", err)
			}
		})
	}
}
