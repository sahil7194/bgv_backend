package resources

import db "backend_bgv/db/sqlc"

// EmployeeResource is an employee as the API returns it (employees have no password).
type EmployeeResource struct {
	ID          int32   `json:"id"`
	FirstName   string  `json:"first_name"`
	LastName    *string `json:"last_name"`
	Gender      *string `json:"gender"`
	DateOfBirth *string `json:"date_of_birth"`
	Email       string  `json:"email"`
	Mobile      *string `json:"mobile"`
	// From the candidate form's personal step.
	FatherName    *string `json:"father_name"`
	MaritalStatus *string `json:"marital_status"`
	Nationality   *string `json:"nationality"`
	PhotoFile     *string `json:"photo_file"`
	IsActive      bool    `json:"is_active"`
	Company       *IDName `json:"company"`
	Lot           *IDName `json:"lot"`
	// VerificationStatus: the employee's overall status (an "employee" status).
	VerificationStatus *IDName `json:"verification_status"`
	CreatedAt          string  `json:"created_at"`
	UpdatedAt          string  `json:"updated_at"`
	DeletedAt          *string `json:"deleted_at"`
	// VerificationsCreated: only on create, the checks added from the lot's
	// settings per type, e.g. {"education": 2, "identity": 1}.
	VerificationsCreated map[string]int `json:"verifications_created,omitempty"`
}

// NewEmployeeResource fills the scalar fields; relations are set by the caller.
func NewEmployeeResource(e db.Employee) EmployeeResource {
	return EmployeeResource{
		ID:            e.ID,
		FirstName:     e.FirstName,
		LastName:      Text(e.LastName),
		Gender:        Text(e.Gender),
		DateOfBirth:   Date(e.DateOfBirth),
		Email:         e.Email,
		Mobile:        Text(e.Mobile),
		FatherName:    Text(e.FatherName),
		MaritalStatus: Text(e.MaritalStatus),
		Nationality:   Text(e.Nationality),
		PhotoFile:     Text(e.PhotoFile),
		IsActive:      e.IsActive,
		CreatedAt:     Timestamp(e.CreatedAt),
		UpdatedAt:     Timestamp(e.UpdatedAt),
		DeletedAt:     NullableTimestamp(e.DeletedAt),
	}
}
