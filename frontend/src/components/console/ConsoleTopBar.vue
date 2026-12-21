<template>
  <header class="transport">
    <div class="brand">
      <svg width="24" height="24" viewBox="0 0 24 24" fill="none" aria-hidden="true">
        <rect width="24" height="24" rx="5" fill="currentColor" />
        <path
          d="M4 14h3l5-9M12 19l5-10h3"
          stroke="#0a0a0a"
          stroke-width="2.6"
          stroke-linecap="round"
          stroke-linejoin="round"
        />
      </svg>
      Lumina <span>VJ</span>
    </div>

    <div class="links">
      <span :title="connected ? 'WebSocket tersambung ke server Go' : 'Mencoba menyambung ulang...'">
        <i :data-connected="connected" />
        {{ connected ? 'Tersinkron' : 'Putus...' }}
      </span>
      <button
        type="button"
        :title="`ProPresenter 7 · ${ppAddress}`"
        @click="$emit('open-pp')"
      >
        <i :data-connected="ppConnected" />
        ProPresenter 7
        <ChevronDown :size="13" />
      </button>
    </div>

    <div class="track" :title="presetLabel || ''">
      <Music2 :size="15" />
      <div>
        <strong>{{ songLabel || 'Pilih lagu' }}</strong>
        <small>
          {{ presetLabel || 'Tanpa preset' }}{{ presetDirty ? ' • diubah' : '' }}
        </small>
      </div>
    </div>

    <div class="actions">
      <button
        type="button"
        class="transport-key"
        :aria-pressed="panic"
        title="Tampilkan lirik langsung tanpa animasi atau getaran. Video dan efek tetap berjalan. Pintasan: P"
        @click="$emit('toggle-panic')"
      >
        <Type :size="13" />
        {{ panic ? 'Lirik statis aktif' : 'Lirik statis' }}
      </button>

      <button
        type="button"
        class="transport-key"
        :aria-pressed="hideLyrics"
        title="Sembunyikan lirik dari layar, video tetap tayang. Pintasan: H"
        @click="$emit('toggle-hide-lyrics')"
      >
        <EyeOff v-if="hideLyrics" :size="13" />
        <Eye v-else :size="13" />
        {{ hideLyrics ? 'Tampilkan lirik' : 'Sembunyikan lirik' }}
      </button>

      <button
        type="button"
        class="transport-key blackout"
        :aria-pressed="blackout"
        title="Layar output menjadi hitam total. Pintasan: B"
        @click="$emit('toggle-blackout')"
      >
        <Power :size="13" />
        {{ blackout ? 'BATAL BLACKOUT' : 'BLACKOUT' }}
      </button>

      <div class="mx-1 h-6 w-px bg-[#1c1c1a]" />

      <button
        type="button"
        class="transport-key"
        :aria-pressed="monitor"
        title="Tampilkan monitor pratinjau. Mati secara default agar komputer tidak berat."
        @click="$emit('toggle-monitor')"
      >
        <Monitor v-if="monitor" :size="13" />
        <MonitorOff v-else :size="13" />
        Monitor
      </button>

      <a
        href="/output"
        target="_blank"
        class="transport-key inline-flex h-[30px] items-center gap-[7px] text-[11px]"
      >
        Buka Output
        <ExternalLink :size="13" />
      </a>

      <button
        type="button"
        title="Panduan & pintasan keyboard"
        class="grid h-8 w-8 place-items-center rounded-[4px] text-[#8e8c86] hover:bg-[#222220] hover:text-[#f2ede4]"
        @click="$emit('open-help')"
      >
        <CircleHelp :size="16" />
      </button>
    </div>
  </header>
</template>

<script setup>
import {
  ChevronDown,
  CircleHelp,
  ExternalLink,
  Eye,
  EyeOff,
  Monitor,
  MonitorOff,
  Music2,
  Power,
  Type
} from 'lucide-vue-next'

defineProps({
  connected: { type: Boolean, default: false },
  songLabel: { type: String, default: '' },
  presetLabel: { type: String, default: '' },
  presetDirty: { type: Boolean, default: false },
  ppConnected: { type: Boolean, default: false },
  ppAddress: { type: String, default: '' },
  panic: { type: Boolean, default: false },
  hideLyrics: { type: Boolean, default: false },
  blackout: { type: Boolean, default: false },
  monitor: { type: Boolean, default: false }
})

defineEmits([
  'toggle-panic',
  'toggle-hide-lyrics',
  'toggle-blackout',
  'toggle-monitor',
  'open-pp',
  'open-help'
])
</script>
