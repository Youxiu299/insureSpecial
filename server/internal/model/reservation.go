package model

type Document struct {
	Name        string `json:"name"`
	Kind        string `json:"kind"`
	UploadedAt  string `json:"uploadedAt"`
	URL         string `json:"url,omitempty"`
	Size        int64  `json:"size,omitempty"`
	ContentType string `json:"contentType,omitempty"`
}

type TimelineEntry struct {
	Status string `json:"status"`
	Title  string `json:"title"`
	Detail string `json:"detail"`
	At     string `json:"at"`
	Actor  string `json:"actor"`
}

type Reservation struct {
	ID                   string          `json:"id"`
	Applicant            string          `json:"applicant"`
	Phone                string          `json:"phone"`
	VehicleUse           string          `json:"vehicleUse"`
	VehicleType          string          `json:"vehicleType"`
	HolderType           string          `json:"holderType"`
	Source               string          `json:"source"`
	PlateType            string          `json:"plateType"`
	PlateNo              string          `json:"plateNo"`
	Registered           bool            `json:"registered"`
	Status               string          `json:"status"`
	Overdue              bool            `json:"overdue"`
	Insurer              string          `json:"insurer"`
	Assignee             string          `json:"assignee"`
	ReviewReason         string          `json:"reviewReason"`
	PolicyNo             string          `json:"policyNo"`
	Premium              float64         `json:"premium"`
	PolicyStart          string          `json:"policyStart"`
	PolicyEnd            string          `json:"policyEnd"`
	AcceptedFor          string          `json:"acceptedFor"`
	Documents            []Document      `json:"documents"`
	Timeline             []TimelineEntry `json:"timeline"`
	SubmittedAt          string          `json:"submittedAt"`
	UpdatedAt            string          `json:"updatedAt"`
	RenewalStatus        string          `json:"renewalStatus,omitempty"`
	RenewalNote          string          `json:"renewalNote,omitempty"`
	RenewalNextContactAt string          `json:"renewalNextContactAt,omitempty"`
}

type ReservationInput struct {
	Applicant   string     `json:"applicant"`
	Phone       string     `json:"phone"`
	VehicleUse  string     `json:"vehicleUse"`
	VehicleType string     `json:"vehicleType"`
	HolderType  string     `json:"holderType"`
	Source      string     `json:"source"`
	PlateType   string     `json:"plateType"`
	PlateNo     string     `json:"plateNo"`
	Registered  bool       `json:"registered"`
	Documents   []Document `json:"documents"`
	Consent     bool       `json:"consent"`
}

type StatusUpdate struct {
	Status      string  `json:"status"`
	Insurer     string  `json:"insurer"`
	Assignee    string  `json:"assignee"`
	Reason      string  `json:"reason"`
	PolicyNo    string  `json:"policyNo"`
	Premium     float64 `json:"premium"`
	PolicyStart string  `json:"policyStart"`
	PolicyEnd   string  `json:"policyEnd"`
}

type RenewalRecord struct {
	ReservationID        string  `json:"reservationId"`
	Applicant            string  `json:"applicant"`
	Phone                string  `json:"phone"`
	VehicleType          string  `json:"vehicleType"`
	PlateNo              string  `json:"plateNo"`
	Insurer              string  `json:"insurer"`
	PolicyNo             string  `json:"policyNo"`
	PolicyStart          string  `json:"policyStart"`
	PolicyEnd            string  `json:"policyEnd"`
	Premium              float64 `json:"premium"`
	DaysRemaining        int     `json:"daysRemaining"`
	ReminderLevel        string  `json:"reminderLevel"`
	UpdatedAt            string  `json:"updatedAt"`
	RenewalStatus        string  `json:"renewalStatus,omitempty"`
	RenewalNote          string  `json:"renewalNote,omitempty"`
	RenewalNextContactAt string  `json:"renewalNextContactAt,omitempty"`
}

type Notice struct {
	ID            string `json:"id"`
	Type          string `json:"type"`
	Title         string `json:"title"`
	Detail        string `json:"detail"`
	ReservationID string `json:"reservationId,omitempty"`
	Recipient     string `json:"recipient"`
	Channel       string `json:"channel"`
	Status        string `json:"status"`
	Read          bool   `json:"read"`
	CreatedAt     string `json:"createdAt"`
}

type AuditLog struct {
	ID         string `json:"id"`
	Action     string `json:"action"`
	TargetType string `json:"targetType"`
	TargetID   string `json:"targetId,omitempty"`
	Detail     string `json:"detail"`
	Actor      string `json:"actor"`
	CreatedAt  string `json:"createdAt"`
}

type IntegrationLog struct {
	ID             string `json:"id"`
	ReservationID  string `json:"reservationId"`
	Insurer        string `json:"insurer"`
	Direction      string `json:"direction"`
	Event          string `json:"event"`
	Status         string `json:"status"`
	IdempotencyKey string `json:"idempotencyKey,omitempty"`
	Detail         string `json:"detail"`
	CreatedAt      string `json:"createdAt"`
}

type Account struct {
	Username     string `json:"username"`
	DisplayName  string `json:"displayName"`
	Role         string `json:"role"`
	Insurer      string `json:"insurer,omitempty"`
	PasswordHash string `json:"passwordHash"`
	Active       bool   `json:"active"`
	CreatedAt    string `json:"createdAt"`
	UpdatedAt    string `json:"updatedAt"`
}

type Session struct {
	Token       string `json:"token"`
	Username    string `json:"username"`
	DisplayName string `json:"displayName"`
	Role        string `json:"role"`
	Insurer     string `json:"insurer,omitempty"`
	ExpiresAt   string `json:"expiresAt"`
}

type ReportBucket struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

type ReportOverview struct {
	GeneratedAt    string         `json:"generatedAt"`
	Total          int            `json:"total"`
	Today          int            `json:"today"`
	Pending        int            `json:"pending"`
	Processing     int            `json:"processing"`
	Success        int            `json:"success"`
	Overdue        int            `json:"overdue"`
	CompletionRate float64        `json:"completionRate"`
	ByStatus       []ReportBucket `json:"byStatus"`
	ByInsurer      []ReportBucket `json:"byInsurer"`
	ByVehicleType  []ReportBucket `json:"byVehicleType"`
}

type RenewalFollowUpInput struct {
	Status        string `json:"status"`
	Note          string `json:"note"`
	NextContactAt string `json:"nextContactAt"`
}

type SystemConfig struct {
	CutoffTime         string              `json:"cutoffTime"`
	AnnualLimit        int                 `json:"annualLimit"`
	QueryAfterWorkdays int                 `json:"queryAfterWorkdays"`
	VehicleTypes       []string            `json:"vehicleTypes"`
	VehicleUses        []string            `json:"vehicleUses"`
	HolderTypes        []string            `json:"holderTypes"`
	PlateTypes         []string            `json:"plateTypes"`
	Sources            []string            `json:"sources"`
	Access             AccessControlConfig `json:"access"`
	InsurerCatalog     []InsurerConfig     `json:"insurerCatalog"`
}

type InsurerConfig struct {
	Name      string `json:"name"`
	Code      string `json:"code"`
	Enabled   bool   `json:"enabled"`
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
}

type MenuConfig struct {
	Key     string `json:"key"`
	Label   string `json:"label"`
	Path    string `json:"path"`
	Enabled bool   `json:"enabled"`
}

type RoleConfig struct {
	Key         string   `json:"key"`
	Label       string   `json:"label"`
	Permissions []string `json:"permissions"`
}

type AccessControlConfig struct {
	Menus []MenuConfig `json:"menus"`
	Roles []RoleConfig `json:"roles"`
}
