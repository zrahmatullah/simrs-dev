<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { api } from '@/api/client'
import type { Odontogram } from '@/types'
import BaseButton from '@/components/common/BaseButton.vue'
import { Save, RefreshCw, CheckCircle2, AlertCircle, Info } from 'lucide-vue-next'

const props = defineProps<{
  visitId: string
  patientId: string
  doctorId: string
}>()

const isLoading = ref(false)
const isSaving = ref(false)
const saveSuccess = ref(false)
const activeCondition = ref<'SOU' | 'CAR' | 'AMF' | 'GIF' | 'MIS' | 'EXT' | 'IMP' | 'CRN'>('CAR')
const activeSurface = ref('MODBL')
const odontogramMap = ref<Record<string, Odontogram>>({})

// Permanent Teeth Quadrants (FDI 2-Digit)
const q1 = ['18', '17', '16', '15', '14', '13', '12', '11'] // Upper Right
const q2 = ['21', '22', '23', '24', '25', '26', '27', '28'] // Upper Left
const q4 = ['48', '47', '46', '45', '44', '43', '42', '41'] // Lower Right
const q3 = ['31', '32', '33', '34', '35', '36', '37', '38'] // Lower Left

// Deciduous Teeth Quadrants (Anak)
const d1 = ['55', '54', '53', '52', '51']
const d2 = ['61', '62', '63', '64', '65']
const d4 = ['85', '84', '83', '82', '81']
const d3 = ['71', '72', '73', '74', '75']

const showDeciduous = ref(false)

const conditions = [
  { id: 'SOU', label: 'Sound (Gigi Sehat)', color: '#FFFFFF', border: '#94A3B8', text: '#334155' },
  { id: 'CAR', label: 'Caries (Karies/Lubang)', color: '#EF4444', border: '#DC2626', text: '#FFFFFF' },
  { id: 'AMF', label: 'Amalgam (Tumpatan Amalgam)', color: '#475569', border: '#334155', text: '#FFFFFF' },
  { id: 'GIF', label: 'GIC / Composite (Tumpatan Estetik)', color: '#0284C7', border: '#0369A1', text: '#FFFFFF' },
  { id: 'MIS', label: 'Missing (Gigi Hilang)', color: '#1E293B', border: '#0F172A', text: '#FFFFFF' },
  { id: 'EXT', label: 'Extraction (Sisa Akar / Cabut)', color: '#F97316', border: '#EA580C', text: '#FFFFFF' },
  { id: 'IMP', label: 'Impacted (Gigi Impaksi)', color: '#A855F7', border: '#9333EA', text: '#FFFFFF' },
  { id: 'CRN', label: 'Crown (Mahkota Tiruan)', color: '#EAB308', border: '#CA8A04', text: '#FFFFFF' }
]

const summaryStats = computed(() => {
  let caries = 0
  let missing = 0
  let fillings = 0
  let others = 0

  Object.values(odontogramMap.value).forEach(o => {
    if (o.condition === 'CAR') caries++
    else if (o.condition === 'MIS' || o.condition === 'EXT') missing++
    else if (o.condition === 'AMF' || o.condition === 'GIF' || o.condition === 'CRN') fillings++
    else if (o.condition !== 'SOU') others++
  })

  return { caries, missing, fillings, others, dmfScore: caries + missing + fillings }
})

async function fetchOdontogram() {
  if (!props.visitId) return
  isLoading.value = true
  try {
    const res = await api.get<Odontogram[]>(`/clinical/odontogram/visit/${props.visitId}`)
    if (res.success && res.data) {
      const map: Record<string, Odontogram> = {}
      res.data.forEach(item => {
        map[item.tooth_number] = item
      })
      odontogramMap.value = map
    }
  } catch (err) {
    console.error('Failed to load odontogram:', err)
  } finally {
    isLoading.value = false
  }
}

function handleToothClick(tooth: string) {
  const current = odontogramMap.value[tooth]
  const newCondition = activeCondition.value

  odontogramMap.value[tooth] = {
    visit_id: props.visitId,
    patient_id: props.patientId,
    doctor_id: props.doctorId,
    tooth_number: tooth,
    condition: newCondition,
    surface: activeSurface.value,
    notes: current?.notes || ''
  }
}

function getToothColor(tooth: string): string {
  const item = odontogramMap.value[tooth]
  if (!item) return '#FFFFFF'
  const c = conditions.find(cond => cond.id === item.condition)
  return c ? c.color : '#FFFFFF'
}

function getToothTextColor(tooth: string): string {
  const item = odontogramMap.value[tooth]
  if (!item || item.condition === 'SOU') return '#0F172A'
  return '#FFFFFF'
}

async function saveAllOdontogram() {
  isSaving.value = true
  saveSuccess.value = false
  try {
    const promises = Object.values(odontogramMap.value).map(item => {
      return api.post('/clinical/odontogram', {
        visit_id: props.visitId,
        patient_id: props.patientId,
        doctor_id: props.doctorId,
        tooth_number: item.tooth_number,
        condition: item.condition,
        surface: item.surface,
        notes: item.notes
      })
    })

    await Promise.all(promises)
    saveSuccess.value = true
    setTimeout(() => { saveSuccess.value = false }, 3000)
  } catch (err) {
    alert('Gagal menyimpan perubahan odontogram.')
  } finally {
    isSaving.value = false
  }
}

watch(() => props.visitId, () => {
  fetchOdontogram()
}, { immediate: true })

onMounted(() => {
  fetchOdontogram()
})
</script>

<template>
  <div class="space-y-4 bg-white border border-[#E2E8F0] rounded-[8px] p-4 shadow-xs">
    <!-- Header -->
    <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3 border-b border-[#F1F5F9] pb-3">
      <div>
        <h3 class="text-[15px] font-bold text-[#0F172A]">Pemeriksaan Odontogram (Poli Gigi & Mulut)</h3>
        <p class="text-[12px] text-[#64748B]">Standar Notasi FDI Two-Digit World Dental Federation</p>
      </div>

      <div class="flex items-center gap-2">
        <BaseButton
          variant="outline"
          size="sm"
          @click="showDeciduous = !showDeciduous"
        >
          {{ showDeciduous ? 'Sembunyikan Gigi Susu' : 'Tampilkan Gigi Susu (Anak)' }}
        </BaseButton>

        <BaseButton
          variant="primary"
          size="sm"
          :loading="isSaving"
          @click="saveAllOdontogram"
        >
          <Save class="w-3.5 h-3.5 mr-1" />
          Simpan Odontogram
        </BaseButton>
      </div>
    </div>

    <!-- Feedback alert -->
    <div v-if="saveSuccess" class="p-2.5 bg-emerald-50 border border-emerald-200 rounded-md text-xs text-emerald-700 font-semibold flex items-center gap-2">
      <CheckCircle2 class="w-4 h-4 text-emerald-600" />
      <span>Peta odontogram berhasil disimpan ke rekam medis pasien!</span>
    </div>

    <!-- DMF-T Quick Metrics -->
    <div class="grid grid-cols-2 sm:grid-cols-5 gap-2.5">
      <div class="p-2.5 bg-slate-50 border border-slate-200 rounded-lg text-center">
        <span class="text-[10px] text-slate-500 font-bold uppercase block">Skor DMF-T</span>
        <span class="text-xl font-bold font-mono text-[#0284C7]">{{ summaryStats.dmfScore }}</span>
      </div>
      <div class="p-2.5 bg-red-50 border border-red-200 rounded-lg text-center">
        <span class="text-[10px] text-red-600 font-bold uppercase block">Decay / Karies (D)</span>
        <span class="text-xl font-bold font-mono text-red-600">{{ summaryStats.caries }}</span>
      </div>
      <div class="p-2.5 bg-slate-100 border border-slate-300 rounded-lg text-center">
        <span class="text-[10px] text-slate-700 font-bold uppercase block">Missing (M)</span>
        <span class="text-xl font-bold font-mono text-slate-800">{{ summaryStats.missing }}</span>
      </div>
      <div class="p-2.5 bg-sky-50 border border-sky-200 rounded-lg text-center">
        <span class="text-[10px] text-sky-700 font-bold uppercase block">Filling / Tumpatan (F)</span>
        <span class="text-xl font-bold font-mono text-sky-700">{{ summaryStats.fillings }}</span>
      </div>
      <div class="p-2.5 bg-purple-50 border border-purple-200 rounded-lg text-center col-span-2 sm:col-span-1">
        <span class="text-[10px] text-purple-700 font-bold uppercase block">Lainnya (Imp/Crn)</span>
        <span class="text-xl font-bold font-mono text-purple-700">{{ summaryStats.others }}</span>
      </div>
    </div>

    <!-- Condition Palette Selector -->
    <div class="p-3 bg-slate-50 border border-slate-200 rounded-lg space-y-2">
      <div class="flex items-center justify-between">
        <span class="text-xs font-bold text-slate-700">Pilih Kondisi Gigi (Klik gigi untuk menerapkan):</span>
        <span class="text-[11px] text-slate-500 font-medium">Kondisi Aktif: <strong class="text-[#0284C7]">{{ conditions.find(c => c.id === activeCondition)?.label }}</strong></span>
      </div>

      <div class="flex flex-wrap gap-2">
        <button
          v-for="cond in conditions"
          :key="cond.id"
          type="button"
          :class="[
            'px-2.5 py-1.5 rounded-md text-xs font-semibold border transition-all flex items-center gap-1.5',
            activeCondition === cond.id
              ? 'ring-2 ring-[#0284C7] ring-offset-1 font-bold shadow-xs'
              : 'hover:bg-white'
          ]"
          :style="{
            backgroundColor: cond.color,
            borderColor: cond.border,
            color: cond.text
          }"
          @click="activeCondition = cond.id as any"
        >
          <span class="w-2.5 h-2.5 rounded-full" :style="{ backgroundColor: cond.border }"></span>
          <span>{{ cond.id }} - {{ cond.label.split('(')[0] }}</span>
        </button>
      </div>
    </div>

    <!-- Odontogram Interactive Chart Display -->
    <div class="border border-slate-200 rounded-xl p-4 bg-[#F8FAFC] space-y-4 overflow-x-auto text-center">
      <!-- Upper Jaw (Maksila) -->
      <div class="space-y-1">
        <span class="text-[11px] font-bold text-slate-500 uppercase tracking-widest block">RAHANG ATAS (MAKSILA)</span>
        <!-- Permanent Teeth: Q1 & Q2 -->
        <div class="flex justify-center items-center gap-1 sm:gap-2">
          <!-- Q1: 18..11 -->
          <div class="flex gap-1">
            <div
              v-for="t in q1"
              :key="t"
              :class="[
                'w-8 h-12 sm:w-10 sm:h-14 rounded-md border text-center flex flex-col justify-between p-1 cursor-pointer transition-all hover:scale-105 active:scale-95 shadow-2xs',
                odontogramMap[t]?.condition ? 'font-bold' : 'bg-white border-slate-300'
              ]"
              :style="{
                backgroundColor: getToothColor(t),
                borderColor: '#64748B',
                color: getToothTextColor(t)
              }"
              @click="handleToothClick(t)"
            >
              <span class="text-[10px] font-mono leading-none">{{ t }}</span>
              <span class="text-[11px] font-black leading-none uppercase">{{ odontogramMap[t]?.condition || '—' }}</span>
            </div>
          </div>

          <div class="w-px h-12 bg-slate-300 mx-1"></div>

          <!-- Q2: 21..28 -->
          <div class="flex gap-1">
            <div
              v-for="t in q2"
              :key="t"
              :class="[
                'w-8 h-12 sm:w-10 sm:h-14 rounded-md border text-center flex flex-col justify-between p-1 cursor-pointer transition-all hover:scale-105 active:scale-95 shadow-2xs',
                odontogramMap[t]?.condition ? 'font-bold' : 'bg-white border-slate-300'
              ]"
              :style="{
                backgroundColor: getToothColor(t),
                borderColor: '#64748B',
                color: getToothTextColor(t)
              }"
              @click="handleToothClick(t)"
            >
              <span class="text-[10px] font-mono leading-none">{{ t }}</span>
              <span class="text-[11px] font-black leading-none uppercase">{{ odontogramMap[t]?.condition || '—' }}</span>
            </div>
          </div>
        </div>

        <!-- Deciduous Upper: 55..51 | 61..65 (Optional) -->
        <div v-if="showDeciduous" class="flex justify-center items-center gap-1 sm:gap-2 pt-2">
          <div class="flex gap-1">
            <div
              v-for="t in d1"
              :key="t"
              class="w-7 h-10 rounded border border-slate-300 text-center flex flex-col justify-between p-0.5 cursor-pointer hover:scale-105 transition-all text-xs"
              :style="{ backgroundColor: getToothColor(t), color: getToothTextColor(t) }"
              @click="handleToothClick(t)"
            >
              <span class="text-[9px] font-mono">{{ t }}</span>
              <span class="text-[10px] font-bold">{{ odontogramMap[t]?.condition || '—' }}</span>
            </div>
          </div>
          <div class="w-px h-8 bg-slate-300 mx-1"></div>
          <div class="flex gap-1">
            <div
              v-for="t in d2"
              :key="t"
              class="w-7 h-10 rounded border border-slate-300 text-center flex flex-col justify-between p-0.5 cursor-pointer hover:scale-105 transition-all text-xs"
              :style="{ backgroundColor: getToothColor(t), color: getToothTextColor(t) }"
              @click="handleToothClick(t)"
            >
              <span class="text-[9px] font-mono">{{ t }}</span>
              <span class="text-[10px] font-bold">{{ odontogramMap[t]?.condition || '—' }}</span>
            </div>
          </div>
        </div>
      </div>

      <div class="h-px bg-slate-200 w-3/4 mx-auto my-2"></div>

      <!-- Lower Jaw (Mandibula) -->
      <div class="space-y-1">
        <!-- Deciduous Lower: 85..81 | 71..75 (Optional) -->
        <div v-if="showDeciduous" class="flex justify-center items-center gap-1 sm:gap-2 pb-2">
          <div class="flex gap-1">
            <div
              v-for="t in d4"
              :key="t"
              class="w-7 h-10 rounded border border-slate-300 text-center flex flex-col justify-between p-0.5 cursor-pointer hover:scale-105 transition-all text-xs"
              :style="{ backgroundColor: getToothColor(t), color: getToothTextColor(t) }"
              @click="handleToothClick(t)"
            >
              <span class="text-[10px] font-bold">{{ odontogramMap[t]?.condition || '—' }}</span>
              <span class="text-[9px] font-mono">{{ t }}</span>
            </div>
          </div>
          <div class="w-px h-8 bg-slate-300 mx-1"></div>
          <div class="flex gap-1">
            <div
              v-for="t in d3"
              :key="t"
              class="w-7 h-10 rounded border border-slate-300 text-center flex flex-col justify-between p-0.5 cursor-pointer hover:scale-105 transition-all text-xs"
              :style="{ backgroundColor: getToothColor(t), color: getToothTextColor(t) }"
              @click="handleToothClick(t)"
            >
              <span class="text-[10px] font-bold">{{ odontogramMap[t]?.condition || '—' }}</span>
              <span class="text-[9px] font-mono">{{ t }}</span>
            </div>
          </div>
        </div>

        <!-- Permanent Teeth: Q4 & Q3 -->
        <div class="flex justify-center items-center gap-1 sm:gap-2">
          <!-- Q4: 48..41 -->
          <div class="flex gap-1">
            <div
              v-for="t in q4"
              :key="t"
              :class="[
                'w-8 h-12 sm:w-10 sm:h-14 rounded-md border text-center flex flex-col justify-between p-1 cursor-pointer transition-all hover:scale-105 active:scale-95 shadow-2xs',
                odontogramMap[t]?.condition ? 'font-bold' : 'bg-white border-slate-300'
              ]"
              :style="{
                backgroundColor: getToothColor(t),
                borderColor: '#64748B',
                color: getToothTextColor(t)
              }"
              @click="handleToothClick(t)"
            >
              <span class="text-[11px] font-black leading-none uppercase">{{ odontogramMap[t]?.condition || '—' }}</span>
              <span class="text-[10px] font-mono leading-none">{{ t }}</span>
            </div>
          </div>

          <div class="w-px h-12 bg-slate-300 mx-1"></div>

          <!-- Q3: 31..38 -->
          <div class="flex gap-1">
            <div
              v-for="t in q3"
              :key="t"
              :class="[
                'w-8 h-12 sm:w-10 sm:h-14 rounded-md border text-center flex flex-col justify-between p-1 cursor-pointer transition-all hover:scale-105 active:scale-95 shadow-2xs',
                odontogramMap[t]?.condition ? 'font-bold' : 'bg-white border-slate-300'
              ]"
              :style="{
                backgroundColor: getToothColor(t),
                borderColor: '#64748B',
                color: getToothTextColor(t)
              }"
              @click="handleToothClick(t)"
            >
              <span class="text-[11px] font-black leading-none uppercase">{{ odontogramMap[t]?.condition || '—' }}</span>
              <span class="text-[10px] font-mono leading-none">{{ t }}</span>
            </div>
          </div>
        </div>
        <span class="text-[11px] font-bold text-slate-500 uppercase tracking-widest block pt-1">RAHANG BAWAH (MANDIBULA)</span>
      </div>
    </div>
  </div>
</template>
