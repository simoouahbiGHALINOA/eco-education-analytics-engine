package main

import (
	"fmt"
	"log"

	"github.com/simoouahbiGHALINOA/eco-education-analytics-engine/internal/analyticsengine"
)

func main() {
	report, err := analyticsengine.Analyze(analyticsengine.Dataset{
		Progress: []analyticsengine.ProgressRecord{
			{CohortID: "cohort-2026-a", LearnerID: "learner-101", CourseID: "math", Period: "2026-09", CompletedLessons: 7, TotalLessons: 10},
			{CohortID: "cohort-2026-a", LearnerID: "learner-102", CourseID: "math", Period: "2026-09", CompletedLessons: 9, TotalLessons: 10},
			{CohortID: "cohort-2026-a", LearnerID: "learner-101", CourseID: "math", Period: "2026-10", CompletedLessons: 9, TotalLessons: 10},
			{CohortID: "cohort-2026-a", LearnerID: "learner-102", CourseID: "math", Period: "2026-10", CompletedLessons: 10, TotalLessons: 10},
		},
		Assessments: []analyticsengine.AssessmentRecord{
			{CohortID: "cohort-2026-a", LearnerID: "learner-101", AssessmentID: "quiz-1", Period: "2026-09", Score: 76, MaxScore: 100},
			{CohortID: "cohort-2026-a", LearnerID: "learner-102", AssessmentID: "quiz-1", Period: "2026-09", Score: 88, MaxScore: 100},
			{CohortID: "cohort-2026-a", LearnerID: "learner-101", AssessmentID: "quiz-2", Period: "2026-10", Score: 84, MaxScore: 100},
			{CohortID: "cohort-2026-a", LearnerID: "learner-102", AssessmentID: "quiz-2", Period: "2026-10", Score: 92, MaxScore: 100},
		},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Cohort metrics: %+v\nPeriod trends: %+v\n", report.Cohorts, report.Trends)
}
