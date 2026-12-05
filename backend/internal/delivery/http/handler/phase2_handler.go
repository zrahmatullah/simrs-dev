package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"simrs-asoy/backend/internal/domain"
	"simrs-asoy/backend/internal/usecase"

	"github.com/go-chi/chi/v5"
)

type Phase2Handler struct {
	usecase *usecase.Phase2Usecase
}

func NewPhase2Handler(u *usecase.Phase2Usecase) *Phase2Handler {
	return &Phase2Handler{usecase: u}
}

// ==========================================
// 1. ODONTOGRAM HANDLERS
// ==========================================

func (h *Phase2Handler) SaveOdontogram(w http.ResponseWriter, r *http.Request) {
	var odo domain.Odontogram
	if err := json.NewDecoder(r.Body).Decode(&odo); err != nil {
		RespondError(w, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	if err := h.usecase.SaveOdontogram(&odo); err != nil {
		RespondError(w, http.StatusInternalServerError, err.Error(), nil)
		return
	}

	RespondSuccess(w, "Data odontogram berhasil disimpan", odo)
}

func (h *Phase2Handler) GetOdontogramByVisit(w http.ResponseWriter, r *http.Request) {
	visitID := chi.URLParam(r, "visit_id")
	list, err := h.usecase.GetOdontogramByVisit(visitID)
	if err != nil {
		RespondError(w, http.StatusInternalServerError, "Gagal mengambil odontogram kunjungan", err)
		return
	}
	RespondSuccess(w, "Data odontogram kunjungan berhasil dimuat", list)
}

func (h *Phase2Handler) GetOdontogramByPatient(w http.ResponseWriter, r *http.Request) {
	patientID := chi.URLParam(r, "patient_id")
	list, err := h.usecase.GetOdontogramByPatient(patientID)
	if err != nil {
		RespondError(w, http.StatusInternalServerError, "Gagal mengambil odontogram pasien", err)
		return
	}
	RespondSuccess(w, "Data odontogram pasien berhasil dimuat", list)
}

// ==========================================
// 2. CHILD GROWTH WHO HANDLERS
// ==========================================

func (h *Phase2Handler) SaveGrowthRecord(w http.ResponseWriter, r *http.Request) {
	var rec domain.ChildGrowthRecord
	if err := json.NewDecoder(r.Body).Decode(&rec); err != nil {
		RespondError(w, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	if err := h.usecase.SaveGrowthRecord(&rec); err != nil {
		RespondError(w, http.StatusInternalServerError, err.Error(), nil)
		return
	}

	RespondSuccess(w, "Rekam kurva tumbuh kembang berhasil disimpan", rec)
}

func (h *Phase2Handler) GetGrowthRecordsByPatient(w http.ResponseWriter, r *http.Request) {
	patientID := chi.URLParam(r, "patient_id")
	list, err := h.usecase.GetGrowthRecordsByPatient(patientID)
	if err != nil {
		RespondError(w, http.StatusInternalServerError, "Gagal mengambil data tumbuh kembang anak", err)
		return
	}
	RespondSuccess(w, "Data tumbuh kembang anak berhasil dimuat", list)
}

// ==========================================
// 3. PRESCRIPTION TEMPLATES
// ==========================================

func (h *Phase2Handler) GetPrescriptionTemplates(w http.ResponseWriter, r *http.Request) {
	category := r.URL.Query().Get("category")
	list, err := h.usecase.GetPrescriptionTemplates(category)
	if err != nil {
		RespondError(w, http.StatusInternalServerError, "Gagal memuat template resep", err)
		return
	}
	RespondSuccess(w, "Template resep berhasil dimuat", list)
}

func (h *Phase2Handler) CreatePrescriptionTemplate(w http.ResponseWriter, r *http.Request) {
	var tpl domain.PrescriptionTemplate
	if err := json.NewDecoder(r.Body).Decode(&tpl); err != nil {
		RespondError(w, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	if err := h.usecase.CreatePrescriptionTemplate(&tpl); err != nil {
		RespondError(w, http.StatusInternalServerError, err.Error(), nil)
		return
	}

	RespondCreated(w, "Paket resep dokter berhasil dibuat", tpl)
}

// ==========================================
// 4. DOCTOR & NURSE FEES (JASA MEDIS)
// ==========================================

func (h *Phase2Handler) GetDoctorFeeRules(w http.ResponseWriter, r *http.Request) {
	rules, err := h.usecase.GetDoctorFeeRules()
	if err != nil {
		RespondError(w, http.StatusInternalServerError, "Gagal memuat aturan fee", err)
		return
	}
	RespondSuccess(w, "Daftar aturan fee jasa medis", rules)
}

func (h *Phase2Handler) GetDoctorFees(w http.ResponseWriter, r *http.Request) {
	practitionerID := r.URL.Query().Get("practitioner_id")
	role := r.URL.Query().Get("role")
	status := r.URL.Query().Get("status")

	fees, err := h.usecase.GetDoctorFees(practitionerID, role, status)
	if err != nil {
		RespondError(w, http.StatusInternalServerError, "Gagal memuat rekapan fee", err)
		return
	}
	RespondSuccess(w, "Rekapitulasi jasa medis tenaga kesehatan", fees)
}

func (h *Phase2Handler) CreateDoctorFee(w http.ResponseWriter, r *http.Request) {
	var rec domain.DoctorFeeRecord
	if err := json.NewDecoder(r.Body).Decode(&rec); err != nil {
		RespondError(w, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	if err := h.usecase.CreateDoctorFee(&rec); err != nil {
		RespondError(w, http.StatusInternalServerError, err.Error(), nil)
		return
	}

	RespondCreated(w, "Entri jasa medis berhasil dicatat", rec)
}

func (h *Phase2Handler) DisburseDoctorFee(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := h.usecase.DisburseDoctorFee(id); err != nil {
		RespondError(w, http.StatusInternalServerError, "Gagal mencairkan jasa medis", err)
		return
	}
	RespondSuccess(w, "Jasa medis berhasil dicairkan (PAID)", nil)
}

// ==========================================
// 5. INSURANCE CLAIMS (PIUTANG ASURANSI)
// ==========================================

func (h *Phase2Handler) GetInsuranceClaims(w http.ResponseWriter, r *http.Request) {
	status := r.URL.Query().Get("status")
	guarantorID, _ := strconv.Atoi(r.URL.Query().Get("guarantor_id"))

	claims, err := h.usecase.GetInsuranceClaims(status, guarantorID)
	if err != nil {
		RespondError(w, http.StatusInternalServerError, "Gagal memuat klaim asuransi", err)
		return
	}
	RespondSuccess(w, "Daftar piutang dan klaim asuransi/BPJS", claims)
}

func (h *Phase2Handler) CreateInsuranceClaim(w http.ResponseWriter, r *http.Request) {
	var claim domain.InsuranceClaim
	if err := json.NewDecoder(r.Body).Decode(&claim); err != nil {
		RespondError(w, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	if err := h.usecase.CreateInsuranceClaim(&claim); err != nil {
		RespondError(w, http.StatusInternalServerError, err.Error(), nil)
		return
	}

	RespondCreated(w, "Klaim asuransi berhasil diajukan", claim)
}

func (h *Phase2Handler) UpdateClaimStatus(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var req struct {
		Status         string  `json:"status"`
		ApprovedAmount float64 `json:"approved_amount"`
		Notes          string  `json:"notes"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		RespondError(w, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	if err := h.usecase.UpdateClaimStatus(id, req.Status, req.ApprovedAmount, req.Notes); err != nil {
		RespondError(w, http.StatusInternalServerError, "Gagal memperbarui status klaim", err)
		return
	}

	RespondSuccess(w, "Status klaim asuransi berhasil diperbarui", nil)
}

// ==========================================
// 6. PETTY CASH (KAS KECIL & OPERASIONAL)
// ==========================================

func (h *Phase2Handler) GetPettyCashTransactions(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	list, err := h.usecase.GetPettyCashTransactions(limit)
	if err != nil {
		RespondError(w, http.StatusInternalServerError, "Gagal memuat transaksi kas kecil", err)
		return
	}
	RespondSuccess(w, "Data mutasi kas kecil operasional", list)
}

func (h *Phase2Handler) CreatePettyCashTransaction(w http.ResponseWriter, r *http.Request) {
	var tx domain.PettyCashTransaction
	if err := json.NewDecoder(r.Body).Decode(&tx); err != nil {
		RespondError(w, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	if err := h.usecase.CreatePettyCashTransaction(&tx); err != nil {
		RespondError(w, http.StatusInternalServerError, err.Error(), nil)
		return
	}

	RespondCreated(w, "Pengeluaran kas kecil berhasil dibukukan", tx)
}

func (h *Phase2Handler) GetPettyCashSummary(w http.ResponseWriter, r *http.Request) {
	summary, err := h.usecase.GetPettyCashSummary()
	if err != nil {
		RespondError(w, http.StatusInternalServerError, "Gagal memuat ringkasan kas kecil", err)
		return
	}
	RespondSuccess(w, "Ringkasan saldo dan mutasi kas kecil", summary)
}

// ==========================================
// 7. PATIENT SURVEY (IKM)
// ==========================================

func (h *Phase2Handler) CreatePatientSurvey(w http.ResponseWriter, r *http.Request) {
	var survey domain.PatientSurvey
	if err := json.NewDecoder(r.Body).Decode(&survey); err != nil {
		RespondError(w, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	if err := h.usecase.CreatePatientSurvey(&survey); err != nil {
		RespondError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}

	RespondCreated(w, "Terima kasih atas penilaian dan survei Anda", survey)
}

func (h *Phase2Handler) GetIKMSummary(w http.ResponseWriter, r *http.Request) {
	summary, err := h.usecase.GetIKMSummary()
	if err != nil {
		RespondError(w, http.StatusInternalServerError, "Gagal memuat ringkasan IKM", err)
		return
	}
	RespondSuccess(w, "Indeks Kepuasan Masyarakat (IKM) Klinik", summary)
}

// ==========================================
// 8. KIOSK SELF CHECK-IN
// ==========================================

func (h *Phase2Handler) KioskSearchPatient(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("q")
	if query == "" {
		RespondError(w, http.StatusBadRequest, "Kata kunci pencarian (No RM / NIK / No HP) wajib diisi", nil)
		return
	}

	patient, err := h.usecase.KioskSearchPatient(query)
	if err != nil {
		RespondError(w, http.StatusNotFound, err.Error(), nil)
		return
	}

	RespondSuccess(w, "Data pasien ditemukan", patient)
}

func (h *Phase2Handler) KioskCheckin(w http.ResponseWriter, r *http.Request) {
	var req domain.KioskCheckinRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		RespondError(w, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	res, err := h.usecase.KioskCheckin(req)
	if err != nil {
		RespondError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}

	RespondCreated(w, "Check-in mandiri anjungan berhasil", res)
}
