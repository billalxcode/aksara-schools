package models

import (
	"time"

	"go.laravel.com/date"

	academicsmodels "app/modules/academics/models"
	platformmodels "app/modules/platform/models"
)

// AssignmentRole is what a teacher does in a class.
type AssignmentRole string

const (
	AssignmentSubjectTeacher  AssignmentRole = "subject_teacher"
	AssignmentHomeroomTeacher AssignmentRole = "homeroom_teacher"
	AssignmentCoTeacher       AssignmentRole = "co_teacher"
	AssignmentTeamTeaching    AssignmentRole = "team_teaching"
	AssignmentDepartmentLead  AssignmentRole = "department_lead"
	AssignmentExamInvigilator AssignmentRole = "exam_invigilator"
	AssignmentClubCoach       AssignmentRole = "club_coach"
	AssignmentEvent           AssignmentRole = "event"
	AssignmentSubstitute      AssignmentRole = "substitute"
)

// Valid reports whether r is a role the application recognizes.
func (r AssignmentRole) Valid() bool {
	switch r {
	case AssignmentSubjectTeacher, AssignmentHomeroomTeacher, AssignmentCoTeacher, AssignmentTeamTeaching,
		AssignmentDepartmentLead, AssignmentExamInvigilator, AssignmentClubCoach, AssignmentEvent, AssignmentSubstitute:
		return true
	}

	return false
}

// TeacherAssignment places a teacher in a class for a subject and period.
// Ending it keeps the row as history.
type TeacherAssignment struct {
	ID             int64          `json:"id"`
	SchoolID       int64          `json:"school_id"`
	TeacherID      int64          `json:"teacher_id"`
	SubjectID      int64          `json:"subject_id"`
	ClassID        int64          `json:"class_id"`
	AcademicYearID int64          `json:"academic_year_id"`
	TermID         *int64         `json:"term_id"`
	Role           AssignmentRole `json:"role"`
	StartedOn      date.Date      `json:"started_on"`
	EndedOn        *date.Date     `json:"ended_on"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`

	School       *platformmodels.School        `json:"school,omitzero" model:"belongs_to"`
	Teacher      *Teacher                      `json:"teacher,omitzero" model:"belongs_to"`
	Subject      *academicsmodels.Subject      `json:"subject,omitzero" model:"belongs_to"`
	Class        *academicsmodels.Class        `json:"class,omitzero" model:"belongs_to"`
	AcademicYear *academicsmodels.AcademicYear `json:"academic_year,omitzero" model:"belongs_to"`
	Term         *academicsmodels.Term         `json:"term,omitzero" model:"belongs_to"`
}
