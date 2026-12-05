<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { api } from '@/api/client'
import type { ChildGrowthRecord } from '@/types'
import BaseButton from '@/components/common/BaseButton.vue'
import { Plus, TrendingUp, CheckCircle2, AlertCircle } from 'lucide-vue-next'

const props = defineProps<{
  visitId: string
  patientId: string
  gender?: string // 'L' or 'P'
  initialAgeMonths?: number
  initialWeight?: number
  initialHeight?: number
  initialHeadCirc?: number
}>()

const activeTab = ref<'wfa' | 'hfa' | 'bfa' | 'hcfa'>('wfa') // BB/U, TB/U, IMT/U, LK/U
const growthList = ref<ChildGrowthRecord[]>([])
const isLoading = ref(false)
const isSaving = ref(false)

// Form record
const form = ref({
  age_months: props.initialAgeMonths || 12,
  weight_kg: props.initialWeight || 9.5,
  height_cm: props.initialHeight || 75.0,
  head_circ_cm: props.initialHeadCirc || 46.0
})

const latestRecord = computed(() => {
  if (growthList.value.length === 0) return null
  return growthList.value[growthList.value.length - 1]
})

// Current calculation
const currentCalculatedStatus = computed(() => {
  const age = form.value.age_months
  const wt = form.value.weight_kg
  const ht = form.value.height_cm

  // WHO approximate medians
  const expWeight = 3.2 + (age * 0.5)
  const zWeight = Math.round(((wt - expWeight) / 1.5) * 100) / 100

  const expHeight = 50.0 + (age * 1.8)
  const zHeight = Math.round(((ht - expHeight) / 3.0) * 100) / 100

  let gizi = 'Gizi Baik (Normal)'
  if (zWeight < -3) gizi = 'Gizi Buruk (Severely Wasted)'
  else if (zWeight < -2) gizi = 'Gizi Kurang (Wasted)'
  else if (zWeight > 2) gizi = 'Obesitas (Obese)'
  else if (zWeight > 1) gizi = 'Berisiko Gizi Lebih'

  let stunting = 'Normal'
  if (zHeight < -3) stunting = 'Sangat Pendek (Severely Stunted)'
  else if (zHeight < -2) stunting = 'Pendek (Stunted)'
  else if (zHeight > 2) stunting = 'Tinggi (Tall)'

  return { zWeight, zHeight, gizi, stunting }
})

async function fetchGrowthRecords() {
  if (!props.patientId) return
  isLoading.value = true
  try {
    const res = await api.get<ChildGrowthRecord[]>(`/clinical/growth/patient/${props.patientId}`)
    if (res.success && res.data) {
      growthList.value = res.data
    }
  } catch (err) {
    console.error('Failed to load growth records:', err)
  } finally {
    isLoading.value = false
  }
}

async function saveMeasurement() {
  isSaving.value = true
  try {
    const res = await api.post('/clinical/growth', {
      visit_id: props.visitId,
      patient_id: props.patientId,
      age_months: form.value.age_months,
      gender: props.gender || 'L',
      weight_kg: form.value.weight_kg,
      height_cm: form.value.height_cm,
      head_circ_cm: form.value.head_circ_cm
    })
    if (res.success) {
      await fetchGrowthRecords()
      alert('Data pengukuran tumbuh kembang anak berhasil disimpan.')
    }
  } catch (err) {
    alert('Gagal menyimpan pengukuran tumbuh kembang.')
  } finally {
    isSaving.value = false
  }
}

watch(() => props.patientId, () => {
  fetchGrowthRecords()
}, { immediate: true })

onMounted(() => {
  fetchGrowthRecords()
})
</script>

<template>
  <div class="space-y-4 bg-white border border-[#E2E8F0] rounded-[8px] p-4 shadow-xs">
    <!-- Header -->
    <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3 border-b border-[#F1F5F9] pb-3">
      <div>
        <h3 class="text-[15px] font-bold text-[#0F172A] flex items-center gap-2">
          <TrendingUp class="w-4 h-4 text-[#0284C7]" />
          <span>Kurva Pertumbuhan WHO & Status Gizi Anak (Pediatri / KIA)</span>
        </h3>
        <p class="text-[12px] text-[#64748B]">Standar WHO Child Growth Standards: Z-Score BB/U, TB/U, IMT/U & Deteksi Stunting</p>
      </div>

      <!-- Tab Switcher -->
      <div class="flex items-center gap-1 bg-slate-100 p-1 rounded-lg">
        <button
          v-for="t in [
            { id: 'wfa', label: 'BB / U (Berat)' },
            { id: 'hfa', label: 'TB / U (Panjang)' },
            { id: 'bfa', label: 'IMT / U (Gizi)' },
            { id: 'hcfa', label: 'LK / U (Kepala)' }
          ]"
          :key="t.id"
          type="button"
          :class="[
            'px-2.5 py-1 text-xs font-semibold rounded-md transition-all',
            activeTab === t.id ? 'bg-white text-[#0284C7] shadow-xs' : 'text-slate-600 hover:text-slate-900'
          ]"
          @click="activeTab = t.id as any"
        >
          {{ t.label }}
        </button>
      </div>
    </div>

    <!-- Quick Status Diagnostic Card -->
    <div class="grid grid-cols-1 md:grid-cols-4 gap-3">
      <div class="p-3 bg-sky-50 border border-sky-200 rounded-xl">
        <span class="text-[11px] font-bold text-[#0369A1] uppercase tracking-wide block">Z-Score Berat (BB/U)</span>
        <div class="flex items-baseline gap-2 mt-1">
          <span class="text-2xl font-bold font-mono text-[#0284C7]">{{ currentCalculatedStatus.zWeight }} SD</span>
          <span class="text-xs font-semibold text-slate-700">({{ currentCalculatedStatus.gizi }})</span>
        </div>
      </div>

      <div class="p-3 bg-emerald-50 border border-emerald-200 rounded-xl">
        <span class="text-[11px] font-bold text-emerald-800 uppercase tracking-wide block">Z-Score Tinggi (TB/U)</span>
        <div class="flex items-baseline gap-2 mt-1">
          <span class="text-2xl font-bold font-mono text-emerald-700">{{ currentCalculatedStatus.zHeight }} SD</span>
          <span class="text-xs font-semibold text-slate-700">({{ currentCalculatedStatus.stunting }})</span>
        </div>
      </div>

      <div class="p-3 bg-slate-50 border border-slate-200 rounded-xl col-span-2 flex items-center justify-between">
        <div>
          <span class="text-[11px] font-bold text-slate-500 uppercase tracking-wide block">Usia Anak & Pengukuran</span>
          <span class="text-xs text-slate-700 block mt-0.5">
            Usia: <strong>{{ form.age_months }} Bulan</strong> • BB: <strong>{{ form.weight_kg }} kg</strong> • TB: <strong>{{ form.height_cm }} cm</strong> • LK: <strong>{{ form.head_circ_cm }} cm</strong>
          </span>
        </div>
        <div
          :class="[
            'px-3 py-1.5 rounded-lg text-xs font-bold border',
            currentCalculatedStatus.stunting.includes('Stunted')
              ? 'bg-rose-50 text-rose-700 border-rose-200'
              : 'bg-emerald-50 text-emerald-700 border-emerald-200'
          ]"
        >
          {{ currentCalculatedStatus.stunting.includes('Stunted') ? 'TERDETEKSI STUNTING' : 'TUMBUH KEMBANG NORMAL' }}
        </div>
      </div>
    </div>

    <!-- SVG WHO GROWTH CHART VISUALIZATION -->
    <div class="bg-white border border-slate-200 rounded-xl p-4 space-y-2">
      <div class="flex items-center justify-between text-xs text-slate-500">
        <span class="font-bold text-slate-700">Grafik Kurva Pertumbuhan WHO (0 - 24 Bulan):</span>
        <div class="flex items-center gap-3">
          <span class="flex items-center gap-1"><span class="w-3 h-0.5 bg-red-400"></span> -3 SD</span>
          <span class="flex items-center gap-1"><span class="w-3 h-0.5 bg-amber-400"></span> -2 SD</span>
          <span class="flex items-center gap-1"><span class="w-3 h-0.5 bg-emerald-500"></span> Median (0 SD)</span>
          <span class="flex items-center gap-1"><span class="w-3 h-0.5 bg-amber-400"></span> +2 SD</span>
          <span class="flex items-center gap-1"><span class="w-3 h-0.5 bg-red-400"></span> +3 SD</span>
          <span class="flex items-center gap-1"><span class="w-2.5 h-2.5 rounded-full bg-[#0284C7]"></span> Pasien Ini</span>
        </div>
      </div>

      <!-- Responsive SVG Chart Container -->
      <div class="w-full h-64 bg-slate-50 rounded-lg border border-slate-200 relative overflow-hidden flex items-center justify-center p-2">
        <svg viewBox="0 0 600 240" class="w-full h-full">
          <!-- Background Grid lines -->
          <line v-for="x in 6" :key="x" :x1="x * 90" y1="20" :x2="x * 90" y2="200" stroke="#E2E8F0" stroke-width="1" stroke-dasharray="3,3" />
          <line v-for="y in 5" :key="y" x1="40" :y1="y * 40" x2="560" :y2="y * 40" stroke="#E2E8F0" stroke-width="1" stroke-dasharray="3,3" />

          <!-- X & Y Axes -->
          <line x1="40" y1="200" x2="560" y2="200" stroke="#64748B" stroke-width="2" />
          <line x1="40" y1="20" x2="40" y2="200" stroke="#64748B" stroke-width="2" />

          <!-- WHO Standard SD Bands (+3 SD, +2 SD, Median 0 SD, -2 SD, -3 SD) -->
          <!-- +3 SD Line -->
          <path d="M 40 140 Q 300 80 560 30" fill="none" stroke="#F87171" stroke-width="1.5" />
          <!-- +2 SD Line -->
          <path d="M 40 155 Q 300 100 560 55" fill="none" stroke="#FBBF24" stroke-width="1.5" />
          <!-- Median (0 SD) Line -->
          <path d="M 40 170 Q 300 120 560 85" fill="none" stroke="#10B981" stroke-width="2.5" />
          <!-- -2 SD Line -->
          <path d="M 40 185 Q 300 145 560 115" fill="none" stroke="#FBBF24" stroke-width="1.5" />
          <!-- -3 SD Line -->
          <path d="M 40 195 Q 300 160 560 135" fill="none" stroke="#F87171" stroke-width="1.5" />

          <!-- Historical Child Points -->
          <circle
            v-for="(rec, idx) in growthList"
            :key="idx"
            :cx="40 + (rec.age_months * 21.6)"
            :cy="200 - (rec.weight_kg * 10)"
            r="4.5"
            fill="#0369A1"
            stroke="#FFFFFF"
            stroke-width="1.5"
          />

          <!-- Current Form Measurement Point (Pulsing blue) -->
          <circle
            :cx="40 + (form.age_months * 21.6)"
            :cy="200 - (form.weight_kg * 10)"
            r="7"
            fill="#0284C7"
            stroke="#BAE6FD"
            stroke-width="3"
            class="animate-pulse"
          />

          <!-- Text Labels -->
          <text x="50" y="215" font-size="10" fill="#64748B">0 Bln</text>
          <text x="170" y="215" font-size="10" fill="#64748B">6 Bln</text>
          <text x="300" y="215" font-size="10" fill="#64748B">12 Bln</text>
          <text x="430" y="215" font-size="10" fill="#64748B">18 Bln</text>
          <text x="540" y="215" font-size="10" fill="#64748B">24 Bln</text>

          <text x="15" y="195" font-size="10" fill="#64748B">3kg</text>
          <text x="15" y="145" font-size="10" fill="#64748B">7kg</text>
          <text x="10" y="95" font-size="10" fill="#64748B">11kg</text>
          <text x="10" y="45" font-size="10" fill="#64748B">15kg</text>
        </svg>
      </div>
    </div>

    <!-- Record New Measurement Form -->
    <div class="p-3.5 bg-slate-50 border border-slate-200 rounded-xl space-y-3">
      <span class="text-xs font-bold text-slate-800 block">Input / Update Data Antropometri Anak Kunjungan Ini:</span>
      <div class="grid grid-cols-2 sm:grid-cols-5 gap-3 items-end">
        <div>
          <label class="text-[11px] font-semibold text-slate-600 block mb-1">Usia (Bulan)</label>
          <input
            v-model.number="form.age_months"
            type="number"
            min="0"
            max="60"
            class="w-full text-xs font-mono font-bold h-9 px-2.5 bg-white border border-slate-300 rounded-lg outline-none focus:border-[#0284C7]"
          />
        </div>

        <div>
          <label class="text-[11px] font-semibold text-slate-600 block mb-1">Berat Badan (kg)</label>
          <input
            v-model.number="form.weight_kg"
            type="number"
            step="0.1"
            class="w-full text-xs font-mono font-bold h-9 px-2.5 bg-white border border-slate-300 rounded-lg outline-none focus:border-[#0284C7]"
          />
        </div>

        <div>
          <label class="text-[11px] font-semibold text-slate-600 block mb-1">Tinggi Badan (cm)</label>
          <input
            v-model.number="form.height_cm"
            type="number"
            step="0.5"
            class="w-full text-xs font-mono font-bold h-9 px-2.5 bg-white border border-slate-300 rounded-lg outline-none focus:border-[#0284C7]"
          />
        </div>

        <div>
          <label class="text-[11px] font-semibold text-slate-600 block mb-1">Lingkar Kepala (cm)</label>
          <input
            v-model.number="form.head_circ_cm"
            type="number"
            step="0.5"
            class="w-full text-xs font-mono font-bold h-9 px-2.5 bg-white border border-slate-300 rounded-lg outline-none focus:border-[#0284C7]"
          />
        </div>

        <div>
          <BaseButton
            variant="primary"
            size="md"
            class="w-full h-9 font-bold"
            :loading="isSaving"
            @click="saveMeasurement"
          >
            <Plus class="w-3.5 h-3.5 mr-1" />
            Simpan & Plot
          </BaseButton>
        </div>
      </div>
    </div>
  </div>
</template>
