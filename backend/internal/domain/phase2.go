package domain

import "time"

// 1. Odontogram (Poli Gigi & Mulut)
type Odontogram struct {
	ID          string    `json:"id" db:"id"`
	VisitID     string    `json:"visit_id" db:"visit_id"`
	PatientID   string    `json:"patient_id" db:"patient_id"`
	DoctorID    string    `json:"doctor_id" db:"doctor_id"`
	ToothNumber string    `json:"tooth_number" db:"tooth_number"`
	Condition   string    `json:"condition" db:"condition"` // SOU, CAR, AMF, GIF, MIS, EXT, IMP, CRN
	Surface     *string   `json:"surface,omitempty" db:"surface"`
	Notes       *string   `json:"notes,omitempty" db:"notes"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

// 2. Child Growth Record (Kurva Tumbuh Kembang WHO)
type ChildGrowthRecord struct {
	ID              string    `json:"id" db:"id"`
	VisitID         string    `json:"visit_id" db:"visit_id"`
	PatientID       string    `json:"patient_id" db:"patient_id"`
	AgeMonths       int       `json:"age_months" db:"age_months"`
	Gender          string    `json:"gender" db:"gender"`
	WeightKg        float64   `json:"weight_kg" db:"weight_kg"`
	HeightCm        float64   `json:"height_cm" db:"height_cm"`
	HeadCircCm      *float64  `json:"head_circ_cm,omitempty" db:"head_circ_cm"`
	ZScoreWFA       *float64  `json:"zscore_wfa,omitempty" db:"zscore_wfa"`
	ZScoreHFA       *float64  `json:"zscore_hfa,omitempty" db:"zscore_hfa"`
	ZScoreWFH       *float64  `json:"zscore_wfh,omitempty" db:"zscore_wfh"`
	ZScoreBFA       *float64  `json:"zscore_bfa,omitempty" db:"zscore_bfa"`
	NutritionStatus string    `json:"nutrition_status" db:"nutrition_status"`
	StuntingStatus  string    `json:"stunting_status" db:"stunting_status"`
	RecordedBy      *string   `json:"recorded_by,omitempty" db:"recorded_by"`
	CreatedAt       time.Time `json:"created_at" db:"created_at"`
}

// 3. Prescription Templates (Paket Resep Dokter)
type PrescriptionTemplateItem struct {
	ID          string    `json:"id" db:"id"`
	TemplateID  string    `json:"template_id" db:"template_id"`
	ItemID      int       `json:"item_id" db:"item_id"`
	ItemName    string    `json:"item_name" db:"item_name"`
	Jumlah      int       `json:"jumlah" db:"jumlah"`
	Signa       string    `json:"signa" db:"signa"`
	AturanPakai string    `json:"aturan_pakai" db:"aturan_pakai"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
}

type PrescriptionTemplate struct {
	ID          string                     `json:"id" db:"id"`
	Name        string                     `json:"name" db:"name"`
	Category    string                     `json:"category" db:"category"`
	Description *string                    `json:"description,omitempty" db:"description"`
	DoctorID    *string                    `json:"doctor_id,omitempty" db:"doctor_id"`
	IsGlobal    bool                       `json:"is_global" db:"is_global"`
	CreatedAt   time.Time                  `json:"created_at" db:"created_at"`
	Items       []PrescriptionTemplateItem `json:"items,omitempty"`
}

// 4. Doctor & Nurse Fee Sharing
type DoctorFeeRule struct {
	ID          int       `json:"id" db:"id"`
	RoleTarget  string    `json:"role_target" db:"role_target"`
	ServiceType string    `json:"service_type" db:"service_type"`
	FeePercent  float64   `json:"fee_percent" db:"fee_percent"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
}

type DoctorFeeRecord struct {
	ID               string     `json:"id" db:"id"`
	InvoiceID        string     `json:"invoice_id" db:"invoice_id"`
	VisitID          string     `json:"visit_id" db:"visit_id"`
	PractitionerID   string     `json:"practitioner_id" db:"practitioner_id"`
	PractitionerName string     `json:"practitioner_name" db:"practitioner_name"`
	PractitionerRole string     `json:"practitioner_role" db:"practitioner_role"`
	ServiceName      string     `json:"service_name" db:"service_name"`
	ServiceAmount    float64    `json:"service_amount" db:"service_amount"`
	FeePercent       float64    `json:"fee_percent" db:"fee_percent"`
	FeeAmount        float64    `json:"fee_amount" db:"fee_amount"`
	Status           string     `json:"status" db:"status"` // PENDING, PAID
	DisbursedAt      *time.Time `json:"disbursed_at,omitempty" db:"disbursed_at"`
	CreatedAt        time.Time  `json:"created_at" db:"created_at"`
}

// 5. Insurance Claims (Piutang & Klaim Asuransi Swasta / BPJS)
type InsuranceClaim struct {
	ID             string     `json:"id" db:"id"`
	ClaimNumber    string     `json:"claim_number" db:"claim_number"`
	InvoiceID      string     `json:"invoice_id" db:"invoice_id"`
	VisitID        string     `json:"visit_id" db:"visit_id"`
	PatientID      string     `json:"patient_id" db:"patient_id"`
	PatientName    string     `json:"patient_name,omitempty" db:"patient_name"`
	NoRM           string     `json:"no_rm,omitempty" db:"no_rm"`
	GuarantorID    int        `json:"guarantor_id" db:"guarantor_id"`
	GuarantorName  string     `json:"guarantor_name" db:"guarantor_name"`
	PolicyNumber   string     `json:"policy_number" db:"policy_number"`
	SEPNumber      *string    `json:"sep_number,omitempty" db:"sep_number"`
	ClaimAmount    float64    `json:"claim_amount" db:"claim_amount"`
	ApprovedAmount float64    `json:"approved_amount" db:"approved_amount"`
	Status         string     `json:"status" db:"status"` // DRAFT, SUBMITTED, VERIFIED, APPROVED, REJECTED, SETTLED
	SubmissionDate string     `json:"submission_date" db:"submission_date"`
	SettlementDate *string    `json:"settlement_date,omitempty" db:"settlement_date"`
	Notes          *string    `json:"notes,omitempty" db:"notes"`
	CreatedBy      *string    `json:"created_by,omitempty" db:"created_by"`
	CreatedAt      time.Time  `json:"created_at" db:"created_at"`
}

// 6. Petty Cash Transactions (Kas Kecil & Pengeluaran Operasional)
type PettyCashTransaction struct {
	ID                string    `json:"id" db:"id"`
	TransactionNumber string    `json:"transaction_number" db:"transaction_number"`
	TransactionDate   string    `json:"transaction_date" db:"transaction_date"`
	TransactionType   string    `json:"transaction_type" db:"transaction_type"` // EXPENSE, TOPUP
	ExpenseCategory   string    `json:"expense_category" db:"expense_category"`
	Amount            float64   `json:"amount" db:"amount"`
	Recipient         string    `json:"recipient" db:"recipient"`
	Notes             string    `json:"notes" db:"notes"`
	ReceiptProof      *string   `json:"receipt_proof,omitempty" db:"receipt_proof"`
	CreatedBy         *string   `json:"created_by,omitempty" db:"created_by"`
	CreatedAt         time.Time `json:"created_at" db:"created_at"`
}

// 7. Patient Survey (IKM)
type PatientSurvey struct {
	ID                string    `json:"id" db:"id"`
	VisitID           *string   `json:"visit_id,omitempty" db:"visit_id"`
	PatientID         *string   `json:"patient_id,omitempty" db:"patient_id"`
	RatingPendaftaran int       `json:"rating_pendaftaran" db:"rating_pendaftaran"`
	RatingDokter      int       `json:"rating_dokter" db:"rating_dokter"`
	RatingFarmasi     int       `json:"rating_farmasi" db:"rating_farmasi"`
	RatingFasilitas   int       `json:"rating_fasilitas" db:"rating_fasilitas"`
	OverallScore      float64   `json:"overall_score" db:"overall_score"`
	Feedback          *string   `json:"feedback,omitempty" db:"feedback"`
	ComplaintCategory *string   `json:"complaint_category,omitempty" db:"complaint_category"`
	IsAnonymous       bool      `json:"is_anonymous" db:"is_anonymous"`
	CreatedAt         time.Time `json:"created_at" db:"created_at"`
}

// 8. Kiosk Checkin Types
type KioskCheckinRequest struct {
	Query     string `json:"query"`      // No RM, NIK, or Phone
	PoliID    int    `json:"poli_id"`    // Selected Poli
	DoctorID  string `json:"doctor_id"`  // Selected Doctor
	Guarantor string `json:"guarantor"`  // UMUM, BPJS, ASURANSI
}

type KioskCheckinResponse struct {
	Patient   Patient `json:"patient"`
	Visit     Visit   `json:"visit"`
	QueueCode string  `json:"queue_code"`
	PoliName  string  `json:"poli_name"`
	DoctorName string `json:"doctor_name"`
	EstimatedTime string `json:"estimated_time"`
}
