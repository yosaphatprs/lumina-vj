<template>
  <div
    class="fixed inset-0 z-40"
    :class="open ? '' : 'pointer-events-none'"
    :aria-hidden="!open"
  >
    <div
      class="absolute inset-0 bg-black/55 transition-opacity"
      :class="open ? 'opacity-100' : 'opacity-0'"
      @click="$emit('close')"
    />

    <div
      role="dialog"
      aria-label="Koneksi ProPresenter"
      class="absolute bottom-3 left-3 top-[64px] flex w-[380px] max-w-[calc(100vw-24px)] flex-col rounded-[6px] border border-[#262624] bg-[#121211] transition-all duration-200"
      :class="open ? 'translate-x-0 opacity-100' : '-translate-x-4 opacity-0'"
    >
      <div class="flex items-start justify-between border-b border-[#262624] px-5 py-4">
        <div>
          <h2 class="text-[14px] font-semibold text-[#f2ede4]">Koneksi ProPresenter 7</h2>
          <p class="mt-0.5 text-[12px] text-[#8e8c86]">
            Lirik dari ProPresenter otomatis tayang di Lumina.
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

      <div class="scroll-thin flex-1 space-y-4 overflow-y-auto px-5 py-4">
        <div class="grid grid-cols-[1fr_92px] gap-2">
          <div>
            <div class="mb-1.5 text-[12px] text-[#c4c1b9]">Alamat komputer (IP)</div>
            <input
              :value="form.host"
              type="text"
              placeholder="192.168.50.10"
              class="h-9 w-full rounded-[4px] border border-[#262624] bg-[#191918] px-3 font-mono text-[12px] text-[#f2ede4] outline-none"
              @input="$emit('update-form', { host: $event.target.value })"
            />
          </div>
          <div>
            <div class="mb-1.5 text-[12px] text-[#c4c1b9]">Port</div>
            <input
              :value="form.port"
              type="number"
              class="h-9 w-full rounded-[4px] border border-[#262624] bg-[#191918] px-3 font-mono text-[12px] text-[#f2ede4] outline-none"
              @input="$emit('update-form', { port: Number($event.target.value) || 1025 })"
            />
          </div>
        </div>
        <p class="-mt-2 text-[11px] text-[#8e8c86]">
          Lihat di ProPresenter: Settings → Network → Enable Network.
        </p>

        <div>
          <div class="mb-1.5 text-[12px] text-[#c4c1b9]">Versi ProPresenter</div>
          <div class="flex gap-0.5 rounded-[4px] border border-[#262624] bg-black/20 p-0.5">
            <button
              type="button"
              class="h-8 flex-1 rounded-[4px] px-2 text-[12px] font-medium transition-colors"
              :class="form.mode === 'v7_http' ? 'bg-[var(--choice)] text-[#0a0a0a]' : 'text-[#8e8c86] hover:text-[#e5e0d8]'"
              @click="$emit('update-form', { mode: 'v7_http' })"
            >
              v7.9 ke atas
            </button>
            <button
              type="button"
              class="h-8 flex-1 rounded-[4px] px-2 text-[12px] font-medium transition-colors"
              :class="form.mode === 'v7_stagedisplay' ? 'bg-[var(--choice)] text-[#0a0a0a]' : 'text-[#8e8c86] hover:text-[#e5e0d8]'"
              @click="$emit('update-form', { mode: 'v7_stagedisplay' })"
            >
              v7.0 – 7.8
            </button>
          </div>
        </div>

        <div v-if="form.mode === 'v7_stagedisplay'">
          <div class="mb-1.5 text-[12px] text-[#c4c1b9]">Stage Display Password</div>
          <input
            :value="form.password"
            type="password"
            placeholder="Kosongkan jika tanpa password"
            class="h-9 w-full rounded-[4px] border border-[#262624] bg-[#191918] px-3 text-[12px] text-[#f2ede4] outline-none"
            @input="$emit('update-form', { password: $event.target.value })"
          />
        </div>

        <div class="flex flex-wrap items-center gap-2">
          <button
            type="button"
            class="flex h-9 items-center gap-1.5 rounded-[4px] border border-[#2e2e2b] bg-[#1c1c1a] px-3 text-[12px] font-medium text-[#e5e0d8] hover:bg-[#222220] disabled:opacity-50"
            :disabled="testLoading"
            @click="$emit('test')"
          >
            <Loader2 v-if="testLoading" :size="13" class="animate-spin" />
            Tes koneksi
          </button>

          <button
            type="button"
            class="flex h-9 items-center gap-1.5 rounded-[4px] px-3 text-[12px] font-semibold"
            :class="connected ? 'bg-[#dc2626] text-[#f2ede4]' : 'bg-[#f2ede4] text-[#0a0a0a] hover:bg-[#e5e0d8]'"
            @click="$emit('toggle-connect')"
          >
            {{ connected ? 'Putuskan' : 'Sambungkan' }}
          </button>
        </div>

        <div v-if="testResult" class="flex items-start gap-1.5 text-[12px]" :class="testResult.ok ? 'text-[#22c55e]' : 'text-[#ef4444]'">
          <CheckCircle2 v-if="testResult.ok" :size="14" class="mt-0.5 shrink-0" />
          <XCircle v-else :size="14" class="mt-0.5 shrink-0" />
          <span>{{ testResult.message }}</span>
        </div>

        <div v-else-if="errorMessage" class="flex items-start gap-1.5 text-[12px] text-[#ef4444]">
          <XCircle :size="14" class="mt-0.5 shrink-0" />
          <span>{{ errorMessage }}</span>
        </div>

        <div v-else-if="connected" class="flex items-center gap-1.5 text-[12px] text-[#22c55e]">
          <CheckCircle2 :size="14" />
          <span>Sedang terhubung live</span>
        </div>

        <div class="rounded-[6px] border border-[#262624] bg-[#191918] px-3 py-1.5">
          <ConsoleToggle
            :model-value="useSlideNotesOverride"
            label="Pakai catatan slide"
            hint="Prioritaskan Slide Notes agar markup *kata* tidak bocor ke OBS."
            @update:model-value="(v) => $emit('toggle-notes', v)"
          />
        </div>

        <div>
          <p class="mb-2 text-[12px] text-[#c4c1b9]">Pratinjau slide aktif</p>
          <div class="space-y-1.5">
            <div class="rounded-[4px] border border-[#454540] bg-[#222220] p-3">
              <p class="mb-1 text-[10px] tracking-wide text-[#ff923e]">SLIDE SEKARANG</p>
              <p class="whitespace-pre-line text-[13px] leading-snug text-[#f2ede4]">
                {{ clean(current) || '—' }}
              </p>
            </div>
            <div class="rounded-[4px] border border-[#262624] bg-[#191918] p-3">
              <p class="mb-1 text-[10px] tracking-wide text-[#8e8c86]">BERIKUTNYA</p>
              <p class="whitespace-pre-line text-[13px] leading-snug text-[#a6a39c]">
                {{ clean(nextText) || '—' }}
              </p>
            </div>
          </div>
        </div>
      </div>

      <div class="flex items-center justify-between border-t border-[#262624] px-5 py-3">
        <span class="text-[11px] text-[#8e8c86]">Alamat tersimpan otomatis di browser ini</span>
        <button
          v-if="connected"
          type="button"
          class="text-[12px] text-[#e5e0d8] hover:underline"
          @click="$emit('toggle-connect')"
        >
          Putuskan
        </button>
      </div>
    </div>
  </div>
</template>

<script setup>
import { CheckCircle2, Loader2, X, XCircle } from 'lucide-vue-next'
import ConsoleToggle from './ConsoleToggle.vue'

defineProps({
  open: { type: Boolean, default: false },
  form: { type: Object, required: true },
  connected: { type: Boolean, default: false },
  errorMessage: { type: String, default: '' },
  testLoading: { type: Boolean, default: false },
  testResult: { type: Object, default: null },
  useSlideNotesOverride: { type: Boolean, default: true },
  current: { type: String, default: '' },
  nextText: { type: String, default: '' }
})

defineEmits(['close', 'update-form', 'test', 'toggle-connect', 'toggle-notes'])

function clean(t) {
  return (t || '').replace(/\*/g, '').trim()
}
</script>
