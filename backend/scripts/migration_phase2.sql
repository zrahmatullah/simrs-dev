-- ========================================================
-- MIGRATION FASE 2: ROADMAP ADVANCED CLINICAL & ACCREDITATION
-- SIMRS-ASOY E-CLINIC & HOSPITAL SYSTEM
-- ========================================================

-- 1. ODONTOGRAM CHART INTERAKTIF (POLI GIGI & MULUT)
CREATE TABLE IF NOT EXISTS odontograms (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    visit_id UUID NOT NULL REFERENCES visits(id) ON DELETE CASCADE,
    patient_id UUID NOT NULL REFERENCES patients(id) ON DELETE CASCADE,
    doctor_id UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    tooth_number VARCHAR(10) NOT NULL, -- Format FDI Two-Digit (18..11, 21..28, 55..51, dll)
    condition VARCHAR(50) NOT NULL, -- SOU (Sound/Sehat), CAR (Caries), AMF (Amalgam), GIF (GIC/Composite), MIS (Missing), EXT (Sisa Akar/Cabut), IMP (Impaksi), CRN (Crown)
    surface VARCHAR(20) NULL, -- MODBL, O, M, D, B, L
    notes TEXT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_odontogram_visit_tooth UNIQUE (visit_id, tooth_number)
);

-- 2. KURVA TUMBUH KEMBANG WHO ANAK (KIA & PEDIATRI)
CREATE TABLE IF NOT EXISTS child_growth_records (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    visit_id UUID NOT NULL REFERENCES visits(id) ON DELETE CASCADE,
    patient_id UUID NOT NULL REFERENCES patients(id) ON DELETE CASCADE,
    age_months INT NOT NULL,
    gender VARCHAR(1) NOT NULL, -- 'L' / 'P'
    weight_kg NUMERIC(5,2) NOT NULL,
    height_cm NUMERIC(5,2) NOT NULL,
    head_circ_cm NUMERIC(5,2) NULL,
    zscore_wfa NUMERIC(4,2) NULL, -- Weight-for-age (BB/U)
    zscore_hfa NUMERIC(4,2) NULL, -- Height-for-age (TB/U)
    zscore_wfh NUMERIC(4,2) NULL, -- Weight-for-height (BB/TB)
    zscore_bfa NUMERIC(4,2) NULL, -- BMI-for-age (IMT/U)
    nutrition_status VARCHAR(50) NOT NULL DEFAULT 'Gizi Baik', -- Gizi Buruk, Gizi Kurang, Gizi Baik, Berisiko Gizi Lebih, Obesitas
    stunting_status VARCHAR(50) NOT NULL DEFAULT 'Normal', -- Sangat Pendek, Pendek, Normal, Tinggi
    recorded_by UUID NULL REFERENCES users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- 3. TEMPLATE PAKET RESEP DOKTER (1-KLIK INPUT PENYAKIT UMUM)
CREATE TABLE IF NOT EXISTS prescription_templates (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(150) NOT NULL,
    category VARCHAR(100) NOT NULL, -- UMUM, PEDIATRI, GIGI, PENYAKIT_DALAM
    description TEXT NULL,
    doctor_id UUID NULL REFERENCES users(id) ON DELETE SET NULL,
    is_global BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS prescription_template_items (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    template_id UUID NOT NULL REFERENCES prescription_templates(id) ON DELETE CASCADE,
    item_id INT NOT NULL REFERENCES inventory_items(id) ON DELETE CASCADE,
    item_name VARCHAR(200) NOT NULL,
    jumlah INT NOT NULL DEFAULT 1,
    signa VARCHAR(50) NOT NULL, -- 3x1, 2x1, dll
    aturan_pakai VARCHAR(100) NOT NULL, -- Sesudah Makan, Sebelum Makan
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- 4. PERHITUNGAN JASA MEDIS DOKTER & PERAWAT (FEE SHARING)
CREATE TABLE IF NOT EXISTS doctor_fee_rules (
    id SERIAL PRIMARY KEY,
    role_target VARCHAR(20) NOT NULL, -- DOCTOR, NURSE
    service_type VARCHAR(50) NOT NULL, -- KONSULTASI, TINDAKAN, LAB, RAD
    fee_percent NUMERIC(5,2) NOT NULL, -- Contoh: 75.00
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS doctor_fee_records (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    invoice_id UUID NOT NULL REFERENCES invoices(id) ON DELETE CASCADE,
    visit_id UUID NOT NULL REFERENCES visits(id) ON DELETE CASCADE,
    practitioner_id UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    practitioner_name VARCHAR(150) NOT NULL,
    practitioner_role VARCHAR(20) NOT NULL, -- DOCTOR, NURSE
    service_name VARCHAR(200) NOT NULL,
    service_amount NUMERIC(15,2) NOT NULL,
    fee_percent NUMERIC(5,2) NOT NULL,
    fee_amount NUMERIC(15,2) NOT NULL,
    status VARCHAR(30) NOT NULL DEFAULT 'PENDING', -- PENDING, PAID
    disbursed_at TIMESTAMPTZ NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- 5. PIUTANG & KLAIM ASURANSI SWASTA / BPJS
CREATE TABLE IF NOT EXISTS insurance_claims (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    claim_number VARCHAR(50) NOT NULL UNIQUE,
    invoice_id UUID NOT NULL REFERENCES invoices(id) ON DELETE CASCADE,
    visit_id UUID NOT NULL REFERENCES visits(id) ON DELETE CASCADE,
    patient_id UUID NOT NULL REFERENCES patients(id) ON DELETE RESTRICT,
    guarantor_id INT NOT NULL REFERENCES guarantors(id) ON DELETE RESTRICT,
    guarantor_name VARCHAR(100) NOT NULL,
    policy_number VARCHAR(100) NOT NULL,
    sep_number VARCHAR(100) NULL,
    claim_amount NUMERIC(15,2) NOT NULL,
    approved_amount NUMERIC(15,2) NOT NULL DEFAULT 0,
    status VARCHAR(30) NOT NULL DEFAULT 'SUBMITTED', -- DRAFT, SUBMITTED, VERIFIED, APPROVED, REJECTED, SETTLED
    submission_date DATE NOT NULL DEFAULT CURRENT_DATE,
    settlement_date DATE NULL,
    notes TEXT NULL,
    created_by UUID NULL REFERENCES users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- 6. KAS KECIL (PETTY CASH) & PENGELUARAN OPERASIONAL KLINIK
CREATE TABLE IF NOT EXISTS petty_cash_transactions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    transaction_number VARCHAR(50) NOT NULL UNIQUE,
    transaction_date DATE NOT NULL DEFAULT CURRENT_DATE,
    transaction_type VARCHAR(20) NOT NULL DEFAULT 'EXPENSE', -- EXPENSE, TOPUP
    expense_category VARCHAR(100) NOT NULL, -- LISTRIK_AIR, ATK_PERCETAKAN, KEBERSIHAN_SANITASI, KONSUMSI_LEMBUR, MAINTENANCE_ALAT, INTERNET_SOFTWARE, LAIN_LAIN
    amount NUMERIC(15,2) NOT NULL,
    recipient VARCHAR(150) NOT NULL,
    notes TEXT NOT NULL,
    receipt_proof VARCHAR(255) NULL,
    created_by UUID NULL REFERENCES users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- 7. SURVEI KEPUASAN & KELUHAN PASIEN (IKM BINTANG 1-5)
CREATE TABLE IF NOT EXISTS patient_surveys (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    visit_id UUID NULL REFERENCES visits(id) ON DELETE SET NULL,
    patient_id UUID NULL REFERENCES patients(id) ON DELETE SET NULL,
    rating_pendaftaran INT NOT NULL CHECK (rating_pendaftaran BETWEEN 1 AND 5),
    rating_dokter INT NOT NULL CHECK (rating_dokter BETWEEN 1 AND 5),
    rating_farmasi INT NOT NULL CHECK (rating_farmasi BETWEEN 1 AND 5),
    rating_fasilitas INT NOT NULL CHECK (rating_fasilitas BETWEEN 1 AND 5),
    overall_score NUMERIC(3,2) NOT NULL,
    feedback TEXT NULL,
    complaint_category VARCHAR(50) NULL, -- WAKTU_TUNGGU, KERAMAHAN, FASILITAS, OBAT, BIAYA, TIDAK_ADA
    is_anonymous BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- INDEXES FOR HIGH QUERY PERFORMANCE
CREATE INDEX IF NOT EXISTS idx_odontograms_visit ON odontograms(visit_id);
CREATE INDEX IF NOT EXISTS idx_odontograms_patient ON odontograms(patient_id);
CREATE INDEX IF NOT EXISTS idx_child_growth_patient ON child_growth_records(patient_id);
CREATE INDEX IF NOT EXISTS idx_doctor_fee_invoice ON doctor_fee_records(invoice_id);
CREATE INDEX IF NOT EXISTS idx_doctor_fee_practitioner ON doctor_fee_records(practitioner_id);
CREATE INDEX IF NOT EXISTS idx_insurance_claims_status ON insurance_claims(status);
CREATE INDEX IF NOT EXISTS idx_insurance_claims_guarantor ON insurance_claims(guarantor_id);
CREATE INDEX IF NOT EXISTS idx_petty_cash_date ON petty_cash_transactions(transaction_date);
CREATE INDEX IF NOT EXISTS idx_patient_surveys_created ON patient_surveys(created_at);

-- ========================================================
-- SEED INITIAL DATA FOR PHASE 2
-- ========================================================

-- Fee Rules Default
INSERT INTO doctor_fee_rules (role_target, service_type, fee_percent)
VALUES 
    ('DOCTOR', 'KONSULTASI', 75.00),
    ('DOCTOR', 'TINDAKAN', 60.00),
    ('NURSE', 'TINDAKAN', 15.00),
    ('DOCTOR', 'LAB', 10.00),
    ('DOCTOR', 'RAD', 15.00)
ON CONFLICT DO NOTHING;

-- Seed Standard Prescription Templates
DO $$
DECLARE
    tpl_ispa UUID := gen_random_uuid();
    tpl_gastritis UUID := gen_random_uuid();
    tpl_hipertensi UUID := gen_random_uuid();
    tpl_diare UUID := gen_random_uuid();
    item_pct INT;
    item_amx INT;
    item_ome INT;
    item_aml INT;
    item_ora INT;
BEGIN
    SELECT id INTO item_pct FROM inventory_items WHERE item_name ILIKE '%paracetamol%' LIMIT 1;
    SELECT id INTO item_amx FROM inventory_items WHERE item_name ILIKE '%amoxicillin%' LIMIT 1;
    SELECT id INTO item_ome FROM inventory_items WHERE item_name ILIKE '%omeprazole%' LIMIT 1;
    SELECT id INTO item_aml FROM inventory_items WHERE item_name ILIKE '%amlodipine%' LIMIT 1;
    SELECT id INTO item_ora FROM inventory_items WHERE item_name ILIKE '%oralit%' OR item_name ILIKE '%zinc%' LIMIT 1;

    -- If some items not found, fallback to first available items
    IF item_pct IS NULL THEN SELECT id INTO item_pct FROM inventory_items LIMIT 1; END IF;
    IF item_amx IS NULL THEN item_amx := item_pct; END IF;
    IF item_ome IS NULL THEN item_ome := item_pct; END IF;
    IF item_aml IS NULL THEN item_aml := item_pct; END IF;
    IF item_ora IS NULL THEN item_ora := item_pct; END IF;

    -- 1. Paket ISPA Dewasa
    INSERT INTO prescription_templates (id, name, category, description, is_global)
    VALUES (tpl_ispa, 'Paket ISPA & Demam Dewasa', 'UMUM', 'Kombinasi antipiretik, dekongestan dan vitamin untuk infeksi saluran pernapasan atas', TRUE)
    ON CONFLICT DO NOTHING;

    INSERT INTO prescription_template_items (template_id, item_id, item_name, jumlah, signa, aturan_pakai)
    VALUES 
        (tpl_ispa, item_pct, 'Paracetamol 500mg Tablet', 10, '3x1 tablet', 'Sesudah Makan'),
        (tpl_ispa, item_amx, 'Amoxicillin 500mg Kapsul', 15, '3x1 tablet', 'Sesudah Makan (Harus Habis)')
    ON CONFLICT DO NOTHING;

    -- 2. Paket Gastritis & Dispepsia
    INSERT INTO prescription_templates (id, name, category, description, is_global)
    VALUES (tpl_gastritis, 'Paket Gastritis & Dispepsia Akut', 'PENYAKIT_DALAM', 'Terapi penekan asam lambung dan antasida pereda nyeri lambung', TRUE)
    ON CONFLICT DO NOTHING;

    INSERT INTO prescription_template_items (template_id, item_id, item_name, jumlah, signa, aturan_pakai)
    VALUES 
        (tpl_gastritis, item_ome, 'Omeprazole 20mg Kapsul', 10, '2x1 kapsul', 'Sebelum Makan (30 Menit)')
    ON CONFLICT DO NOTHING;

    -- 3. Paket Hipertensi Rutin
    INSERT INTO prescription_templates (id, name, category, description, is_global)
    VALUES (tpl_hipertensi, 'Paket Hipertensi Rutin Tahap 1', 'PENYAKIT_DALAM', 'Terapi antihipertensi lini pertama untuk kendali tekanan darah', TRUE)
    ON CONFLICT DO NOTHING;

    INSERT INTO prescription_template_items (template_id, item_id, item_name, jumlah, signa, aturan_pakai)
    VALUES 
        (tpl_hipertensi, item_aml, 'Amlodipine 5mg Tablet', 30, '1x1 tablet', 'Malam Hari Sesudah Makan')
    ON CONFLICT DO NOTHING;
END $$;

-- Seed Sample Petty Cash Transactions
INSERT INTO petty_cash_transactions (transaction_number, transaction_date, transaction_type, expense_category, amount, recipient, notes)
VALUES 
    ('PC-2026-0001', CURRENT_DATE - INTERVAL '3 days', 'EXPENSE', 'LISTRIK_AIR', 450000, 'PLN Persero', 'Pembayaran token listrik klinik poli lantai 1'),
    ('PC-2026-0002', CURRENT_DATE - INTERVAL '2 days', 'EXPENSE', 'ATK_PERCETAKAN', 185000, 'Toko Alat Tulis Berkah', 'Kertas HVS A4 80gr 3 rim dan tinta stempel klinik'),
    ('PC-2026-0003', CURRENT_DATE - INTERVAL '1 days', 'EXPENSE', 'KEBERSIHAN_SANITASI', 125000, 'Minimarket Sentosa', 'Cairan disinfektan lantai dan sabun cuci tangan dispenser'),
    ('PC-2026-0004', CURRENT_DATE, 'EXPENSE', 'KONSUMSI_LEMBUR', 95000, 'Warung Makan Barokah', 'Konsumsi snack rapat audit berkala perawat shift malam')
ON CONFLICT DO NOTHING;

-- Seed Sample Patient Surveys (IKM)
INSERT INTO patient_surveys (rating_pendaftaran, rating_dokter, rating_farmasi, rating_fasilitas, overall_score, feedback, complaint_category, is_anonymous)
VALUES 
    (5, 5, 4, 5, 4.75, 'Pelayanan dokter sangat ramah, penjelasan obat di farmasi jelas dan cepat.', 'TIDAK_ADA', FALSE),
    (4, 5, 4, 4, 4.25, 'Ruang tunggu nyaman dan bersih, layar antrean TV sangat membantu.', 'TIDAK_ADA', FALSE),
    (4, 4, 3, 4, 3.75, 'Antrean obat di farmasi agak lama saat jam 11 siang, tolong ditambah petugas.', 'WAKTU_TUNGGU', FALSE),
    (5, 5, 5, 5, 5.00, 'Klinik ASOY terbaik! Pendaftaran mudah dan ada anjungan mandirinya.', 'TIDAK_ADA', TRUE),
    (4, 5, 5, 4, 4.50, 'Dokter sangat sabar memeriksa anak saya. Terima kasih banyak.', 'TIDAK_ADA', FALSE)
ON CONFLICT DO NOTHING;
