package models

import "time"

type Applicant struct {
	ID        int64     `json:"id"`
	FullName  string    `json:"full_name"`
	Phone     string    `json:"phone"`
	CreatedAt time.Time `json:"created_at"`
}

type Subject struct {
	ID    int64  `json:"id"`
	Code  string `json:"code"`
	Title string `json:"title"`
}

type Question struct {
	ID            int64  `json:"id"`
	SubjectID     int64  `json:"subject_id"`
	Text          string `json:"text"`
	OptionA       string `json:"option_a"`
	OptionB       string `json:"option_b"`
	OptionC       string `json:"option_c"`
	OptionD       string `json:"option_d"`
	ImagePath     string `json:"image_path,omitempty"`
	CorrectOption string `json:"correct_option,omitempty"`
	Difficulty    int    `json:"difficulty"`
	CreatedAt     time.Time
}

type TestSession struct {
	ID          int64      `json:"id"`
	ApplicantID int64      `json:"applicant_id"`
	Status      string     `json:"status"`
	StartedAt   time.Time  `json:"started_at"`
	ExpiresAt   time.Time  `json:"expires_at"`
	FinishedAt  *time.Time `json:"finished_at,omitempty"`
}

type SessionQuestion struct {
	SessionID  int64 `json:"session_id"`
	SubjectID  int64 `json:"subject_id"`
	QuestionID int64 `json:"question_id"`
}

type Answer struct {
	SessionID    int64  `json:"session_id"`
	QuestionID   int64  `json:"question_id"`
	ChosenOption string `json:"chosen_option"`
	IsCorrect    bool   `json:"is_correct"`
}

type TestScore struct {
	ID          int64     `json:"id"`
	ApplicantID int64     `json:"applicant_id"`
	SessionID   int64     `json:"session_id"`
	Tajik       float64   `json:"tajik"`
	Math        float64   `json:"math"`
	Chemistry   float64   `json:"chemistry"`
	Physics     float64   `json:"physics"`
	Total       float64   `json:"total"`
	CreatedAt   time.Time `json:"created_at"`
}

type Major struct {
	ID        int64  `json:"id"`
	Code      string `json:"code"`
	Title     string `json:"title"`
	Subgroup  string `json:"subgroup"`
	Cluster   int    `json:"cluster"`
	IsActive  bool   `json:"is_active"`
	CreatedAt time.Time
}

type MajorProfile struct {
	ID        int64   `json:"id"`
	MajorID   int64   `json:"major_id"`
	WTajik    float64 `json:"w_tajik"`
	WMath     float64 `json:"w_math"`
	WChem     float64 `json:"w_chem"`
	WPhys     float64 `json:"w_phys"`
	UpdatedAt time.Time
}

type HistoryScore struct {
	ID       int64   `json:"id"`
	MajorID  int64   `json:"major_id"`
	Year     int     `json:"year"`
	MinScore float64 `json:"min_score"`
	AvgScore float64 `json:"avg_score"`
	MaxScore float64 `json:"max_score"`
}

type Recommendation struct {
	ID           int64     `json:"id"`
	ApplicantID  int64     `json:"applicant_id"`
	SessionID    int64     `json:"session_id"`
	MajorID      int64     `json:"major_id"`
	FinalScore   float64   `json:"final_score"`
	FitScore     float64   `json:"fit_score"`
	ProfileMatch float64   `json:"profile_match"`
	CreatedAt    time.Time `json:"created_at"`
}

type ImportRow struct {
	MajorCode string   `json:"major_code"`
	Title     string   `json:"title"`
	Subgroup  string   `json:"subgroup"`
	Year      int      `json:"year"`
	MinScore  float64  `json:"min_score"`
	AvgScore  float64  `json:"avg_score"`
	MaxScore  float64  `json:"max_score"`
	WTajik    *float64 `json:"w_tajik,omitempty"`
	WMath     *float64 `json:"w_math,omitempty"`
	WChem     *float64 `json:"w_chem,omitempty"`
	WPhys     *float64 `json:"w_phys,omitempty"`
	IsActive  *bool    `json:"is_active,omitempty"`
}

type MajorStats struct {
	Major        Major
	Profile      MajorProfile
	MinScore     float64
	AvgScore     float64
	MaxScore     float64
	HistoryYears []int
}

type SubgroupRule struct {
	Name     string   `json:"name"`
	Subjects []string `json:"subjects"`
	MinSum   float64  `json:"min_sum"`
}

type QuestionImportRow struct {
	Text          string `json:"text"`
	OptionA       string `json:"option_a"`
	OptionB       string `json:"option_b"`
	OptionC       string `json:"option_c"`
	OptionD       string `json:"option_d"`
	CorrectOption string `json:"correct_option"`
	ImagePath     string `json:"image_path,omitempty"`
	Difficulty    int    `json:"difficulty"`
}
