package analyticsengine

import (
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"
)

var ErrInvalidDataset = errors.New("invalid education analytics dataset")

type ProgressRecord struct {
	CohortID         string
	LearnerID        string
	CourseID         string
	Period           string
	CompletedLessons int
	TotalLessons     int
}

type AssessmentRecord struct {
	CohortID     string
	LearnerID    string
	AssessmentID string
	Period       string
	Score        float64
	MaxScore     float64
}

type Dataset struct {
	Progress    []ProgressRecord
	Assessments []AssessmentRecord
}

type CohortSummary struct {
	CohortID          string
	Learners          int
	CompletionRate    float64
	AssessmentAverage float64
	ProgressRecords   int
	AssessmentCount   int
}

type PeriodTrend struct {
	Period            string
	Learners          int
	CompletionRate    float64
	AssessmentAverage float64
	ProgressRecords   int
	AssessmentCount   int
	HasPrevious       bool
	CompletionDelta   float64
	AssessmentDelta   float64
}

type CohortTrend struct {
	CohortID string
	Periods  []PeriodTrend
}

type Report struct {
	Cohorts []CohortSummary
	Trends  []CohortTrend
}

type progressKey struct{ cohortID, learnerID, courseID, period string }
type assessmentKey struct{ cohortID, learnerID, assessmentID, period string }

type metrics struct {
	completed       int
	total           int
	assessmentTotal float64
	assessmentCount int
	progressRecords int
	learners        map[string]struct{}
}

func newMetrics() *metrics {
	return &metrics{learners: make(map[string]struct{})}
}

func (m *metrics) addLearner(id string) { m.learners[id] = struct{}{} }

func (m *metrics) completionRate() float64 {
	if m.total == 0 {
		return 0
	}
	return 100 * float64(m.completed) / float64(m.total)
}

func (m *metrics) assessmentAverage() float64 {
	if m.assessmentCount == 0 {
		return 0
	}
	return m.assessmentTotal / float64(m.assessmentCount)
}

func validPeriod(period string) bool {
	if len(period) != len("2006-01") {
		return false
	}
	parsed, err := time.Parse("2006-01", period)
	return err == nil && parsed.Format("2006-01") == period
}

// Analyze validates lesson progress and assessment records, then calculates
// cohort-wide metrics and chronological period-to-period trends.
func Analyze(dataset Dataset) (Report, error) {
	overall := make(map[string]*metrics)
	byPeriod := make(map[string]map[string]*metrics)
	seenProgress := make(map[progressKey]bool, len(dataset.Progress))
	seenAssessments := make(map[assessmentKey]bool, len(dataset.Assessments))
	getOverall := func(cohortID string) *metrics {
		if overall[cohortID] == nil {
			overall[cohortID] = newMetrics()
		}
		return overall[cohortID]
	}
	getPeriod := func(cohortID, period string) *metrics {
		if byPeriod[cohortID] == nil {
			byPeriod[cohortID] = make(map[string]*metrics)
		}
		if byPeriod[cohortID][period] == nil {
			byPeriod[cohortID][period] = newMetrics()
		}
		return byPeriod[cohortID][period]
	}

	for _, record := range dataset.Progress {
		if strings.TrimSpace(record.CohortID) == "" || strings.TrimSpace(record.LearnerID) == "" || strings.TrimSpace(record.CourseID) == "" || !validPeriod(record.Period) || record.TotalLessons <= 0 || record.CompletedLessons < 0 || record.CompletedLessons > record.TotalLessons {
			return Report{}, fmt.Errorf("%w: progress requires cohort, learner, course, valid period, and 0 <= completed <= total with total > 0", ErrInvalidDataset)
		}
		key := progressKey{record.CohortID, record.LearnerID, record.CourseID, record.Period}
		if seenProgress[key] {
			return Report{}, fmt.Errorf("%w: duplicate progress record for learner %q, course %q, period %q", ErrInvalidDataset, record.LearnerID, record.CourseID, record.Period)
		}
		seenProgress[key] = true
		for _, bucket := range []*metrics{getOverall(record.CohortID), getPeriod(record.CohortID, record.Period)} {
			bucket.completed += record.CompletedLessons
			bucket.total += record.TotalLessons
			bucket.progressRecords++
			bucket.addLearner(record.LearnerID)
		}
	}
	for _, record := range dataset.Assessments {
		if strings.TrimSpace(record.CohortID) == "" || strings.TrimSpace(record.LearnerID) == "" || strings.TrimSpace(record.AssessmentID) == "" || !validPeriod(record.Period) || math.IsNaN(record.Score) || math.IsInf(record.Score, 0) || math.IsNaN(record.MaxScore) || math.IsInf(record.MaxScore, 0) || record.MaxScore <= 0 || record.Score < 0 || record.Score > record.MaxScore {
			return Report{}, fmt.Errorf("%w: assessment requires IDs, valid period, and a finite score between zero and a positive maximum", ErrInvalidDataset)
		}
		key := assessmentKey{record.CohortID, record.LearnerID, record.AssessmentID, record.Period}
		if seenAssessments[key] {
			return Report{}, fmt.Errorf("%w: duplicate assessment %q for learner %q in %q", ErrInvalidDataset, record.AssessmentID, record.LearnerID, record.Period)
		}
		seenAssessments[key] = true
		percentage := 100 * record.Score / record.MaxScore
		for _, bucket := range []*metrics{getOverall(record.CohortID), getPeriod(record.CohortID, record.Period)} {
			bucket.assessmentTotal += percentage
			bucket.assessmentCount++
			bucket.addLearner(record.LearnerID)
		}
	}

	cohortIDs := make([]string, 0, len(overall))
	for cohortID := range overall {
		cohortIDs = append(cohortIDs, cohortID)
	}
	sort.Strings(cohortIDs)
	report := Report{Cohorts: make([]CohortSummary, 0, len(cohortIDs)), Trends: make([]CohortTrend, 0, len(cohortIDs))}
	for _, cohortID := range cohortIDs {
		bucket := overall[cohortID]
		report.Cohorts = append(report.Cohorts, CohortSummary{
			CohortID: cohortID, Learners: len(bucket.learners), CompletionRate: bucket.completionRate(),
			AssessmentAverage: bucket.assessmentAverage(), ProgressRecords: bucket.progressRecords, AssessmentCount: bucket.assessmentCount,
		})
		periods := byPeriod[cohortID]
		periodNames := make([]string, 0, len(periods))
		for period := range periods {
			periodNames = append(periodNames, period)
		}
		sort.Strings(periodNames)
		trend := CohortTrend{CohortID: cohortID, Periods: make([]PeriodTrend, 0, len(periodNames))}
		var previousCompletion, previousAssessment float64
		for index, period := range periodNames {
			periodMetrics := periods[period]
			point := PeriodTrend{
				Period: period, Learners: len(periodMetrics.learners), CompletionRate: periodMetrics.completionRate(),
				AssessmentAverage: periodMetrics.assessmentAverage(), ProgressRecords: periodMetrics.progressRecords,
				AssessmentCount: periodMetrics.assessmentCount, HasPrevious: index > 0,
			}
			if point.HasPrevious {
				point.CompletionDelta = point.CompletionRate - previousCompletion
				point.AssessmentDelta = point.AssessmentAverage - previousAssessment
			}
			trend.Periods = append(trend.Periods, point)
			previousCompletion, previousAssessment = point.CompletionRate, point.AssessmentAverage
		}
		report.Trends = append(report.Trends, trend)
	}
	return report, nil
}
