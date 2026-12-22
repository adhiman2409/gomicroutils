package hrms

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type OffDayWorkRequest struct {
	ID                 primitive.ObjectID `bson:"_id"`
	EmployeeId         string             `bson:"employee_id"`
	EmployeeName       string             `bson:"employee_name"`
	EmployeeEmail      string             `bson:"employee_email"`
	Department         string             `bson:"department"`
	Domain             string             `bson:"domain"`
	Day                string             `bson:"day"`
	Month              string             `bson:"month"`
	Year               string             `bson:"year"`
	OffDayType         string             `bson:"off_day_type"`
	IsPastRequest      bool               `bson:"is_past_request"`
	RequestedShiftType ShiftType          `bson:"requested_shift_type"`
	RequestedCheckIn   string             `bson:"requested_check_in"`
	RequestedCheckOut  string             `bson:"requested_check_out"`
	ApprovedShiftType  ShiftType          `bson:"approved_shift_type"`
	ApprovedCheckIn    string             `bson:"approved_check_in"`
	ApprovedCheckOut   string             `bson:"approved_check_out"`
	OrgCheckInTime     string             `bson:"org_check_in_time"`
	OrgCheckOutTime    string             `bson:"org_check_out_time"`
	IsOverlappedShift  bool               `bson:"is_overlapped_shift"`
	Reason             string             `bson:"reason"`
	ManagerId          string             `bson:"manager_id"`
	ManagerName        string             `bson:"manager_name"`
	ManagerEmail       string             `bson:"manager_email"`
	Status             string             `bson:"status"`
	ManagerRemarks     string             `bson:"manager_remarks"`
	ActionedBy         string             `bson:"actioned_by"`
	ActionedOn         string             `bson:"actioned_on"`
	WorkedAtClose      bool               `bson:"worked_at_close"`
	CompLeaveGranted   float32            `bson:"comp_leave_granted"`
	CreatedAt          time.Time          `bson:"created_at"`
	UpdatedAt          time.Time          `bson:"updated_at"`
}
