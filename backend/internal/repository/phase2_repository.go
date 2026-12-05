package repository

import (
	"database/sql"
	"fmt"

	"simrs-asoy/backend/internal/domain"

	"github.com/jmoiron/sqlx"
)

type Phase2Repository struct {
	db *sqlx.DB
}

func NewPhase2Repository(db *sqlx.DB) *Phase2Repository {
	return &Phase2Repository{db: db}
}

// ==========================================
// 1. ODONTOGRAM (POLI GIGI & MULUT)
// ==========================================

func (r *Phase2Repository) SaveOdontogram(odo *domain.Odontogram) error {
	query := `
		INSERT INTO odontograms (visit_id, patient_id, doctor_id, tooth_number, condition, surface, notes, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, NOW(), NOW())
		ON CONFLICT (visit_id, tooth_number)
		DO UPDATE SET condition = EXCLUDED.condition, surface = EXCLUDED.surface, notes = EXCLUDED.notes, updated_at = NOW()
		RETURNING id, created_at, updated_at
	`
	return r.db.QueryRow(query, odo.VisitID, odo.PatientID, odo.DoctorID, odo.ToothNumber, odo.Condition, odo.Surface, odo.Notes).
		Scan(&odo.ID, &odo.CreatedAt, &odo.UpdatedAt)
}

func (r *Phase2Repository) GetOdontogramByVisit(visitID string) ([]domain.Odontogram, error) {
	query := `
		SELECT id, visit_id, patient_id, doctor_id, tooth_number, condition, surface, notes, created_at, updated_at
		FROM odontograms
		WHERE visit_id = $1
		ORDER BY tooth_number ASC
	`
	var list []domain.Odontogram
	err := r.db.Select(&list, query, visitID)
	return list, err
}

func (r *Phase2Repository) GetOdontogramByPatient(patientID string) ([]domain.Odontogram, error) {
	query := `
		SELECT id, visit_id, patient_id, doctor_id, tooth_number, condition, surface, notes, created_at, updated_at
		FROM odontograms
		WHERE patient_id = $1
		ORDER BY updated_at DESC
	`
	var list []domain.Odontogram
	err := r.db.Select(&list, query, patientID)
	return list, err
}

// ==========================================
// 2. CHILD GROWTH RECORDS (KURVA WHO)
// ==========================================

func (r *Phase2Repository) SaveGrowthRecord(rec *domain.ChildGrowthRecord) error {
	query := `
		INSERT INTO child_growth_records (visit_id, patient_id, age_months, gender, weight_kg, height_cm, head_circ_cm,
		                                  zscore_wfa, zscore_hfa, zscore_wfh, zscore_bfa, nutrition_status, stunting_status, recorded_by, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, NOW())
		RETURNING id, created_at
	`
	return r.db.QueryRow(query, rec.VisitID, rec.PatientID, rec.AgeMonths, rec.Gender, rec.WeightKg, rec.HeightCm, rec.HeadCircCm,
		rec.ZScoreWFA, rec.ZScoreHFA, rec.ZScoreWFH, rec.ZScoreBFA, rec.NutritionStatus, rec.StuntingStatus, rec.RecordedBy).
		Scan(&rec.ID, &rec.CreatedAt)
}

func (r *Phase2Repository) GetGrowthRecordsByPatient(patientID string) ([]domain.ChildGrowthRecord, error) {
	query := `
		SELECT id, visit_id, patient_id, age_months, gender, weight_kg, height_cm, head_circ_cm,
		       zscore_wfa, zscore_hfa, zscore_wfh, zscore_bfa, nutrition_status, stunting_status, recorded_by, created_at
		FROM child_growth_records
		WHERE patient_id = $1
		ORDER BY age_months ASC, created_at ASC
	`
	var list []domain.ChildGrowthRecord
	err := r.db.Select(&list, query, patientID)
	return list, err
}

// ==========================================
// 3. PRESCRIPTION TEMPLATES (PAKET RESEP)
// ==========================================

func (r *Phase2Repository) GetPrescriptionTemplates(category string) ([]domain.PrescriptionTemplate, error) {
	query := `
		SELECT id, name, category, description, doctor_id, is_global, created_at
		FROM prescription_templates
		WHERE ($1 = '' OR category = $1)
		ORDER BY name ASC
	`
	var templates []domain.PrescriptionTemplate
	if err := r.db.Select(&templates, query, category); err != nil {
		return nil, err
	}

	for i := range templates {
		itemQuery := `
			SELECT id, template_id, item_id, item_name, jumlah, signa, aturan_pakai, created_at
			FROM prescription_template_items
			WHERE template_id = $1
		`
		var items []domain.PrescriptionTemplateItem
		_ = r.db.Select(&items, itemQuery, templates[i].ID)
		templates[i].Items = items
	}
	return templates, nil
}

func (r *Phase2Repository) CreatePrescriptionTemplate(tpl *domain.PrescriptionTemplate) error {
	tx, err := r.db.Beginx()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	query := `
		INSERT INTO prescription_templates (name, category, description, doctor_id, is_global, created_at)
		VALUES ($1, $2, $3, $4, $5, NOW())
		RETURNING id, created_at
	`
	if err := tx.QueryRow(query, tpl.Name, tpl.Category, tpl.Description, tpl.DoctorID, tpl.IsGlobal).Scan(&tpl.ID, &tpl.CreatedAt); err != nil {
		return err
	}

	for _, it := range tpl.Items {
		itemQuery := `
			INSERT INTO prescription_template_items (template_id, item_id, item_name, jumlah, signa, aturan_pakai, created_at)
			VALUES ($1, $2, $3, $4, $5, $6, NOW())
		`
		if _, err := tx.Exec(itemQuery, tpl.ID, it.ItemID, it.ItemName, it.Jumlah, it.Signa, it.AturanPakai); err != nil {
			return err
		}
	}

	return tx.Commit()
}

// ==========================================
// 4. JASA MEDIS DOKTER & PERAWAT (FEE SHARING)
// ==========================================

func (r *Phase2Repository) GetDoctorFeeRules() ([]domain.DoctorFeeRule, error) {
	var rules []domain.DoctorFeeRule
	err := r.db.Select(&rules, `SELECT id, role_target, service_type, fee_percent, created_at FROM doctor_fee_rules ORDER BY id ASC`)
	return rules, err
}

func (r *Phase2Repository) GetDoctorFees(practitionerID, role, status string) ([]domain.DoctorFeeRecord, error) {
	query := `
		SELECT id, invoice_id, visit_id, practitioner_id, practitioner_name, practitioner_role,
		       service_name, service_amount, fee_percent, fee_amount, status, disbursed_at, created_at
		FROM doctor_fee_records
		WHERE ($1 = '' OR practitioner_id = $1)
		  AND ($2 = '' OR practitioner_role = $2)
		  AND ($3 = '' OR status = $3)
		ORDER BY created_at DESC
	`
	var records []domain.DoctorFeeRecord
	err := r.db.Select(&records, query, practitionerID, role, status)
	return records, err
}

func (r *Phase2Repository) CreateDoctorFeeRecord(rec *domain.DoctorFeeRecord) error {
	query := `
		INSERT INTO doctor_fee_records (invoice_id, visit_id, practitioner_id, practitioner_name, practitioner_role,
		                                service_name, service_amount, fee_percent, fee_amount, status, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, NOW())
		RETURNING id, created_at
	`
	return r.db.QueryRow(query, rec.InvoiceID, rec.VisitID, rec.PractitionerID, rec.PractitionerName, rec.PractitionerRole,
		rec.ServiceName, rec.ServiceAmount, rec.FeePercent, rec.FeeAmount, rec.Status).
		Scan(&rec.ID, &rec.CreatedAt)
}

func (r *Phase2Repository) DisburseDoctorFee(id string) error {
	query := `
		UPDATE doctor_fee_records
		SET status = 'PAID', disbursed_at = NOW()
		WHERE id = $1
	`
	_, err := r.db.Exec(query, id)
	return err
}

// ==========================================
// 5. PIUTANG & KLAIM ASURANSI SWASTA / BPJS
// ==========================================

func (r *Phase2Repository) GetInsuranceClaims(status string, guarantorID int) ([]domain.InsuranceClaim, error) {
	query := `
		SELECT ic.id, ic.claim_number, ic.invoice_id, ic.visit_id, ic.patient_id,
		       p.nama_pasien AS patient_name, p.no_rm AS no_rm,
		       ic.guarantor_id, ic.guarantor_name, ic.policy_number, ic.sep_number,
		       ic.claim_amount, ic.approved_amount, ic.status, ic.submission_date,
		       ic.settlement_date, ic.notes, ic.created_by, ic.created_at
		FROM insurance_claims ic
		LEFT JOIN patients p ON ic.patient_id = p.id
		WHERE ($1 = '' OR ic.status = $1)
		  AND ($2 = 0 OR ic.guarantor_id = $2)
		ORDER BY ic.created_at DESC
	`
	var claims []domain.InsuranceClaim
	err := r.db.Select(&claims, query, status, guarantorID)
	return claims, err
}

func (r *Phase2Repository) CreateInsuranceClaim(claim *domain.InsuranceClaim) error {
	query := `
		INSERT INTO insurance_claims (claim_number, invoice_id, visit_id, patient_id, guarantor_id, guarantor_name,
		                              policy_number, sep_number, claim_amount, approved_amount, status, submission_date, notes, created_by, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, CURRENT_DATE, $12, $13, NOW())
		RETURNING id, created_at
	`
	return r.db.QueryRow(query, claim.ClaimNumber, claim.InvoiceID, claim.VisitID, claim.PatientID, claim.GuarantorID, claim.GuarantorName,
		claim.PolicyNumber, claim.SEPNumber, claim.ClaimAmount, claim.ApprovedAmount, claim.Status, claim.Notes, claim.CreatedBy).
		Scan(&claim.ID, &claim.CreatedAt)
}

func (r *Phase2Repository) UpdateClaimStatus(id string, status string, approvedAmount float64, notes string) error {
	var query string
	if status == "SETTLED" {
		query = `UPDATE insurance_claims SET status = $1, approved_amount = $2, settlement_date = CURRENT_DATE, notes = COALESCE($3, notes) WHERE id = $4`
	} else {
		query = `UPDATE insurance_claims SET status = $1, approved_amount = $2, notes = COALESCE($3, notes) WHERE id = $4`
	}
	_, err := r.db.Exec(query, status, approvedAmount, notes, id)
	return err
}

// ==========================================
// 6. KAS KECIL (PETTY CASH) & OPERASIONAL
// ==========================================

func (r *Phase2Repository) GetPettyCashTransactions(limit int) ([]domain.PettyCashTransaction, error) {
	if limit <= 0 {
		limit = 50
	}
	query := `
		SELECT id, transaction_number, transaction_date, transaction_type, expense_category,
		       amount, recipient, notes, receipt_proof, created_by, created_at
		FROM petty_cash_transactions
		ORDER BY transaction_date DESC, created_at DESC
		LIMIT $1
	`
	var list []domain.PettyCashTransaction
	err := r.db.Select(&list, query, limit)
	return list, err
}

func (r *Phase2Repository) CreatePettyCashTransaction(tx *domain.PettyCashTransaction) error {
	query := `
		INSERT INTO petty_cash_transactions (transaction_number, transaction_date, transaction_type, expense_category,
		                                     amount, recipient, notes, receipt_proof, created_by, created_at)
		VALUES ($1, CURRENT_DATE, $2, $3, $4, $5, $6, $7, $8, NOW())
		RETURNING id, transaction_date, created_at
	`
	return r.db.QueryRow(query, tx.TransactionNumber, tx.TransactionType, tx.ExpenseCategory, tx.Amount,
		tx.Recipient, tx.Notes, tx.ReceiptProof, tx.CreatedBy).
		Scan(&tx.ID, &tx.TransactionDate, &tx.CreatedAt)
}

func (r *Phase2Repository) GetPettyCashSummary() (map[string]interface{}, error) {
	var totalExpense float64
	var totalTopup float64
	var todayExpense float64

	_ = r.db.Get(&totalExpense, `SELECT COALESCE(SUM(amount), 0) FROM petty_cash_transactions WHERE transaction_type = 'EXPENSE'`)
	_ = r.db.Get(&totalTopup, `SELECT COALESCE(SUM(amount), 0) FROM petty_cash_transactions WHERE transaction_type = 'TOPUP'`)
	_ = r.db.Get(&todayExpense, `SELECT COALESCE(SUM(amount), 0) FROM petty_cash_transactions WHERE transaction_type = 'EXPENSE' AND transaction_date = CURRENT_DATE`)

	// Standard clinic petty cash float is Rp 5.000.000 base
	currentBalance := 5000000.0 + totalTopup - totalExpense

	return map[string]interface{}{
		"current_balance": currentBalance,
		"today_expense":   todayExpense,
		"total_expense":   totalExpense,
		"total_topup":     totalTopup,
	}, nil
}

// ==========================================
// 7. PATIENT SURVEY (IKM BINTANG 1-5)
// ==========================================

func (r *Phase2Repository) CreatePatientSurvey(survey *domain.PatientSurvey) error {
	overall := float64(survey.RatingPendaftaran+survey.RatingDokter+survey.RatingFarmasi+survey.RatingFasilitas) / 4.0
	survey.OverallScore = overall

	query := `
		INSERT INTO patient_surveys (visit_id, patient_id, rating_pendaftaran, rating_dokter, rating_farmasi,
		                             rating_fasilitas, overall_score, feedback, complaint_category, is_anonymous, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, NOW())
		RETURNING id, created_at
	`
	return r.db.QueryRow(query, survey.VisitID, survey.PatientID, survey.RatingPendaftaran, survey.RatingDokter,
		survey.RatingFarmasi, survey.RatingFasilitas, survey.OverallScore, survey.Feedback, survey.ComplaintCategory, survey.IsAnonymous).
		Scan(&survey.ID, &survey.CreatedAt)
}

func (r *Phase2Repository) GetIKMSummary() (map[string]interface{}, error) {
	type AvgResult struct {
		AvgPendaftaran float64 `db:"avg_pendaftaran"`
		AvgDokter      float64 `db:"avg_dokter"`
		AvgFarmasi     float64 `db:"avg_farmasi"`
		AvgFasilitas   float64 `db:"avg_fasilitas"`
		AvgOverall     float64 `db:"avg_overall"`
		TotalResponden int     `db:"total_responden"`
	}

	var res AvgResult
	query := `
		SELECT COALESCE(AVG(rating_pendaftaran), 4.5) AS avg_pendaftaran,
		       COALESCE(AVG(rating_dokter), 4.8) AS avg_dokter,
		       COALESCE(AVG(rating_farmasi), 4.2) AS avg_farmasi,
		       COALESCE(AVG(rating_fasilitas), 4.6) AS avg_fasilitas,
		       COALESCE(AVG(overall_score), 4.52) AS avg_overall,
		       COUNT(*) AS total_responden
		FROM patient_surveys
	`
	_ = r.db.Get(&res, query)

	// KemenPAN-RB IKM Conversion: (Score / 5) * 100 or Score * 25
	ikmScore := res.AvgOverall * 20.0 // Skala 100
	mutu := "B (Baik)"
	if ikmScore >= 88.31 {
		mutu = "A (Sangat Baik)"
	} else if ikmScore < 65.0 {
		mutu = "C (Kurang Baik)"
	}

	var surveys []domain.PatientSurvey
	_ = r.db.Select(&surveys, `SELECT id, rating_pendaftaran, rating_dokter, rating_farmasi, rating_fasilitas, overall_score, feedback, complaint_category, is_anonymous, created_at FROM patient_surveys ORDER BY created_at DESC LIMIT 15`)

	return map[string]interface{}{
		"ikm_score":        ikmScore,
		"mutu_pelayanan":   mutu,
		"total_responden":  res.TotalResponden,
		"avg_pendaftaran":  res.AvgPendaftaran,
		"avg_dokter":       res.AvgDokter,
		"avg_farmasi":      res.AvgFarmasi,
		"avg_fasilitas":    res.AvgFasilitas,
		"avg_overall":      res.AvgOverall,
		"recent_feedbacks": surveys,
	}, nil
}

// ==========================================
// 8. KIOSK SELF CHECK-IN
// ==========================================

func (r *Phase2Repository) KioskSearchPatient(query string) (*domain.Patient, error) {
	q := `
		SELECT id, no_rm, nama_pasien, nik, no_telepon, tanggal_lahir, jenis_kelamin, alamat
		FROM patients
		WHERE (no_rm = $1 OR nik = $1 OR no_telepon = $1)
		  AND deleted_at IS NULL
		LIMIT 1
	`
	var p domain.Patient
	err := r.db.Get(&p, q, query)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("pasien tidak ditemukan dengan kata kunci: %s", query)
		}
		return nil, err
	}
	return &p, nil
}
