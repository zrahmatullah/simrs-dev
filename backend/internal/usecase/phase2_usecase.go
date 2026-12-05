package usecase

import (
	"fmt"
	"math"
	"time"

	"simrs-asoy/backend/internal/domain"
	"simrs-asoy/backend/internal/repository"
)

type Phase2Usecase struct {
	repo        *repository.Phase2Repository
	visitRepo   *repository.VisitRepository
	patientRepo *repository.PatientRepository
}

func NewPhase2Usecase(repo *repository.Phase2Repository, visitRepo *repository.VisitRepository, patientRepo *repository.PatientRepository) *Phase2Usecase {
	return &Phase2Usecase{
		repo:        repo,
		visitRepo:   visitRepo,
		patientRepo: patientRepo,
	}
}

// 1. Odontogram
func (u *Phase2Usecase) SaveOdontogram(odo *domain.Odontogram) error {
	if odo.ToothNumber == "" {
		return fmt.Errorf("nomor gigi wajib diisi")
	}
	if odo.Condition == "" {
		odo.Condition = "SOU"
	}
	return u.repo.SaveOdontogram(odo)
}

func (u *Phase2Usecase) GetOdontogramByVisit(visitID string) ([]domain.Odontogram, error) {
	return u.repo.GetOdontogramByVisit(visitID)
}

func (u *Phase2Usecase) GetOdontogramByPatient(patientID string) ([]domain.Odontogram, error) {
	return u.repo.GetOdontogramByPatient(patientID)
}

// 2. Child Growth WHO
func (u *Phase2Usecase) SaveGrowthRecord(rec *domain.ChildGrowthRecord) error {
	// Auto calculate Z-score approximation based on WHO Child Growth Standards if not supplied
	// Median weight 1 yr: 9.5 kg, height: 75 cm. Rough standard deviations:
	expectedWeight := 3.2 + (float64(rec.AgeMonths) * 0.5)
	if rec.WeightKg > 0 && rec.ZScoreWFA == nil {
		z := (rec.WeightKg - expectedWeight) / 1.5
		z = math.Round(z*100) / 100
		rec.ZScoreWFA = &z
	}

	expectedHeight := 50.0 + (float64(rec.AgeMonths) * 1.8)
	if rec.HeightCm > 0 && rec.ZScoreHFA == nil {
		zh := (rec.HeightCm - expectedHeight) / 3.0
		zh = math.Round(zh*100) / 100
		rec.ZScoreHFA = &zh
	}

	// Classifications
	if rec.ZScoreWFA != nil {
		z := *rec.ZScoreWFA
		if z < -3.0 {
			rec.NutritionStatus = "Gizi Buruk (Severely Wasted)"
		} else if z < -2.0 {
			rec.NutritionStatus = "Gizi Kurang (Wasted)"
		} else if z <= 1.0 {
			rec.NutritionStatus = "Gizi Baik (Normal)"
		} else if z <= 2.0 {
			rec.NutritionStatus = "Berisiko Gizi Lebih (Risk of Overweight)"
		} else {
			rec.NutritionStatus = "Obesitas (Obese)"
		}
	}

	if rec.ZScoreHFA != nil {
		zh := *rec.ZScoreHFA
		if zh < -3.0 {
			rec.StuntingStatus = "Sangat Pendek (Severely Stunted)"
		} else if zh < -2.0 {
			rec.StuntingStatus = "Pendek (Stunted)"
		} else if zh <= 2.0 {
			rec.StuntingStatus = "Normal"
		} else {
			rec.StuntingStatus = "Tinggi (Tall)"
		}
	}

	return u.repo.SaveGrowthRecord(rec)
}

func (u *Phase2Usecase) GetGrowthRecordsByPatient(patientID string) ([]domain.ChildGrowthRecord, error) {
	return u.repo.GetGrowthRecordsByPatient(patientID)
}

// 3. Prescription Templates
func (u *Phase2Usecase) GetPrescriptionTemplates(category string) ([]domain.PrescriptionTemplate, error) {
	return u.repo.GetPrescriptionTemplates(category)
}

func (u *Phase2Usecase) CreatePrescriptionTemplate(tpl *domain.PrescriptionTemplate) error {
	if tpl.Name == "" {
		return fmt.Errorf("nama paket resep wajib diisi")
	}
	return u.repo.CreatePrescriptionTemplate(tpl)
}

// 4. Doctor Fees
func (u *Phase2Usecase) GetDoctorFeeRules() ([]domain.DoctorFeeRule, error) {
	return u.repo.GetDoctorFeeRules()
}

func (u *Phase2Usecase) GetDoctorFees(practitionerID, role, status string) ([]domain.DoctorFeeRecord, error) {
	return u.repo.GetDoctorFees(practitionerID, role, status)
}

func (u *Phase2Usecase) CreateDoctorFee(rec *domain.DoctorFeeRecord) error {
	if rec.FeeAmount <= 0 && rec.ServiceAmount > 0 && rec.FeePercent > 0 {
		rec.FeeAmount = rec.ServiceAmount * (rec.FeePercent / 100.0)
	}
	if rec.Status == "" {
		rec.Status = "PENDING"
	}
	return u.repo.CreateDoctorFeeRecord(rec)
}

func (u *Phase2Usecase) DisburseDoctorFee(id string) error {
	return u.repo.DisburseDoctorFee(id)
}

// 5. Insurance Claims
func (u *Phase2Usecase) GetInsuranceClaims(status string, guarantorID int) ([]domain.InsuranceClaim, error) {
	return u.repo.GetInsuranceClaims(status, guarantorID)
}

func (u *Phase2Usecase) CreateInsuranceClaim(claim *domain.InsuranceClaim) error {
	if claim.ClaimNumber == "" {
		claim.ClaimNumber = fmt.Sprintf("CLM-%s-%04d", time.Now().Format("20060102"), time.Now().Unix()%10000)
	}
	if claim.Status == "" {
		claim.Status = "SUBMITTED"
	}
	return u.repo.CreateInsuranceClaim(claim)
}

func (u *Phase2Usecase) UpdateClaimStatus(id string, status string, approvedAmount float64, notes string) error {
	return u.repo.UpdateClaimStatus(id, status, approvedAmount, notes)
}

// 6. Petty Cash
func (u *Phase2Usecase) GetPettyCashTransactions(limit int) ([]domain.PettyCashTransaction, error) {
	return u.repo.GetPettyCashTransactions(limit)
}

func (u *Phase2Usecase) CreatePettyCashTransaction(tx *domain.PettyCashTransaction) error {
	if tx.TransactionNumber == "" {
		tx.TransactionNumber = fmt.Sprintf("PC-%s-%04d", time.Now().Format("20060102"), time.Now().Unix()%10000)
	}
	if tx.TransactionType == "" {
		tx.TransactionType = "EXPENSE"
	}
	if tx.Amount <= 0 {
		return fmt.Errorf("nominal pengeluaran kas kecil harus lebih besar dari 0")
	}
	return u.repo.CreatePettyCashTransaction(tx)
}

func (u *Phase2Usecase) GetPettyCashSummary() (map[string]interface{}, error) {
	return u.repo.GetPettyCashSummary()
}

// 7. Patient Surveys (IKM)
func (u *Phase2Usecase) CreatePatientSurvey(survey *domain.PatientSurvey) error {
	if survey.RatingPendaftaran < 1 || survey.RatingPendaftaran > 5 ||
		survey.RatingDokter < 1 || survey.RatingDokter > 5 ||
		survey.RatingFarmasi < 1 || survey.RatingFarmasi > 5 ||
		survey.RatingFasilitas < 1 || survey.RatingFasilitas > 5 {
		return fmt.Errorf("rating harus berada dalam skala 1 sampai 5 bintang")
	}
	return u.repo.CreatePatientSurvey(survey)
}

func (u *Phase2Usecase) GetIKMSummary() (map[string]interface{}, error) {
	return u.repo.GetIKMSummary()
}

// 8. Kiosk Self Check-In
func (u *Phase2Usecase) KioskSearchPatient(query string) (*domain.Patient, error) {
	return u.repo.KioskSearchPatient(query)
}

func (u *Phase2Usecase) KioskCheckin(req domain.KioskCheckinRequest) (*domain.KioskCheckinResponse, error) {
	patient, err := u.repo.KioskSearchPatient(req.Query)
	if err != nil {
		return nil, err
	}

	noRawat, err := u.visitRepo.GenerateNoRawat()
	if err != nil {
		noRawat = fmt.Sprintf("RJ-%s-%04d", time.Now().Format("20060102"), time.Now().Unix()%10000)
	}

	noAntrian, err := u.visitRepo.GenerateNoAntrian(req.PoliID)
	if err != nil {
		noAntrian = fmt.Sprintf("A-%03d", (time.Now().Unix()%100)+1)
	}

	var docID *string
	if req.DoctorID != "" {
		docID = &req.DoctorID
	}

	guarantorID := 1 // Default UMUM
	if req.Guarantor == "BPJS" {
		guarantorID = 2
	}

	now := time.Now()
	visit := domain.Visit{
		PatientID:    patient.ID,
		PoliID:       req.PoliID,
		DoctorID:     docID,
		GuarantorID:  guarantorID,
		NoRawat:      noRawat,
		NoAntrian:    noAntrian,
		VisitDate:    now.Format("2006-01-02"),
		KeluhanUtama: "Check-in Mandiri Anjungan Kiosk",
		Status:       "MENUNGGU_TRIASE",
		WaktuMasuk:   now,
	}

	if err := u.visitRepo.Create(&visit); err != nil {
		return nil, fmt.Errorf("gagal membuat kunjungan antrean: %w", err)
	}

	return &domain.KioskCheckinResponse{
		Patient:       *patient,
		Visit:         visit,
		QueueCode:     noAntrian,
		PoliName:      "Poli Pelayanan",
		DoctorName:    "Dokter Jaga Poli",
		EstimatedTime: "15 Menit",
	}, nil
}
