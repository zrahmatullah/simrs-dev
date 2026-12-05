<script setup lang="ts">
import { ref } from 'vue'
import { api } from '@/api/client'
import BaseButton from '@/components/common/BaseButton.vue'
import {
  Star,
  HeartHandshake,
  CheckCircle2,
  Building,
  UserCheck,
  Stethoscope,
  Pill,
  Send,
  MessageSquare
} from 'lucide-vue-next'

const ratings = ref({
  pendaftaran: 5,
  dokter: 5,
  farmasi: 5,
  fasilitas: 5
})

const complaintCategory = ref('TIDAK_ADA')
const feedback = ref('')
const isAnonymous = ref(false)
const isSubmitting = ref(false)
const isSubmitted = ref(false)

async function submitSurvey() {
  isSubmitting.value = true
  try {
    const res = await api.post('/public/surveys', {
      rating_pendaftaran: ratings.value.pendaftaran,
      rating_dokter: ratings.value.dokter,
      rating_farmasi: ratings.value.farmasi,
      rating_fasilitas: ratings.value.fasilitas,
      feedback: feedback.value,
      complaint_category: complaintCategory.value,
      is_anonymous: isAnonymous.value
    })

    if (res.success) {
      isSubmitted.value = true
    } else {
      alert(res.message || 'Gagal mengirim survei.')
    }
  } catch (err: any) {
    alert(err.message || 'Gagal mengirim survei.')
  } finally {
    isSubmitting.value = false
  }
}

function resetForm() {
  ratings.value = {
    pendaftaran: 5,
    dokter: 5,
    farmasi: 5,
    fasilitas: 5
  }
  complaintCategory.value = 'TIDAK_ADA'
  feedback.value = ''
  isAnonymous.value = false
  isSubmitted.value = false
}
</script>

<template>
  <div class="min-h-screen bg-gradient-to-br from-[#F0FDF4] via-white to-[#F0F9FF] flex flex-col justify-between p-4 md:p-8 select-none">
    <!-- Header -->
    <header class="flex items-center justify-between pb-4 border-b border-slate-200 max-w-2xl w-full mx-auto">
      <div class="flex items-center gap-3">
        <div class="w-10 h-10 rounded-xl bg-emerald-600 text-white flex items-center justify-center font-black text-xl shadow-md">
          <HeartHandshake class="w-6 h-6" />
        </div>
        <div>
          <h1 class="text-lg md:text-xl font-bold text-slate-800">Survei Kepuasan Pasien (IKM)</h1>
          <p class="text-xs text-emerald-600 font-semibold">SIMRS-ASOY • Penilaian Pelayanan & Masukan Anda</p>
        </div>
      </div>
    </header>

    <!-- Main Content -->
    <main class="flex-1 max-w-2xl w-full mx-auto flex items-center justify-center py-6">
      <!-- SUCCESS SCREEN -->
      <div v-if="isSubmitted" class="w-full bg-white rounded-2xl shadow-xl border border-emerald-100 p-8 text-center space-y-4">
        <div class="w-16 h-16 rounded-full bg-emerald-100 text-emerald-600 flex items-center justify-center mx-auto shadow-inner">
          <CheckCircle2 class="w-10 h-10" />
        </div>
        <h2 class="text-2xl font-black text-slate-800">Terima Kasih Banyak!</h2>
        <p class="text-sm text-slate-600 max-w-md mx-auto">
          Penilaian dan masukan Anda sangat berharga bagi kami untuk terus meningkatkan kualitas pelayanan kesehatan di klinik SIMRS-ASOY.
        </p>

        <div class="pt-4">
          <BaseButton variant="primary" size="lg" @click="resetForm">
            Kirim Penilaian Lain
          </BaseButton>
        </div>
      </div>

      <!-- SURVEY FORM -->
      <form v-else @submit.prevent="submitSurvey" class="w-full bg-white rounded-2xl shadow-xl border border-slate-200 p-6 md:p-8 space-y-6">
        <div class="text-center space-y-1">
          <h2 class="text-xl font-bold text-slate-800">Bagaimana Pengalaman Pelayanan Anda?</h2>
          <p class="text-xs text-slate-500">Pilih bintang 1 (Sangat Kurang) hingga 5 (Sangat Puas)</p>
        </div>

        <div class="space-y-4 divide-y divide-slate-100">
          <!-- 1. Pelayanan Loket Pendaftaran -->
          <div class="pt-2 flex items-center justify-between flex-wrap gap-2">
            <div class="flex items-center gap-2.5">
              <div class="p-2 rounded-lg bg-sky-50 text-[#0284C7]">
                <UserCheck class="w-5 h-5" />
              </div>
              <div>
                <span class="text-sm font-bold text-slate-800 block">1. Loket Pendaftaran & Admisi</span>
                <span class="text-[11px] text-slate-500">Kecepatan petugas & kejelasan informasi</span>
              </div>
            </div>

            <div class="flex items-center gap-1">
              <button
                v-for="star in 5"
                :key="star"
                type="button"
                class="p-1 text-2xl transition-transform hover:scale-110 active:scale-95"
                @click="ratings.pendaftaran = star"
              >
                <Star
                  :class="[
                    'w-6 h-6',
                    star <= ratings.pendaftaran ? 'text-amber-400 fill-amber-400' : 'text-slate-200'
                  ]"
                />
              </button>
            </div>
          </div>

          <!-- 2. Pelayanan Dokter Pemeriksa -->
          <div class="pt-4 flex items-center justify-between flex-wrap gap-2">
            <div class="flex items-center gap-2.5">
              <div class="p-2 rounded-lg bg-emerald-50 text-emerald-600">
                <Stethoscope class="w-5 h-5" />
              </div>
              <div>
                <span class="text-sm font-bold text-slate-800 block">2. Dokter & Tenaga Medis</span>
                <span class="text-[11px] text-slate-500">Keramahan, ketelitian, & penjelasan penyakit</span>
              </div>
            </div>

            <div class="flex items-center gap-1">
              <button
                v-for="star in 5"
                :key="star"
                type="button"
                class="p-1 text-2xl transition-transform hover:scale-110 active:scale-95"
                @click="ratings.dokter = star"
              >
                <Star
                  :class="[
                    'w-6 h-6',
                    star <= ratings.dokter ? 'text-amber-400 fill-amber-400' : 'text-slate-200'
                  ]"
                />
              </button>
            </div>
          </div>

          <!-- 3. Pelayanan Resep & Farmasi -->
          <div class="pt-4 flex items-center justify-between flex-wrap gap-2">
            <div class="flex items-center gap-2.5">
              <div class="p-2 rounded-lg bg-indigo-50 text-indigo-600">
                <Pill class="w-5 h-5" />
              </div>
              <div>
                <span class="text-sm font-bold text-slate-800 block">3. Pelayanan Resep Farmasi</span>
                <span class="text-[11px] text-slate-500">Waktu tunggu obat & edukasi aturan pakai</span>
              </div>
            </div>

            <div class="flex items-center gap-1">
              <button
                v-for="star in 5"
                :key="star"
                type="button"
                class="p-1 text-2xl transition-transform hover:scale-110 active:scale-95"
                @click="ratings.farmasi = star"
              >
                <Star
                  :class="[
                    'w-6 h-6',
                    star <= ratings.farmasi ? 'text-amber-400 fill-amber-400' : 'text-slate-200'
                  ]"
                />
              </button>
            </div>
          </div>

          <!-- 4. Fasilitas & Kebersihan Klinik -->
          <div class="pt-4 flex items-center justify-between flex-wrap gap-2">
            <div class="flex items-center gap-2.5">
              <div class="p-2 rounded-lg bg-teal-50 text-teal-600">
                <Building class="w-5 h-5" />
              </div>
              <div>
                <span class="text-sm font-bold text-slate-800 block">4. Fasilitas & Kenyamanan Ruang Tunggu</span>
                <span class="text-[11px] text-slate-500">Kebersihan toilet, AC, kursi, & layar antrean</span>
              </div>
            </div>

            <div class="flex items-center gap-1">
              <button
                v-for="star in 5"
                :key="star"
                type="button"
                class="p-1 text-2xl transition-transform hover:scale-110 active:scale-95"
                @click="ratings.fasilitas = star"
              >
                <Star
                  :class="[
                    'w-6 h-6',
                    star <= ratings.fasilitas ? 'text-amber-400 fill-amber-400' : 'text-slate-200'
                  ]"
                />
              </button>
            </div>
          </div>
        </div>

        <!-- Complaint Category -->
        <div class="space-y-1.5 pt-2">
          <label class="text-xs font-bold text-slate-700 block">Kategori Keluhan Khusus (Jika ada):</label>
          <div class="grid grid-cols-2 sm:grid-cols-3 gap-2">
            <button
              v-for="cat in [
                { id: 'TIDAK_ADA', label: 'Tidak Ada Keluhan' },
                { id: 'WAKTU_TUNGGU', label: 'Waktu Tunggu Antrean' },
                { id: 'KERAMAHAN', label: 'Sikap / Keramahan' },
                { id: 'FASILITAS', label: 'Kebersihan Fasilitas' },
                { id: 'OBAT', label: 'Ketersediaan Obat' },
                { id: 'BIAYA', label: 'Biaya / Tarif' }
              ]"
              :key="cat.id"
              type="button"
              :class="[
                'py-2 px-2 text-xs font-semibold rounded-lg border transition-all text-center',
                complaintCategory === cat.id
                  ? 'border-emerald-600 bg-emerald-50 text-emerald-800 font-bold'
                  : 'border-slate-200 bg-slate-50 text-slate-600 hover:bg-slate-100'
              ]"
              @click="complaintCategory = cat.id"
            >
              {{ cat.label }}
            </button>
          </div>
        </div>

        <!-- Feedback Textarea -->
        <div class="space-y-1.5">
          <label class="text-xs font-bold text-slate-700 block">Saran & Masukan Tambahan:</label>
          <textarea
            v-model="feedback"
            rows="3"
            placeholder="Tuliskan pengalaman atau saran Anda untuk kemajuan klinik kami..."
            class="w-full text-xs p-3 border border-slate-300 rounded-xl outline-none focus:border-emerald-500 focus:ring-2 focus:ring-emerald-100"
          ></textarea>
        </div>

        <!-- Anonymous Checkbox -->
        <div class="flex items-center gap-2">
          <input
            v-model="isAnonymous"
            type="checkbox"
            id="anon"
            class="w-4 h-4 text-emerald-600 rounded border-slate-300 focus:ring-emerald-500"
          />
          <label for="anon" class="text-xs text-slate-600 cursor-pointer">
            Kirim secara anonim (Nama saya tidak ditampilkan ke petugas)
          </label>
        </div>

        <BaseButton
          variant="primary"
          size="lg"
          block
          type="submit"
          class="h-12 text-sm font-bold bg-emerald-600 hover:bg-emerald-700 border-emerald-600 shadow-md"
          :loading="isSubmitting"
        >
          <Send class="w-4 h-4 mr-2" />
          Kirim Penilaian & Masukan
        </BaseButton>
      </form>
    </main>

    <!-- Footer -->
    <footer class="text-center text-xs text-slate-400 pt-4 border-t border-slate-200 max-w-2xl w-full mx-auto">
      Survei Kepuasan Berstandar Indeks Kepuasan Masyarakat (IKM) PermenPAN-RB No. 14/2017
    </footer>
  </div>
</template>
