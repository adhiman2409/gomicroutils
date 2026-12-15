package hrms

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type EmployeeSummary struct {
	ID                                primitive.ObjectID `bson:"_id"`
	EmployeeId                        string             `bson:"employee_id"`
	FullName                          string             `bson:"full_name"`
	DOB                               string             `bson:"dob"`
	PhoneNumber                       string             `bson:"phone_number"`
	EmailId                           string             `bson:"email_id"`
	EmployeeType                      string             `bson:"employee_type"`
	Department                        string             `bson:"department"`
	Designation                       string             `bson:"designation"`
	Role                              string             `bson:"role"`
	JoiningDate                       string             `bson:"joining_date"`
	JoiningDay                        int64              `bson:"joining_day"`
	JoiningMonth                      int64              `bson:"joining_month"`
	JoiningYear                       int64              `bson:"joining_year"`
	EmploymentStatus                  string             `bson:"employment_status"`
	ProbationOrTrainingPeriodInMonths int64              `bson:"probation_or_training_period_in_months"`
	ConfirmationDate                  string             `bson:"confirmation_date"`
	IsRotationalShift                 bool               `bson:"is_rotational_shift"`
	CurrentProduct                    string             `bson:"current_product"`
	CurrentProject                    string             `bson:"current_project"`
	CurrentClient                     string             `bson:"current_client"`
	IsBillable                        bool               `bson:"is_billable"`
	OfficeLocation                    string             `bson:"office_location"`
	WorkLocation                      string             `bson:"work_location"`
	ReportingManagerName              string             `bson:"reporting_manager"`
	ReportingManagerId                string             `bson:"reporting_manager_id"`
	ReportingManagerEmail             string             `bson:"reporting_manager_email"`
	TeamLeadName                      string             `bson:"team_lead"`
	TeamLeadId                        string             `bson:"team_lead_id"`
	TeamLeadEmail                     string             `bson:"team_lead_email"`
	SupervisorName                    string             `bson:"supervisor_name"`
	SupervisorId                      string             `bson:"supervisor_id"`
	SupervisorEmail                   string             `bson:"supervisor_email"`
	NewJoineeRewardId                 string             `bson:"new_joinee_reward_id"`
	ImgURL                            string             `bson:"img_url"`
	ReleavingDate                     string             `bson:"releaving_date"`
	MarkedReleavedOn                  time.Time          `bson:"marked_releaved_on"`
	IsProfileEditingLocked            bool               `bson:"is_profile_editing_locked"`
	IsOnProjectHolidayCalendar        bool               `bson:"is_on_project_holiday_calendar"`
	HolidayCalendarProjectId          string             `bson:"holiday_calendar_project_id"`
	Country                           string             `bson:"country"`
	State                             string             `bson:"state"`
	City                              string             `bson:"city"`
	OfficeLabel                       string             `bson:"office_label"`
	TimeZone                          string             `bson:"time_zone"`
	RegexText                         string             `bson:"regex_text"`
	CreatedBy                         string             `bson:"created_by"`
	CreatedAt                         time.Time          `bson:"created_at"`
	UpdatedAt                         time.Time          `bson:"updated_at"`
}

type EmployeeAppPermission struct {
	EmployeeID                    string    `bson:"employee_id"`
	EmployeeStatus                string    `bson:"employee_status"`
	DeviceId                      string    `bson:"device_id"`
	IsCameraPermissionAvailable   bool      `bson:"is_camera_permission_available"`
	IsLocationPermissionAvailable bool      `bson:"is_location_permission_available"`
	CreatedAt                     time.Time `bson:"created_at"`
	UpdatedAt                     time.Time `bson:"updated_at"`
}
