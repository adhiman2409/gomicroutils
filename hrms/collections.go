package hrms

import (
	"strings"

	"go.mongodb.org/mongo-driver/mongo"
)

const TEMPLATE_COLLECTION_USERS = "template-users"

const AUTH_COLLECTION_THIRD_PARTY_API_KEYS = "auth-third-party-api-keys"
const AUTH_COLLECTION_SELF_REGISTRATION = "auth-self-registration"
const AUTH_COLLECTION_ORG_SIDEBAR_CONFIG = "auth-org-sidebar-config"
const AUTH_COLLECTION_EMPLOYEE_SIDEBAR_CONFIG = "auth-employee-sidebar-config"
const AUTH_COLLECTION_MODULE_ACCESS_CONFIG = "auth-module-access-config"
const AUTH_COLLECTION_DEVICE_SHIFTING_ATTEMPTS = "auth-device-shifting-attempts"

const ORG_COLLECTION_ORGANIZATION = "organization"
const ORG_COLLECTION_DEPARTMENTS = "org-departments"
const ORG_COLLECTION_DOCUMENTS = "org-documents"
const ORG_COLLECTION_EMPLOYEE_TYPE = "org-employee-types"
const ORG_COLLECTION_HIERARCHY_TREE = "org-hierarchy-tree"
const ORG_COLLECTION_PERMISSIONS = "org-permissions"
const ORG_COLLECTION_AUTH = "auth"
const ORG_COLLECTION_ATTENDANCE_CONF = "org-attendance-conf"
const ORG_COLLECTION_HOLIDAYS = "org-holidays"
const ORG_COLLECTION_LEAVES_CONF = "org-leaves-conf"
const ORG_COLLECTION_MARQUE = "org-marque"
const ORG_COLLECTION_POST = "org-post"
const ORG_COLLECTION_POLL = "org-poll"
const ORG_COLLECTION_ROLES = "org-roles"
const ORG_COLLECTION_INVENTORY = "org-inventory"
const ORG_COLLECTION_ASSIGN_ASSET = "org-assign-asset"
const ORG_COLLECTION_INVENTORY_DEPARTMENT = "org-inventory-department"
const ORG_COLLECTION_INVENTORY_STORE = "org-inventory-store"
const ORG_COLLECTION_INVENTORY_BUCKET = "org-inventory-bucket"
const ORG_COLLECTION_CLIENT_ID_COUNTER = "org-client-id-counter"
const ORG_COLLECTION_CLIENT_INFO = "org-client-info"
const ORG_COLLECTION_CLIENT_PROJECT_ID_COUNTER = "org-client-project-id-counter"
const ORG_COLLECTION_CLIENT_PROJECT_INFO = "org-client-project-info"
const ORG_COLLECTION_CLIENT_CONTACT_INFO = "org-client-contact-info"
const ORG_COLLECTION_CLIENT_MEETING_INFO = "org-client-meeting-info"
const ORG_COLLECTION_CLIENT_HOLIDAYS = "org-client_holidays"
const ORG_COLLECTION_POLICY = "org-policy"
const ORG_COLLECTION_POLICY_STATS = "org-policy-stats"
const ORG_COLLECTION_APPLICATION_PERMISSION_STATS = "org-application-permission-stats"
const ORG_COLLECTION_SALARY_COMPONENTS = "org-salary_components"
const ORG_COLLECTION_SALARY_GROUPS = "org-salary_groups"
const ORG_COLLECTION_SALARY_STRUCTURES = "org-salary_structures"
const ORG_COLLECTION_OFFER_LETTERS = "org-offer-letters"
const ORG_COLLECTION_OFFER_LETTER_ANNEXURES = "org-offer-letter-annexures"
const ORG_COLLECTION_EMPLOYEE_SHIFTS = "org-employee-shifts"
const ORG_COLLECTION_FOCUS_CATEGORIES = "org-focus-categories"
const ORG_COLLECTION_FOCUS_APPLICATIONS = "org-focus-applications"

const ORG_COLLECTION_BUDGET_DEPARTMENTS = "org-budget-departments"
const ORG_COLLECTION_BUDGET_HISTORY_DEPARTMENTS = "org-budget-history-departments"
const ORG_COLLECTION_BUDGET_ID_COUNTER = "org-budget-id-counter"
const ORG_COLLECTION_DEPARTMENT_DAILY_STATS = "org-department-daily-stats"
const ORG_COLLECTION_COMPANY_HEADS = "org-company_heads"
const ORG_COLLECTION_COMPANY_OFFICE_LOCATIONS = "org-company-office-locations"
const TENANT_COLLECTION_ORGANIZATION_CONFIGURATIONS = "tenant-organization-configurations"

const DEPARTMENT_COLLECTION_DESIGNATIONS = "department-designations"
const DEPARTMENT_COLLECTION_ATTENDANCE_CONF = "department-attendance-conf"

const EMPLOYEE_COLLECTION_PERSONAL = "employee-personal"
const EMPLOYEE_COLLECTION_PROFESSIONAL = "employee-professional"
const EMPLOYEE_COLLECTION_DOCUMENTS = "employee-documents"
const EMPLOYEE_COLLECTION_SUMMARY = "employee-summary"
const EMPLOYEE_COLLECTION_ATTENDANCE_CONF = "employee-attendance-conf"
const EMPLOYEE_COLLECTION_ATTENDANCE = "employee-attendance"
const EMPLOYEE_COLLECTION_GEO_TRACKING_DAILY_REPORT = "employee-geo-tracking-daily-report"
const EMPLOYEE_COLLECTION_DAILY_ATN_OBJECT = "employee-daily-atn-object"
const EMPLOYEE_COLLECTION_LEAVES = "employee-leaves"
const EMPLOYEE_COLLECTION_LEAVE_ID_COUNTER = "employee-leave-id-counter"
const EMPLOYEE_COLLECTION_MANUAL_LEAVES = "employee-manual-leaves"

const EMPLOYEE_COLLECTION_LEAVE_STATS = "employee-leave-stats"
const EMPLOYEE_COLLECTION_BATTERY_STATS = "employee-battery-stats"
const EMPLOYEE_COLLECTION_QUALIFICATION = "employee-qualification"
const EMPLOYEE_COLLECTION_CERTIFICATE_AND_TRAINING = "employee-cert-and-training"
const EMPLOYEE_COLLECTION_ATTENDANCE_REGULARIZATION = "employee-attendance-regularization"
const EMPLOYEE_COLLECTION_REWARD = "employee-rewards"
const EMPLOYEE_COLLECTION_TECH_INFO = "employee-tech-info"
const EMPLOYEE_COLLECTION_ASSET = "employee-assets"
const EMPLOYEE_COLLECTION_BANK = "employee-banks"
const EMPLOYEE_COLLECTION_ASSET_COUNTER = "employee-asset-counter"
const EMPLOYEE_COLLECTION_LEAVES_CARRY_FORWARD = "employee-leaves-carry-forward"
const EMPLOYEE_COLLECTION_INCREMENT_LETTERS = "employee-increment-letters"
const EMPLOYEE_COLLECTION_INCREMENT_LETTER_COUNTER = "employee-increment-letter-counter"
const EMPLOYEE_COLLECTION_RESTRICTED_HOLIDAYS = "employee-restricted-holidays"

const EMPLOYEE_COLLECTION_STATUS_HISTORY = "employee-status-history"

const REIMBURSEMENT_COLLECTION_EXPENSE_COUNTER = "reimbursement-expense-counter"
const REIMBURSEMENT_COLLECTION_EXPENSE = "reimbursement-expenses"

const JOBMGR_COLLECTION_JOBS = "jobmgr-jobs"
const JOBMGR_COLLECTION_PENDING_JOBS = "jobmgr-pending-jobs"
const JOBMGR_COLLECTION_APPLICATIONS = "jobmgr-applications"
const JOBMGR_COLLECTION_JOB_COUNTER = "jobmgr-job-counter"
const JOBMGR_COLLECTION_CANDIDATES = "jobmgr-candidates"
const JOBMGR_COLLECTION_RECRUITERS = "jobmgr-recruiters"
const JOBMGR_COLLECTION_APPLICATION_COUNTER = "jobmgr-application-counter"
const JOBMGR_COLLECTION_APPLICATION_STATUS = "jobmgr-application-status"
const JOBMGR_COLLECTION_CANDIDATE_COUNTER = "jobmgr-candidate-counter"
const JOBMGR_COLLECTION_ALLOCATION_TABLE = "jobmgr-allocation-table"
const JOBMGR_COLLECTION_DAILY_STATS = "jobmgr-daily-stats"
const JOBMGR_COLLECTION_CALCULATED_STATS = "jobmgr-calculated-stats"
const JOBMGR_COLLECTION_ERROR_RECORDS = "jobmgr-error-records"

const WORKER_COLLECTION_DOMAINS = "worker-domains"

const TICKET_COLLECTION_TICKET_CONFIGS = "ticket-ticket-configs"
const TICKET_COLLECTION_TICKETS = "ticket-tickets"
const TICKET_COLLECTION_TICKET_COUNTER = "ticket-ticket-counter"
const TICKET_COLLECTION_TICKET_LEADS = "ticket-ticket-leads"
const TICKET_COLLECTION_TICKET_APPROVALS = "ticket-ticket-approvals"
const TICKET_COLLECTION_TICKET_APPROVAL_COUNTERS = "ticket-ticket-approval-counter"

const TRAINING_COLLECTION_TRAININGS = "training-trainings"
const TRAINING_COLLECTION_ENROLLMENTS = "training-enrollments"
const TRAINING_COLLECTION_COUNTER = "training-counter"
const TRAINING_COLLECTION_ASSETS = "training-assets"
const TRAINING_COLLECTION_INVITE_BATCHES = "training-invite-batches"
const TRAINING_COLLECTION_QUIZZES = "training-quizzes"
const TRAINING_COLLECTION_QUIZ_ATTEMPTS = "training-quiz-attempts"
const TRAINING_COLLECTION_CERTIFICATES = "training-certificates"
const TRAINING_COLLECTION_CERT_TEMPLATES = "training-cert-templates"

const VOLUNTEER_COLLECTION_VOLUNTEER_COUNTER = "volunteer-volunteer-counter"
const VOLUNTEER_COLLECTION_REQUESTS = "volunteer-requests"
const VOLUNTEER_COLLECTION_VOLUNTEERS = "volunteer-volunteers"

const GSORG_COLLECTION_SCHOLARSHIP_REQUESTS = "gsorg-scholarship-requests"
const GSORG_COLLECTION_STUDENT_COUNTER = "gsorg-student-counter"
const GSORG_COLLECTION_DONATION_COUNTER = "gsorg-donation-counter"
const GSORG_COLLECTION_DONOR_COUNTER = "gsorg-donor-counter"
const GSORG_COLLECTION_SUBSCRIPTION_COUNTER = "gsorg-subscription-counter"
const GSORG_COLLECTION_DONATIONS = "gsorg-donations"
const GSORG_COLLECTION_DONATION_PAYMENTS = "gsorg-donation-payments"
const GSORG_COLLECTION_DONORS = "gsorg-donors"
const GSORG_COLLECTION_SUBSCRIPTIONS = "gsorg-subscriptions"
const GSORG_COLLECTION_PAYMENT_ORDERS = "gsorg-payment-orders"
const GSORG_COLLECTION_PAYMENT_PAYMENTS = "gsorg-payment-payments"
const GSORG_COLLECTION_PROCESSED_EVENTS = "gsorg-processed-events"

const NOTIFICATION_COLLECTION_DEVICES = "notification-devices"

const PAYMENT_COLLECTION_ORDERS = "payment-orders"
const PAYMENT_COLLECTION_PAYMENTS = "payment-payments"
const PAYMENT_COLLECTION_PAYMENT_DETAILS = "payment-payment-details"
const PAYMENT_COLLECTION_SUBSCRIPTION_DETAILS = "payment-subscription-details"
const PAYMENT_COLLECTION_SUBSCRIPTION_COUNTER = "payment-subscription-counter"
const PAYMENT_COLLECTION_TAX_DETAILS = "payment-tax-details"
const PAYMENT_COLLECTION_DISCOUNT_DETAILS = "payment-discount-details"
const PAYMENT_COLLECTION_DISCOUNT_COUNTER = "payment-discount-counter"
const PAYMENT_COLLECTION_INVOICE_COUNTER = "payment-invoice-counter"
const PAYMENT_COLLECTION_INVOICES = "payment-invoices"

const PAYMENT_COLLECTION_PROCESSED_EVENTS = "payment-processed-events"
const PAYMENT_COLLECTION_MONTHLY_USER_DATA = "payment-monthly-user-data"

const PAYMENTS_COLLECTION_PROCESSED_EVENTS = "payments-processed-events"
const PAYMENTS_COLLECTION_TAX_CONFIGS = "payments-tax-configs"
const PAYMENTS_COLLECTION_BILLING_CYCLE_CONFIGS = "payments-billing-cycle-configs"
const PAYMENTS_COLLECTION_SUBSCRIPTION_PAYMENTS = "payments-subscription-payments"
const PAYMENTS__COLLECTION_SUBSCRIPTION_PAYMENT_COUNTER = "payment-subscription-payment-counter"
const PAYMENTS_COLLECTION_TENANT_ADDRESS_COLLECTION = "payments-tenant-address-collection"
const PAYMENTS_BANK_DETAILS_COLLECTION = "payments-bank-details-collection"

const ATTENDANCE_COLLECTION_MONTHLY_TIMESHEET = "attendance-monthly-timesheet"
const ATTENDANCE_COLLECTION_MONTHLY_TIMESHEET_APPROVALS = "attendance-monthly-timesheet-approvals"
const ATTENDANCE_COLLECTION_OFF_DAY_WORK_REQUESTS = "attendance-off-day-work-requests"

const ANALYTIC_COLLECTION_ANALYTICS = "analytic-analytics"

const DOCUMENT_COLLECTION_DOCUMENT_LABELS = "document-document-labels"
const DOCUMENT_COLLECTION_DOCUMENT_CATEGORY_LABELS = "document-category-labels"
const DOCUMENT_COLLECTION_DOCUMENT_LIST_LABELS = "document-document-list-labels"

const DOCUMENT_COLLECTION_DOCUMENT_LISTS = "document-document-lists"

const CANDIDATE_COLLECTION_CANDIDATE_CANDIDATES = "candidate-candidates"

const INVENTORY_COLLECTION_INVENTORY_ASSETS = "inventory-assets"

const POLICYBAZAAR_COLLECTION_EMPLOYEE_INFO = "policybazaar-employee-info"

const PAYROLL_COLLECTION_EMPLOYEE_SALARY_INFO = "payroll-employee-salary-info"

const PAYROLL_COLLECTION_EMPLOYEE_SALARY_INFO_COUNTER = "payroll-employee-salary-info-counter"
const PAYROLL_COLLECTION_ORG_SALARY_CONFIGS = "payroll-organization-salary_configs"
const PAYROLL_COLLECTION_ORG_SALARY_CONFIG_TEMPLATES = "payroll-organization-salary_config_templates"
const PAYROLL_COLLECTION_EMP_SALARY_CONFIGS = "payroll-employee-salary_configs"
const PAYROLL_COLLECTION_TAX_REGIMES = "payroll-tax-regimes"
const PAYROLL_COLLECTION_SALARY_PROCESSING_REQUESTS = "payroll-salary-processing-requests"
const PAYROLL_COLLECTION_SALARY_PROCESSING_REQUEST_COUNTER = "payroll-salary-processing-request-counter"
const PAYROLL_COLLECTION_SALARY_PROCESSING_CONFIG = "payroll-salary-processing-config"

const PAYROLL_COLLECTION_EMPLOYEE_PAYROLL_MASTER = "payroll-employee-payroll-master"
const PAYROLL_COLLECTION_PAYROLL_ACCESS_CONTROL = "payroll-employee-payroll-access-control"
const PAYROLL_COLLECTION_RECURRING_MONTHLY_EXPENSE_CONFIG = "payroll-recurring-monthly-expense-config"

const KYC_COLLECTION_COMPANY_INFO = "kyc-company-info"
const KYC_COLLECTION_COMPANY_COUNTER = "kyc-company-counter"
const KYC_COLLECTION_MEETING_COUNTER = "kyc-meeting-counter"
const KYC_COLLECTION_MEETING_INFO = "kyc-meeting-info"
const KYC_COLLECTION_CONTACTS = "kyc-contacts"
const KYC_COLLECTION_DEALS = "kyc-deals"
const KYC_COLLECTION_CONTACT_COUNTER = "kyc-contact-counter"
const KYC_COLLECTION_DEALS_COUNTER = "kyc-deals-counter"
const KYC_COLLECTION_STICKY_NOTE = "kyc-sticky-notes"
const KYC_COLLECTION_LEAD_STAGES = "kyc-leads-stages"
const KYC_COLLECTION_LEAD_OFFERINGS = "kyc-leads-offerings"
const KYC_COLLECTION_LEAD_SOURCES = "kyc-lead-sources"
const KYC_COLLECTION_MEETING_STATUSES = "kyc-meeting-statuses"
const KYC_COLLECTION_LEAD_OFFERING_COUNTER = "kyc-lead-offering-counter"
const KYC_COLLECTION_PRODUCT_LOCATION_COUNTER = "kyc-product-location-counter"
const KYC_COLLECTION_INVOICES = "kyc-invoices"
const KYC_COLLECTION_VENDORS = "kyc-vendors"
const KYC_COLLECTION_VENDOR_COUNTER = "kyc-vendor-counter"
const KYC_COLLECTION_INVOICE_REQUESTS = "kyc-invoice-requests"
const KYC_COLLECTION_INVOICE_REQUEST_COUNTER = "kyc-invoice-request-counter"
const KYC_COLLECTION_PROJECT_TASK_STATES = "kyc-project-task-states"

// MASTER_COLLECTION_TENANT_MODES is the shared tenant-mode registry in the
// master database, one document per (domain, module). See package tenantmode.
const MASTER_COLLECTION_TENANT_MODES = "tenant-modes"
const KYC_COLLECTION_PROJECT_TASK_STATE_COUNTER = "kyc-project-task-state-counter"
const KYC_COLLECTION_PROJECT_TASK_ID_COUNTER = "kyc-project-task-id-counter"

const REJOVE_COLLECTION_DOCTORS = "rejove-doctors"
const REJOVE_COLLECTION_DOCTOR_COUNTER = "rejove-doctor-id-counter"
const REJOVE_COLLECTION_DOCTOR_CASE_COUNTER = "rejove-doctor-case-id-counter"
const REJOVE_COLLECTION_DOCTOR_PRACTICES = "rejove-doctor-practices"
const REJOVE_COLLECTION_CRM_CONFIGS = "rejove-crm-configs"
const REJOVE__COLLECTION_CASE_ALIGNER_ID_COUNTER = "rejove-case-aligner-id-counter"

const REJOVE_COLLECTION_PATIENT_COUNTER = "rejove-patient-id-counter"
const REJOVE_COLLECTION_PATIENTS = "rejove-patients"
const REJOVE_COLLECTION_PATIENT_CASES = "rejove-patient-cases"
const INVENTORY_COLLECTION_INVENTORY_CATEGORIES = "inventory-categories"
const INVENTORY_COLLECTION_INVENTORY_ASSET_CONFIG_FIELDS = "inventory-asset-config-fields"
const INVENTORY_VENDOR_INFO = "inventory-vendor-info"

const ACTIVITY_COLLECTION_ACTIVITY_MONITORING_ENTRIES = "activity-monitoring-entries"
const ACTIVITY_COLLECTION_EMPLOYEE_MONITOR_CONFIGS = "activity-employee-monitor-configs"
const ACTIVITY_COLLECTION_EMPLOYEE_ANALYTICS_REPORTS = "activity-employee-analytics-reports"
const ACTIVITY_COLLECTION_APPLICATION_UPDATES = "activity-application-updates"
const ACTIVITY_COLLECTION_APPLICATION_UPDATE_INFOS = "activity-application-update-infos"
const ACTIVITY_COLLECTION_CLIENT_HEARTBEATS = "activity-client-heartbeats"

const WORKER_COLLECTION_MONTHLY_LEAVES_STATS = "worker-monthly-leaves-stats"

const MAILER_COLLECTION_MAIL_TEMPLATES = "mailer-mail-templates"

const EMPLOYEE_DOCUMENT_OTP_COLLECTION = "employee-document-otp"

const TENANT_LEAVES_CONFIG_COLLECTION = "tenant-leaves-config"
const TENANT_WFH_CONFIG_COLLECTION = "tenant-wfh-config"

const EMPLOYEE_LEAVE_REVERT_REQUEST_COLLECTION = "employee-leave-revert-request"

const TENANT_RESIGNATION_CONFIG_COLLECTION = "tenant-resignation-config"

const EMPLOYEE_COLLECTION_APP_PERMISSIONS = "employee-app-permissions"

const TENANT_ATTENDANCE_CONFIG_COLLECTION = "tenant-attendance-config"

const TENANT_REIMBURSEMENT_CONFIG_COLLECTION = "tenant-reimbursement-config"

func GetOffDayWorkRequestsCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(ATTENDANCE_COLLECTION_OFF_DAY_WORK_REQUESTS)
}

func GetTenantReimbursementConfigCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.ReplaceAll(domain, ".", "_"))
	return db.Collection(TENANT_REIMBURSEMENT_CONFIG_COLLECTION)
}

func GetTenantAttendanceConfigCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(TENANT_ATTENDANCE_CONFIG_COLLECTION)
}

func GetEmployeeAppPermissionsCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(EMPLOYEE_COLLECTION_APP_PERMISSIONS)
}

func GetTenantResignationConfigCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(TENANT_RESIGNATION_CONFIG_COLLECTION)
}

func GetEmployeeLeaveRevertRequestCollection(client *mongo.Client, domain string) *mongo.Collection {
	return client.Database(strings.ReplaceAll(domain, ".", "_")).Collection(EMPLOYEE_LEAVE_REVERT_REQUEST_COLLECTION)
}

func GetTenantLeavesConfigCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.ReplaceAll(domain, ".", "_"))
	return db.Collection(TENANT_LEAVES_CONFIG_COLLECTION)
}

func GetTenantWFHConfigCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.ReplaceAll(domain, ".", "_"))
	return db.Collection(TENANT_WFH_CONFIG_COLLECTION)
}

func GetTicketApprovalsCollection(client *mongo.Client, domain string) *mongo.Collection {
	dbName := strings.Replace(domain, ".", "_", -1)
	return client.Database(dbName).Collection(TICKET_COLLECTION_TICKET_APPROVALS)
}

func GetTicketApprovalCounterCollection(client *mongo.Client, domain string) *mongo.Collection {
	dbName := strings.Replace(domain, ".", "_", -1)
	return client.Database(dbName).Collection(TICKET_COLLECTION_TICKET_APPROVAL_COUNTERS)
}

func GetEmpStatusHistoryCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.ReplaceAll(domain, ".", "_"))
	return db.Collection(EMPLOYEE_COLLECTION_STATUS_HISTORY)
}

func GetKYCVendorCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.ReplaceAll(domain, ".", "_"))
	return db.Collection(KYC_COLLECTION_VENDORS)
}

func GetKYCVendorCounterCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.ReplaceAll(domain, ".", "_"))
	return db.Collection(KYC_COLLECTION_VENDOR_COUNTER)
}

func GetKYCInvoiceCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.ReplaceAll(domain, ".", "_"))
	return db.Collection(KYC_COLLECTION_INVOICES)
}

func GetKYCLeadOfferingsCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.ReplaceAll(domain, ".", "_"))
	return db.Collection(KYC_COLLECTION_LEAD_OFFERINGS)
}

func GetKYCLeadOfferingCounterCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.ReplaceAll(domain, ".", "_"))
	return db.Collection(KYC_COLLECTION_LEAD_OFFERING_COUNTER)
}

func GetKYCProductLocationCounterCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.ReplaceAll(domain, ".", "_"))
	return db.Collection(KYC_COLLECTION_PRODUCT_LOCATION_COUNTER)
}

func GetKYCInvoiceRequestCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.ReplaceAll(domain, ".", "_"))
	return db.Collection(KYC_COLLECTION_INVOICE_REQUESTS)
}

func GetKYCInvoiceRequestCounterCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.ReplaceAll(domain, ".", "_"))
	return db.Collection(KYC_COLLECTION_INVOICE_REQUEST_COUNTER)
}

func GetEmployeeDocumentOTPCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.ReplaceAll(domain, ".", "_"))
	return db.Collection(EMPLOYEE_DOCUMENT_OTP_COLLECTION)
}

func GetMailerMailTemplatesCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.ReplaceAll(domain, ".", "_"))
	return db.Collection(MAILER_COLLECTION_MAIL_TEMPLATES)
}

func GetKYCLeadSourceCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.ReplaceAll(domain, ".", "_"))
	return db.Collection(KYC_COLLECTION_LEAD_SOURCES)
}

func GetCompanyHeadsCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(ORG_COLLECTION_COMPANY_HEADS)
}

func GetCompanyOfficeLocationsCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(ORG_COLLECTION_COMPANY_OFFICE_LOCATIONS)
}

func GetTenantOrganizationConfigurationsCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(TENANT_COLLECTION_ORGANIZATION_CONFIGURATIONS)
}

func GetKYCLeadStageCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.ReplaceAll(domain, ".", "_"))
	return db.Collection(KYC_COLLECTION_LEAD_STAGES)
}

func GetKYCMeetingStatusCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.ReplaceAll(domain, ".", "_"))
	return db.Collection(KYC_COLLECTION_MEETING_STATUSES)
}

func GetWorkerMonthlyLeavesStatsCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(WORKER_COLLECTION_MONTHLY_LEAVES_STATS)
}

func GetPaymentsTenantAddressCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(PAYMENTS_COLLECTION_TENANT_ADDRESS_COLLECTION)
}

func GetStickyNoteCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(KYC_COLLECTION_STICKY_NOTE)
}

func GetPaymentsBankDetailsCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(PAYMENTS_BANK_DETAILS_COLLECTION)
}

func GetOrgBudgetCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(ORG_COLLECTION_BUDGET_DEPARTMENTS)
}

func GetOrgBudgetHistoryCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(ORG_COLLECTION_BUDGET_HISTORY_DEPARTMENTS)
}

func GetOrgBudgetIdCounterCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(ORG_COLLECTION_BUDGET_ID_COUNTER)
}

func GetOrgDepartmentDailyStatsCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(ORG_COLLECTION_DEPARTMENT_DAILY_STATS)
}

func GetPaymentsProcessedEventsCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(PAYMENTS_COLLECTION_PROCESSED_EVENTS)
}

func GetPaymentsTaxConfigsCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(PAYMENTS_COLLECTION_TAX_CONFIGS)
}

func GetPaymentsBillingCycleConfigsCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(PAYMENTS_COLLECTION_BILLING_CYCLE_CONFIGS)
}

func GetPaymentsSubscriptionPaymentsCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(PAYMENTS_COLLECTION_SUBSCRIPTION_PAYMENTS)
}

func GetPaymentSubscriptionPaymentCounterCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(PAYMENTS__COLLECTION_SUBSCRIPTION_PAYMENT_COUNTER)
}

func GetActivityClientHeartbeatsCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(ACTIVITY_COLLECTION_CLIENT_HEARTBEATS)
}

func GetActivityApplicationUpdateInfosCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(ACTIVITY_COLLECTION_APPLICATION_UPDATE_INFOS)
}

func GetActivityApplicationUpdatesCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(ACTIVITY_COLLECTION_APPLICATION_UPDATES)
}

func GetActivityMonitoringEntriesCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(ACTIVITY_COLLECTION_ACTIVITY_MONITORING_ENTRIES)
}

func GetRejoveCRMConfigCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(REJOVE_COLLECTION_CRM_CONFIGS)
}

func GetRejoveCaseAlignerIdCounterCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(REJOVE__COLLECTION_CASE_ALIGNER_ID_COUNTER)
}

func GetEmployeeMonitorConfigsCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(ACTIVITY_COLLECTION_EMPLOYEE_MONITOR_CONFIGS)
}

func GetEmployeeAnalyticsReportsCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(ACTIVITY_COLLECTION_EMPLOYEE_ANALYTICS_REPORTS)
}

func GetKYCContactsCounterCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(KYC_COLLECTION_CONTACT_COUNTER)
}

func GetVendorInfoCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(INVENTORY_VENDOR_INFO)
}

func GetKYCDealCounterCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(KYC_COLLECTION_DEALS_COUNTER)
}

func GetInventoryCategoryCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(INVENTORY_COLLECTION_INVENTORY_CATEGORIES)
}

func GetInventoryAssetConfigFieldsCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(INVENTORY_COLLECTION_INVENTORY_ASSET_CONFIG_FIELDS)
}

func GetRejovePatientsCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(REJOVE_COLLECTION_PATIENTS)
}

func GetRejovePatientCasesCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(REJOVE_COLLECTION_PATIENT_CASES)
}

func GetRejoveDoctorsCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(REJOVE_COLLECTION_DOCTORS)
}

func GetRejoveDoctorCounterCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(REJOVE_COLLECTION_DOCTOR_COUNTER)
}

func GetRejoveDoctorCaseCounterCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(REJOVE_COLLECTION_DOCTOR_CASE_COUNTER)
}

func GetRejovePatientCounterCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(REJOVE_COLLECTION_PATIENT_COUNTER)
}

func GetRejoveDoctorPracticesCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(REJOVE_COLLECTION_DOCTOR_PRACTICES)
}

func GetKYCCompanyCounterCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(KYC_COLLECTION_COMPANY_COUNTER)
}

func GetKYCCompanyCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(KYC_COLLECTION_COMPANY_INFO)
}

func GetKYCContactsCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(KYC_COLLECTION_CONTACTS)
}

func GetKYCDealsCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(KYC_COLLECTION_DEALS)
}

func GetKYCMeetingCounterCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(KYC_COLLECTION_MEETING_COUNTER)
}

func GetKYCMeetingCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(KYC_COLLECTION_MEETING_INFO)
}

func GetPayrollAccessControlCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(PAYROLL_COLLECTION_PAYROLL_ACCESS_CONTROL)
}

func GetPayrollEmployeePayrollMasterCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(PAYROLL_COLLECTION_EMPLOYEE_PAYROLL_MASTER)
}

func GetPayrollSalaryProcessingRequestsCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(PAYROLL_COLLECTION_SALARY_PROCESSING_REQUESTS)
}

func GetPayrollSalaryProcessingRequestCounterCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(PAYROLL_COLLECTION_SALARY_PROCESSING_REQUEST_COUNTER)
}

func GetPayrollSalaryProcessingConfigCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(PAYROLL_COLLECTION_SALARY_PROCESSING_CONFIG)
}

func GetPayrollTaxRegimesCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(PAYROLL_COLLECTION_TAX_REGIMES)
}

func GetPayrollEmployeeSalaryInfoCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(PAYROLL_COLLECTION_EMPLOYEE_SALARY_INFO)
}

func GetPayrollEmployeeSalaryInfoCounterCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(PAYROLL_COLLECTION_EMPLOYEE_SALARY_INFO_COUNTER)
}

func GetKYCProjectTaskStatesCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(KYC_COLLECTION_PROJECT_TASK_STATES)
}

func GetKYCProjectTaskStateCounterCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(KYC_COLLECTION_PROJECT_TASK_STATE_COUNTER)
}

func GetKYCProjectTaskIdCounterCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(KYC_COLLECTION_PROJECT_TASK_ID_COUNTER)
}

func GetPolicyBazaarEmployeeInfoCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(POLICYBAZAAR_COLLECTION_EMPLOYEE_INFO)
}

func GetInventoryAssestCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(INVENTORY_COLLECTION_INVENTORY_ASSETS)
}

func GetDocumentListCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(DOCUMENT_COLLECTION_DOCUMENT_LISTS)
}

func GetDocumentLabelsCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(DOCUMENT_COLLECTION_DOCUMENT_LABELS)
}

func GetDocumentCategoryLabelsCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(DOCUMENT_COLLECTION_DOCUMENT_CATEGORY_LABELS)
}

func GetDocumentListLabelsCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(DOCUMENT_COLLECTION_DOCUMENT_LIST_LABELS)
}

func GetCandidateCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(CANDIDATE_COLLECTION_CANDIDATE_CANDIDATES)
}

func GetPaymentOrdersCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(PAYMENT_COLLECTION_ORDERS)
}

func GetPaymentPaymentsCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(PAYMENT_COLLECTION_PAYMENTS)
}

func GetPaymentSubscriptionDetailsCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(PAYMENT_COLLECTION_SUBSCRIPTION_DETAILS)
}

func GetPaymentSubscriptionCounterCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(PAYMENT_COLLECTION_SUBSCRIPTION_COUNTER)
}

func GetPaymentTaxDetailsCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(PAYMENT_COLLECTION_TAX_DETAILS)
}

func GetPaymentDiscountDetailsCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(PAYMENT_COLLECTION_DISCOUNT_DETAILS)
}

func GetPaymentDiscountCounterCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(PAYMENT_COLLECTION_DISCOUNT_COUNTER)
}

func GetPaymentInvoiceCounterCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(PAYMENT_COLLECTION_INVOICE_COUNTER)
}

func GetPaymentInvoicesCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(PAYMENT_COLLECTION_INVOICES)
}

func GetPaymentProcessedEventsCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(PAYMENT_COLLECTION_PROCESSED_EVENTS)
}

func GetPaymentMonthlyUserDataCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(PAYMENT_COLLECTION_MONTHLY_USER_DATA)
}

func GetAttendanceMonthlyTimeSheetCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(ATTENDANCE_COLLECTION_MONTHLY_TIMESHEET)
}

func GetAttendanceMonthlyTimeSheetApprovalsCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(ATTENDANCE_COLLECTION_MONTHLY_TIMESHEET_APPROVALS)
}

func GetAnalyticsCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(ANALYTIC_COLLECTION_ANALYTICS)
}

func GetGSOrgProcessedEventsCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(GSORG_COLLECTION_PROCESSED_EVENTS)
}

func GetNotificationDevicesCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(NOTIFICATION_COLLECTION_DEVICES)
}

func GetOrgCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(ORG_COLLECTION_ORGANIZATION)
}

func GetDailyAttendanceObjectCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(EMPLOYEE_COLLECTION_DAILY_ATN_OBJECT)
}

func GetOrgAuthCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(ORG_COLLECTION_AUTH)
}

func GetOrgLeaveConfCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(ORG_COLLECTION_LEAVES_CONF)
}

func GetOrgDepartmentCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(ORG_COLLECTION_DEPARTMENTS)
}

func GetOrgDocumentCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(ORG_COLLECTION_DOCUMENTS)
}

func GetOrgHolidayCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(ORG_COLLECTION_HOLIDAYS)
}

func GetOrgRolesCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(ORG_COLLECTION_ROLES)
}

func GetOrgPermissionsCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(ORG_COLLECTION_PERMISSIONS)
}

func GetOrgEmployeeTypeCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(ORG_COLLECTION_EMPLOYEE_TYPE)
}

func GetOrgHierarchyTreeCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(ORG_COLLECTION_HIERARCHY_TREE)
}

func GetAuthThirdPartyAPIKeysCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(AUTH_COLLECTION_THIRD_PARTY_API_KEYS)
}

func GetAuthOrgSidebarConfigCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(AUTH_COLLECTION_ORG_SIDEBAR_CONFIG)
}

func GetAuthEmployeeSidebarConfigCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(AUTH_COLLECTION_EMPLOYEE_SIDEBAR_CONFIG)
}

func GetAuthModuleAccessConfigCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(AUTH_COLLECTION_MODULE_ACCESS_CONFIG)
}

func GetAuthDeviceShiftingAttemptsCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(AUTH_COLLECTION_DEVICE_SHIFTING_ATTEMPTS)
}

func GetAuthSelfRegistrationCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(AUTH_COLLECTION_SELF_REGISTRATION)
}

func GetOrgAttendanceConfCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(ORG_COLLECTION_ATTENDANCE_CONF)
}

func GetEmpPersonalCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(EMPLOYEE_COLLECTION_PERSONAL)
}

func GetEmpProfessionalCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(EMPLOYEE_COLLECTION_PROFESSIONAL)
}

func GetEmpDocumentCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(EMPLOYEE_COLLECTION_DOCUMENTS)
}

func GetEmpSummaryCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(EMPLOYEE_COLLECTION_SUMMARY)
}

func GetEmpGeoTrackingDailyReportCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(EMPLOYEE_COLLECTION_GEO_TRACKING_DAILY_REPORT)
}

func GetEmpAttendanceConfCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(EMPLOYEE_COLLECTION_ATTENDANCE_CONF)
}

func GetEmpAttendanceCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(EMPLOYEE_COLLECTION_ATTENDANCE)
}

func GetEmpLeavesCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(EMPLOYEE_COLLECTION_LEAVES)
}

func GetEmpLeaveIdCounterCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(EMPLOYEE_COLLECTION_LEAVE_ID_COUNTER)
}

func GetEmpManualLeavesCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(EMPLOYEE_COLLECTION_MANUAL_LEAVES)
}

func GetDocumentCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(EMPLOYEE_COLLECTION_DOCUMENTS)
}

func GetDepDesignationCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(DEPARTMENT_COLLECTION_DESIGNATIONS)
}

func GetDepAttendanceConfCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(DEPARTMENT_COLLECTION_ATTENDANCE_CONF)
}

func GetOrgHolidaysCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(ORG_COLLECTION_HOLIDAYS)
}

func GetEmpLeaveStatsCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(EMPLOYEE_COLLECTION_LEAVE_STATS)
}

func GetEmpBatteryStatsCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(EMPLOYEE_COLLECTION_BATTERY_STATS)
}

func GetOrgMarqueCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(ORG_COLLECTION_MARQUE)
}

func GetOrgPostCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(ORG_COLLECTION_POST)
}

func GetOrgPollCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(ORG_COLLECTION_POLL)
}

func GetEmpQualificationCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(EMPLOYEE_COLLECTION_QUALIFICATION)
}

func GetOrgInventoryDepartmentCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(ORG_COLLECTION_INVENTORY_DEPARTMENT)
}

func GetOrgInventoryStoreCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(ORG_COLLECTION_INVENTORY_STORE)
}

func GetOrgInventoryBucketCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(ORG_COLLECTION_INVENTORY_BUCKET)
}

func GetOrgInventoryCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(ORG_COLLECTION_INVENTORY)
}

func GetOrgAssignAssetCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(ORG_COLLECTION_ASSIGN_ASSET)
}

func GetEmpCertAndTrainingCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(EMPLOYEE_COLLECTION_CERTIFICATE_AND_TRAINING)
}

func GetOrgClientInfoCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(ORG_COLLECTION_CLIENT_INFO)
}

func GetOrgClientProjectInfoCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(ORG_COLLECTION_CLIENT_PROJECT_INFO)
}

func GetOrgClientContactInfoCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(ORG_COLLECTION_CLIENT_CONTACT_INFO)
}

func GetOrgClientIdCounterCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(ORG_COLLECTION_CLIENT_ID_COUNTER)
}

func GetOrgClientProjectIdCounterCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(ORG_COLLECTION_CLIENT_PROJECT_ID_COUNTER)
}

func GetOrgClientMeetingInfoCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(ORG_COLLECTION_CLIENT_MEETING_INFO)
}

func GetOrgClientHolidaysCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(ORG_COLLECTION_CLIENT_HOLIDAYS)
}

func GetOrgPolicyCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(ORG_COLLECTION_POLICY)
}

func GetOrgSalaryComponentsCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(ORG_COLLECTION_SALARY_COMPONENTS)
}

func GetPayrollOrgSalaryConfigsCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(PAYROLL_COLLECTION_ORG_SALARY_CONFIGS)
}

func GetPayrollOrgSalaryConfigTemplatesCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(PAYROLL_COLLECTION_ORG_SALARY_CONFIG_TEMPLATES)
}

func GetPayrollEmployeeSalaryConfigsCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(PAYROLL_COLLECTION_EMP_SALARY_CONFIGS)
}

func GetPayrollRecurringMonthlyExpenseConfigCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(PAYROLL_COLLECTION_RECURRING_MONTHLY_EXPENSE_CONFIG)
}

func GetOrgSalaryStructuresCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(ORG_COLLECTION_SALARY_STRUCTURES)
}

func GetOrgOfferLettersCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(ORG_COLLECTION_OFFER_LETTERS)
}

func GetOrgOfferLetterAnnexuresCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(ORG_COLLECTION_OFFER_LETTER_ANNEXURES)
}

func GetOrgEmployeeShiftsCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(ORG_COLLECTION_EMPLOYEE_SHIFTS)
}

func GetOrgFocusApplicationsCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(ORG_COLLECTION_FOCUS_APPLICATIONS)
}

func GetOrgFocusCategoriesCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(ORG_COLLECTION_FOCUS_CATEGORIES)
}

func GetOrgSalaryGroupsCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(ORG_COLLECTION_SALARY_GROUPS)
}

func GetOrgPolicyStatsCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(ORG_COLLECTION_POLICY_STATS)
}

func GetOrgApplicationPermissionStatsCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(ORG_COLLECTION_APPLICATION_PERMISSION_STATS)
}

func GetEmpIncrementLettersCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(EMPLOYEE_COLLECTION_INCREMENT_LETTERS)
}

func GetEmpIncrementLetterCounterCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(EMPLOYEE_COLLECTION_INCREMENT_LETTER_COUNTER)
}

func GetEmpRestrictedHolidaysCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(EMPLOYEE_COLLECTION_RESTRICTED_HOLIDAYS)
}

func GetEmpAttendanceRegularizationCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(EMPLOYEE_COLLECTION_ATTENDANCE_REGULARIZATION)
}

func GetEmpRewardCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(EMPLOYEE_COLLECTION_REWARD)
}

func GetEmpTechInfoCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(EMPLOYEE_COLLECTION_TECH_INFO)
}

func GetEmpAssetCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(EMPLOYEE_COLLECTION_ASSET)
}

func GetEmpBankCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(EMPLOYEE_COLLECTION_BANK)
}

func GetEmpAssetCounterCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(EMPLOYEE_COLLECTION_ASSET_COUNTER)
}

func GetEmpLeavesCarryForwardCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(EMPLOYEE_COLLECTION_LEAVES_CARRY_FORWARD)
}

func GetExpenseCounterCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(REIMBURSEMENT_COLLECTION_EXPENSE_COUNTER)
}

func GetExpenseCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(REIMBURSEMENT_COLLECTION_EXPENSE)
}

func GetJobMgrJobsCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(JOBMGR_COLLECTION_JOBS)
}

func GetJobMgrPendingJobsCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(JOBMGR_COLLECTION_PENDING_JOBS)
}

func GetJobMgrApplicationsCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(JOBMGR_COLLECTION_APPLICATIONS)
}

func GetJobMgrJobCounterCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(JOBMGR_COLLECTION_JOB_COUNTER)
}

func GetJobMgrApplicationCounterCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(JOBMGR_COLLECTION_APPLICATION_COUNTER)
}

func GetJobMgrApplicationStatusCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(JOBMGR_COLLECTION_APPLICATION_STATUS)
}

func GetJobMgrCandidatesCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(JOBMGR_COLLECTION_CANDIDATES)
}

func GetJobMgrRecruitersCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(JOBMGR_COLLECTION_RECRUITERS)
}

func GetJobMgrCandidateCounterCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(JOBMGR_COLLECTION_CANDIDATE_COUNTER)
}

func GetJobMgrAllocationTableCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(JOBMGR_COLLECTION_ALLOCATION_TABLE)
}

func GetJobMgrDailyStatsCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(JOBMGR_COLLECTION_DAILY_STATS)
}

func GetJobMgrCalculatedStatsCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(JOBMGR_COLLECTION_CALCULATED_STATS)
}

func GetJobMgrErrorRecordsCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(JOBMGR_COLLECTION_ERROR_RECORDS)
}

func GetTicketTicketConfigCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(TICKET_COLLECTION_TICKET_CONFIGS)
}

func GetTicketTicketsCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(TICKET_COLLECTION_TICKETS)
}

func GetTicketTicketCounterCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(TICKET_COLLECTION_TICKET_COUNTER)
}

func GetTicketTicketLeadsCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(TICKET_COLLECTION_TICKET_LEADS)
}

func GetVolunteerCounterCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(VOLUNTEER_COLLECTION_VOLUNTEER_COUNTER)
}

func GetVolunteersCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(VOLUNTEER_COLLECTION_VOLUNTEERS)
}

func GetGSOrgScholarshipRequestCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(GSORG_COLLECTION_SCHOLARSHIP_REQUESTS)
}

func GetGSOrgStudentCounterCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(GSORG_COLLECTION_STUDENT_COUNTER)
}

func GetGSOrgDonationCounterCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(GSORG_COLLECTION_DONATION_COUNTER)
}

func GetGSOrgDonorCounterCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(GSORG_COLLECTION_DONOR_COUNTER)
}

func GetGSOrgSubscriptionCounterCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(GSORG_COLLECTION_SUBSCRIPTION_COUNTER)
}

func GetGSOrgDonationsCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(GSORG_COLLECTION_DONATIONS)
}

func GetGSOrgDonationPaymentsCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(GSORG_COLLECTION_DONATION_PAYMENTS)
}

func GetGSOrgDonorsCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(GSORG_COLLECTION_DONORS)
}

func GetGSOrgSubscriptionCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(GSORG_COLLECTION_SUBSCRIPTIONS)
}

func GetGSOrgPaymentOrdersCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(GSORG_COLLECTION_PAYMENT_ORDERS)
}

func GetGSOrgPaymentPaymentsCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(GSORG_COLLECTION_PAYMENT_PAYMENTS)
}

func GetVolunteerRequestsCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(VOLUNTEER_COLLECTION_REQUESTS)
}

func GetWorkerDomainCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(WORKER_COLLECTION_DOMAINS)
}

func GetTrainingTrainingsCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(TRAINING_COLLECTION_TRAININGS)
}

func GetTrainingEnrollmentsCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(TRAINING_COLLECTION_ENROLLMENTS)
}

func GetTrainingCounterCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(TRAINING_COLLECTION_COUNTER)
}

func GetTrainingAssetsCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(TRAINING_COLLECTION_ASSETS)
}

func GetTrainingInviteBatchesCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(TRAINING_COLLECTION_INVITE_BATCHES)
}

func GetTrainingQuizzesCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(TRAINING_COLLECTION_QUIZZES)
}

func GetTrainingQuizAttemptsCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(TRAINING_COLLECTION_QUIZ_ATTEMPTS)
}

func GetTrainingCertificatesCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(TRAINING_COLLECTION_CERTIFICATES)
}

func GetTrainingCertTemplatesCollection(client *mongo.Client, domain string) *mongo.Collection {
	db := client.Database(strings.Replace(domain, ".", "_", -1))
	return db.Collection(TRAINING_COLLECTION_CERT_TEMPLATES)
}
