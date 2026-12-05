<script setup lang="ts">
import { ref, onMounted, onUnmounted } from 'vue'
import { api } from '@/api/client'
import type { Patient, PoliUnit, KioskCheckinResponse } from '@/types'
import BaseButton from '@/components/common/BaseButton.vue'
import {
  UserCheck,
  Search,
  CheckCircle2,
  Printer,
  Clock,
  ArrowLeft,
  Building2,
  Stethoscope,
  ShieldCheck,
  RotateCcw,
  Volume2
} from 'lucide-vue-next'

// State steps: 1 = Input/Search, 2 = Select Poli & Doctor, 3 = Confirmation & Ticket
const currentStep = ref<1 | 2 | 3>(1)
const searchQuery = ref('')
const isSearching = ref(false)
const searchError = ref('')
const selectedPatient = ref<Patient | null>(null)

// Poli & Doctor Selection
const poliList = ref<PoliUnit[]>([])
const selectedPoliId = ref<number | null>(null)
const guarantorType = ref('UMUM')
const isSubmitting = ref(false)

// Ticket Result
const ticketData = ref<KioskCheckinResponse | null>(null)

// Idle timer reset (Kiosk automatically resets to home after 45s of inactivity on step 2/3)
let idleTimer: any = null
function resetIdleTimer() {
  if (idleTimer) clearTimeout(idleTimer)
  idleTimer = setTimeout(() => {
    handleReset()
  }, 45000)
}

function appendKey(val: string) {
  resetIdleTimer()
  searchQuery.value += val
}

function backspaceKey() {
  resetIdleTimer()
  searchQuery.value = searchQuery.value.slice(0, -1)
}

function clearKey() {
  resetIdleTimer()
  searchQuery.value = ''
}

async function fetchPoliList() {
  try {
    const res = await api.get<PoliUnit[]>('/master/poli')
    if (res.success && res.data) {
      poliList.value = res.data.filter(p => p.status_aktif)
    }
  } catch (err) {
    console.error('Failed to load poli units:', err)
  }
}

async function handleSearch() {
  resetIdleTimer()
  searchError.value = ''
  if (!searchQuery.value.trim()) {
    searchError.value = 'Silakan masukkan No. Rekam Medis, NIK KTP, atau No. Handphone'
    return
  }

  isSearching.value = true
  try {
    const res = await api.get<Patient>('/public/kiosk/search', { q: searchQuery.value.trim() })
    if (res.success && res.data) {
      selectedPatient.value = res.data
      currentStep.value = 2
    } else {
      searchError.value = res.message || 'Data pasien tidak ditemukan. Silakan hubungi loket pendaftaran fisik.'
    }
  } catch (err: any) {
    searchError.value = err.message || 'Data pasien tidak ditemukan. Silakan hubungi petugas pendaftaran.'
  } finally {
    isSearching.value = false
  }
}

async function handleCheckin() {
  resetIdleTimer()
  if (!selectedPatient.value || !selectedPoliId.value) return

  isSubmitting.value = true
  try {
    const res = await api.post<KioskCheckinResponse>('/public/kiosk/checkin', {
      query: selectedPatient.value.no_rm,
      poli_id: selectedPoliId.value,
      doctor_id: '',
      guarantor: guarantorType.value
    })

    if (res.success && res.data) {
      ticketData.value = res.data
      currentStep.value = 3
      playChime()
    } else {
      alert(res.message || 'Gagal memproses check-in mandiri.')
    }
  } catch (err: any) {
    alert(err.message || 'Gagal memproses check-in mandiri.')
  } finally {
    isSubmitting.value = false
  }
}

function playChime() {
  try {
    const ctx = new (window.AudioContext || (window as any).webkitAudioContext)()
    const osc = ctx.createOscillator()
    const gain = ctx.createGain()
    osc.connect(gain)
    gain.connect(ctx.destination)
    osc.frequency.setValueAtTime(587.33, ctx.currentTime) // D5
    osc.frequency.setValueAtTime(880, ctx.currentTime + 0.15) // A5
    gain.gain.setValueAtTime(0.3, ctx.currentTime)
    gain.gain.exponentialRampToValueAtTime(0.01, ctx.currentTime + 0.6)
    osc.start()
    osc.stop(ctx.currentTime + 0.6)
  } catch (e) {
    // Audio context not allowed or unsupported
  }
}

function printTicket() {
  window.print()
}

function handleReset() {
  if (idleTimer) clearTimeout(idleTimer)
  searchQuery.value = ''
  selectedPatient.value = null
  selectedPoliId.value = null
  ticketData.value = null
  searchError.value = ''
  currentStep.value = 1
}

onMounted(() => {
  fetchPoliList()
})

onUnmounted(() => {
  if (idleTimer) clearTimeout(idleTimer)
})
</script>

<template>
  <div class="min-h-screen bg-gradient-to-br from-[#F0F9FF] via-white to-[#E0F2FE] flex flex-col justify-between p-4 md:p-8 select-none">
    <!-- Header Top Brand Bar -->
    <header class="flex items-center justify-between pb-4 border-b border-sky-100 max-w-5xl w-full mx-auto">
      <div class="flex items-center gap-3">
        <div class="w-12 h-12 rounded-xl bg-[#0284C7] text-white flex items-center justify-center font-black text-2xl shadow-md">
          S
        </div>
        <div>
          <h1 class="text-xl md:text-2xl font-black text-[#0F172A] tracking-tight">ANJUNGAN PASIEN MANDIRI (APM)</h1>
          <p class="text-xs md:text-sm text-[#0284C7] font-semibold">SIMRS-ASOY • Layanan Cepat Check-In & Cetak Antrean</p>
        </div>
      </div>

      <div class="flex items-center gap-2">
        <button
          v-if="currentStep > 1"
          type="button"
          class="px-4 py-2 bg-white border border-slate-200 rounded-xl text-slate-700 font-bold text-xs hover:bg-slate-50 flex items-center gap-1.5 shadow-xs"
          @click="handleReset"
        >
          <RotateCcw class="w-4 h-4 text-slate-500" />
          <span>Mulai Dari Awal</span>
        </button>
      </div>
    </header>

    <!-- Main Dynamic Workspace -->
    <main class="flex-1 max-w-5xl w-full mx-auto flex items-center justify-center py-6">
      <!-- STEP 1: IDENTIFICATION VIA VIRTUAL KEYPAD -->
      <div v-if="currentStep === 1" class="w-full max-w-2xl bg-white rounded-2xl shadow-xl border border-sky-100 p-6 md:p-8 space-y-6">
        <div class="text-center space-y-1">
          <div class="inline-flex p-3 rounded-2xl bg-[#E0F2FE] text-[#0284C7] mb-2">
            <UserCheck class="w-8 h-8" />
          </div>
          <h2 class="text-2xl font-bold text-slate-800">Sentuh Layar untuk Check-In</h2>
          <p class="text-sm text-slate-500">Ketikkan No. Rekam Medis (RM), NIK KTP, atau No. Handphone Anda</p>
        </div>

        <!-- Search Input Display -->
        <div class="relative">
          <input
            v-model="searchQuery"
            type="text"
            readonly
            placeholder="Sentuh keypad angka di bawah..."
            class="w-full h-14 text-center font-mono text-2xl font-bold tracking-wider bg-slate-50 border-2 border-[#BAE6FD] focus:border-[#0284C7] rounded-xl outline-none text-slate-800 shadow-inner"
          />
        </div>

        <div v-if="searchError" class="p-3 bg-red-50 border border-red-200 rounded-xl text-xs text-red-600 font-semibold text-center">
          {{ searchError }}
        </div>

        <!-- Touchscreen Numerical Keypad -->
        <div class="grid grid-cols-3 gap-3">
          <button
            v-for="k in ['1','2','3','4','5','6','7','8','9']"
            :key="k"
            type="button"
            class="h-14 rounded-xl bg-slate-50 border border-slate-200 text-2xl font-bold text-slate-800 hover:bg-[#E0F2FE] hover:text-[#0284C7] active:scale-95 transition-all shadow-xs"
            @click="appendKey(k)"
          >
            {{ k }}
          </button>
          <button
            type="button"
            class="h-14 rounded-xl bg-amber-50 border border-amber-200 text-sm font-bold text-amber-700 hover:bg-amber-100 active:scale-95 transition-all"
            @click="clearKey"
          >
            HAPUS SEMUA
          </button>
          <button
            type="button"
            class="h-14 rounded-xl bg-slate-50 border border-slate-200 text-2xl font-bold text-slate-800 hover:bg-[#E0F2FE] hover:text-[#0284C7] active:scale-95 transition-all shadow-xs"
            @click="appendKey('0')"
          >
            0
          </button>
          <button
            type="button"
            class="h-14 rounded-xl bg-slate-100 border border-slate-200 text-sm font-bold text-slate-700 hover:bg-slate-200 active:scale-95 transition-all"
            @click="backspaceKey"
          >
            ⌫ BACK
          </button>
        </div>

        <BaseButton
          variant="primary"
          size="lg"
          block
          class="h-14 text-base font-bold shadow-md"
          :loading="isSearching"
          @click="handleSearch"
        >
          <Search class="w-5 h-5 mr-2" />
          Cari Data & Lanjutkan
        </BaseButton>
      </div>

      <!-- STEP 2: VERIFY IDENTITY & SELECT POLI UNIT -->
      <div v-else-if="currentStep === 2 && selectedPatient" class="w-full max-w-3xl bg-white rounded-2xl shadow-xl border border-sky-100 p-6 md:p-8 space-y-6">
        <!-- Patient Found Header -->
        <div class="bg-[#F0F9FF] border border-[#BAE6FD] p-4 rounded-xl flex items-center justify-between flex-wrap gap-3">
          <div>
            <span class="text-xs uppercase font-bold text-[#0284C7] tracking-wider block">Pasien Terkonfirmasi</span>
            <span class="text-xl font-bold text-[#0F172A] block">{{ selectedPatient.nama_pasien }}</span>
            <span class="text-xs text-slate-600">NIK: {{ selectedPatient.nik || '-' }} • Kelamin: {{ selectedPatient.jenis_kelamin === 'L' ? 'Laki-Laki' : 'Perempuan' }}</span>
          </div>
          <div class="text-right">
            <span class="text-xs text-slate-500 block">No. Rekam Medis</span>
            <span class="font-mono text-lg font-black text-[#0284C7] bg-white px-3 py-1 rounded-lg border border-[#BAE6FD] block">{{ selectedPatient.no_rm }}</span>
          </div>
        </div>

        <!-- Select Poli Unit -->
        <div class="space-y-3">
          <label class="text-sm font-bold text-slate-800 block">Pilih Poli Tujuan Pelayanan Hari Ini:</label>
          <div class="grid grid-cols-2 sm:grid-cols-3 gap-3">
            <div
              v-for="poli in poliList"
              :key="poli.id"
              :class="[
                'p-4 rounded-xl border-2 text-center cursor-pointer transition-all active:scale-95 flex flex-col items-center justify-center gap-1.5',
                selectedPoliId === poli.id
                  ? 'border-[#0284C7] bg-[#E0F2FE] text-[#0369A1] font-bold shadow-sm'
                  : 'border-slate-200 bg-slate-50 hover:border-sky-300 text-slate-700'
              ]"
              @click="selectedPoliId = poli.id; resetIdleTimer()"
            >
              <Building2 class="w-6 h-6 text-[#0284C7]" />
              <span class="text-xs font-bold leading-tight">{{ poli.nama_poli }}</span>
            </div>
          </div>
        </div>

        <!-- Select Guarantor / Penjamin -->
        <div class="space-y-2">
          <label class="text-sm font-bold text-slate-800 block">Metode Pembayaran:</label>
          <div class="grid grid-cols-3 gap-3">
            <button
              v-for="gt in [
                { id: 'UMUM', label: 'Pasien Umum / Mandiri' },
                { id: 'BPJS', label: 'BPJS Kesehatan' },
                { id: 'ASURANSI', label: 'Asuransi Swasta' }
              ]"
              :key="gt.id"
              type="button"
              :class="[
                'py-3 px-2 rounded-xl border text-xs font-bold transition-all',
                guarantorType === gt.id
                  ? 'border-[#0284C7] bg-[#0284C7] text-white shadow-xs'
                  : 'border-slate-200 bg-slate-50 text-slate-700 hover:bg-slate-100'
              ]"
              @click="guarantorType = gt.id; resetIdleTimer()"
            >
              {{ gt.label }}
            </button>
          </div>
        </div>

        <!-- Action Buttons -->
        <div class="flex items-center justify-between pt-4 border-t border-slate-100 gap-3">
          <BaseButton variant="secondary" size="lg" @click="currentStep = 1">
            <ArrowLeft class="w-4 h-4 mr-1" />
            Kembali
          </BaseButton>

          <BaseButton
            variant="primary"
            size="lg"
            class="flex-1 h-14 text-base font-bold shadow-md"
            :disabled="!selectedPoliId"
            :loading="isSubmitting"
            @click="handleCheckin"
          >
            <CheckCircle2 class="w-5 h-5 mr-2" />
            Konfirmasi & Ambil Nomor Antrean
          </BaseButton>
        </div>
      </div>

      <!-- STEP 3: TICKET PRINT PREVIEW & INSTRUCTIONS -->
      <div v-else-if="currentStep === 3 && ticketData" class="w-full max-w-md bg-white rounded-2xl shadow-2xl border-2 border-[#0284C7] p-6 space-y-6 text-center animate-fade-in">
        <div class="w-16 h-16 rounded-full bg-emerald-100 text-emerald-600 flex items-center justify-center mx-auto shadow-inner">
          <CheckCircle2 class="w-10 h-10" />
        </div>

        <div>
          <h2 class="text-xl font-black text-slate-900 tracking-tight">CHECK-IN MANDIRI BERHASIL</h2>
          <p class="text-xs text-slate-500">Silakan simpan struk nomor antrean Anda di bawah ini</p>
        </div>

        <!-- Ticket Card Box -->
        <div class="bg-slate-50 border-2 border-dashed border-slate-300 rounded-xl p-5 text-center space-y-3">
          <span class="text-xs font-bold text-slate-400 uppercase tracking-widest block">NOMOR ANTREAN POLI</span>
          <div class="text-5xl font-black font-mono text-[#0284C7] tracking-tight">
            {{ ticketData.queue_code }}
          </div>

          <div class="h-px bg-slate-200 my-2"></div>

          <div class="text-xs text-slate-600 space-y-1 text-left">
            <div class="flex justify-between">
              <span class="text-slate-400">Nama Pasien:</span>
              <span class="font-bold text-slate-800">{{ ticketData.patient.nama_pasien }}</span>
            </div>
            <div class="flex justify-between">
              <span class="text-slate-400">No. RM:</span>
              <span class="font-mono font-bold text-slate-800">{{ ticketData.patient.no_rm }}</span>
            </div>
            <div class="flex justify-between">
              <span class="text-slate-400">Poli Tujuan:</span>
              <span class="font-bold text-[#0284C7]">{{ ticketData.poli_name }}</span>
            </div>
            <div class="flex justify-between">
              <span class="text-slate-400">Waktu Tunggu Estimasi:</span>
              <span class="font-bold text-emerald-600">&plusmn; {{ ticketData.estimated_time }}</span>
            </div>
          </div>
        </div>

        <div class="space-y-2">
          <BaseButton variant="primary" size="lg" block class="h-12 font-bold shadow-md" @click="printTicket">
            <Printer class="w-5 h-5 mr-2" />
            Cetak Karcis Antrean
          </BaseButton>

          <BaseButton variant="secondary" size="md" block @click="handleReset">
            Selesai / Pasien Berikutnya
          </BaseButton>
        </div>
      </div>
    </main>

    <!-- Kiosk Footer Note -->
    <footer class="text-center text-xs text-slate-400 pt-4 border-t border-sky-100 max-w-5xl w-full mx-auto">
      SIMRS-ASOY Self Service Kiosk • Mematuhi Standar Pelayanan Minimal (SPM) Rawat Jalan
    </footer>
  </div>
</template>

<style scoped>
@media print {
  body * {
    visibility: hidden;
  }
  .animate-fade-in, .animate-fade-in * {
    visibility: visible;
  }
  .animate-fade-in {
    position: absolute;
    left: 0;
    top: 0;
    width: 80mm;
    border: none !important;
    box-shadow: none !important;
    padding: 0 !important;
  }
}
</style>
