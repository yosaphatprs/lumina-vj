<template>
  <div
    v-if="open"
    class="fixed inset-0 z-50 grid place-items-center bg-black/60 p-6"
    @click="$emit('close')"
  >
    <div
      role="dialog"
      aria-label="Panduan cepat"
      class="w-full max-w-[640px] rounded-[6px] border border-[#262624] bg-[#121211]"
      @click.stop
    >
      <div class="flex items-start justify-between px-6 pt-5">
        <div>
          <h2 class="text-[16px] font-semibold text-[#f2ede4]">Panduan cepat</h2>
          <p class="mt-1 text-[12px] text-[#8e8c86]">
            Tiga langkah untuk menjalankan ibadah.
          </p>
        </div>
        <button
          type="button"
          class="grid h-7 w-7 place-items-center rounded-[4px] text-[#8e8c86] hover:bg-[#222220] hover:text-[#f2ede4]"
          @click="$emit('close')"
        >
          <X :size="15" />
        </button>
      </div>

      <ol class="grid grid-cols-1 gap-3 px-6 py-5 sm:grid-cols-3">
        <li
          v-for="([title, desc], i) in steps"
          :key="title"
          class="rounded-[6px] border border-[#262624] bg-[#191918] p-4"
        >
          <span class="font-mono text-[11px] text-[#8e8c86]">0{{ i + 1 }}</span>
          <p class="mt-2 text-[13px] font-semibold text-[#f2ede4]">{{ title }}</p>
          <p class="mt-1 text-[12px] leading-relaxed text-[#a6a39c]">{{ desc }}</p>
        </li>
      </ol>

      <div class="border-t border-[#262624] px-6 py-5">
        <p class="mb-3 text-[12px] font-semibold text-[#c4c1b9]">Pintasan keyboard</p>
        <div class="grid grid-cols-1 gap-x-8 gap-y-2 sm:grid-cols-2">
          <div
            v-for="[keys, desc] in shortcuts"
            :key="keys"
            class="flex items-center justify-between gap-3 text-[12px]"
          >
            <span class="text-[#a6a39c]">{{ desc }}</span>
            <span class="flex gap-1">
              <kbd
                v-for="k in keys.split(' ')"
                :key="k"
                class="inline-flex h-[18px] min-w-[18px] items-center justify-center rounded border border-[#262624] bg-[#1c1c1a] px-1 font-mono text-[10px] font-medium leading-none text-[#a6a39c]"
              >
                {{ k }}
              </kbd>
            </span>
          </div>
        </div>
        <p class="mt-4 rounded-[4px] bg-[#222220] px-3 py-2 text-[12px] text-[#e5e0d8]">
          Jika terjadi masalah saat ibadah, tekan <b>BLACKOUT</b> (atau <kbd class="font-mono">B</kbd>). Layar langsung hitam tanpa mengganggu jemaat.
        </p>
      </div>
    </div>
  </div>
</template>

<script setup>
import { X } from 'lucide-vue-next'

defineProps({
  open: { type: Boolean, default: false }
})

defineEmits(['close'])

const steps = [
  ['Pilih lagu', 'Klik lagu di Setlist. Preset video dan gaya liriknya langsung terpasang.'],
  ['Tayangkan lirik', 'Klik slide di tab Lirik, atau sambungkan ProPresenter agar otomatis.'],
  ['Ganti video', 'Pilih lapisan (L1, L2, L3), lalu klik klip di Media.']
]

const shortcuts = [
  ['SPACE', 'Tap tempo'],
  ['1 2 3', 'Pilih lapisan tujuan'],
  ['Q W E R', 'Efek Flash, Sweep, Flare, Cross'],
  ['B', 'Blackout'],
  ['H', 'Sembunyikan / tampilkan lirik'],
  ['P', 'Lirik statis (panic mode)'],
  ['Esc', 'Tutup panel / batal assign']
]
</script>
