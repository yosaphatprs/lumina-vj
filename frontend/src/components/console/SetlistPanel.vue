<template>
  <aside class="setlist flex min-h-0 flex-col">
    <div class="flex min-h-0 flex-1 flex-col">
      <!-- Tabs -->
      <div class="c-tabs">
        <button
          type="button"
          :aria-pressed="tab === 'setlist'"
          @click="tab = 'setlist'"
        >
          <ListMusic :size="15" />
          Setlist
        </button>
        <button
          type="button"
          :aria-pressed="tab === 'presets'"
          @click="tab = 'presets'"
        >
          <Layers :size="15" />
          Preset
        </button>
      </div>

      <!-- SETLIST TAB -->
      <template v-if="tab === 'setlist'">
        <div class="service">
          <div class="min-w-0">
            <h2 class="truncate font-semibold text-[#f2ede4]">{{ serviceTitle }}</h2>
            <small>{{ songs.length }} lagu tersimpan</small>
          </div>

          <div class="flex shrink-0 items-center gap-0.5">
            <input
              ref="fileInput"
              type="file"
              accept="application/json"
              class="hidden"
              @change="handleImport"
            />
            <button
              type="button"
              title="Impor setlist (JSON)"
              class="grid h-7 w-7 place-items-center rounded-[4px] text-[#8e8c86] hover:bg-[#222220] hover:text-[#f2ede4]"
              @click="fileInput?.click()"
            >
              <Upload :size="14" />
            </button>
            <button
              type="button"
              title="Ekspor setlist (JSON)"
              class="grid h-7 w-7 place-items-center rounded-[4px] text-[#8e8c86] hover:bg-[#222220] hover:text-[#f2ede4]"
              @click="$emit('export')"
            >
              <Download :size="14" />
            </button>
            <button
              type="button"
              class="ml-1 flex h-7 items-center gap-1 rounded-[4px] border border-[#2e2e2b] bg-[#1c1c1a] px-2 text-[11px] font-medium text-[#e5e0d8] hover:bg-[#222220]"
              @click="adding = !adding"
            >
              <Plus :size="13" /> Lagu
            </button>
          </div>
        </div>

        <div v-if="adding" class="mx-3 mb-2 rounded-[6px] border border-[#262624] bg-[#222220] p-3">
          <input
            v-model="newTitle"
            type="text"
            placeholder="Judul lagu, mis. Bapa Engkau Sungguh Baik"
            class="h-8 w-full rounded-[4px] border border-[#262624] bg-[#191918] px-2.5 text-[12px] text-[#f2ede4] outline-none placeholder:text-[#66645e]"
            @keydown.enter="submitSong"
          />
          <div class="mt-2 flex items-center gap-2">
            <select
              v-model="newPreset"
              class="c-select min-w-0 flex-1"
            >
              <option v-for="pr in presets" :key="pr.id" :value="pr.id">
                Preset: {{ pr.name }}
              </option>
            </select>
            <button
              type="button"
              :disabled="!newTitle.trim()"
              class="h-8 rounded-[4px] bg-[#f2ede4] px-3 text-[12px] font-semibold text-[#0a0a0a] disabled:opacity-40"
              @click="submitSong"
            >
              Tambah
            </button>
          </div>
        </div>

        <div class="scroll-thin min-h-0 flex-1 overflow-y-auto px-2 pb-2">
          <div
            v-if="songs.length === 0"
            class="flex h-full flex-col items-center justify-center px-6 py-10 text-center"
          >
            <div class="mb-3 grid h-10 w-10 place-items-center rounded-full bg-[#1c1c1a] text-[#8e8c86]">
              <ListMusic :size="18" />
            </div>
            <p class="text-[13px] font-medium text-[#e5e0d8]">Setlist masih kosong</p>
            <p class="mt-1 text-[12px] leading-relaxed text-[#8e8c86]">
              Tambahkan lagu untuk ibadah ini. Setiap lagu bisa menyimpan preset dan klip sendiri.
            </p>
            <button
              type="button"
              class="mt-4 flex h-8 items-center gap-1.5 rounded-[4px] bg-[#f2ede4] px-3 text-[12px] font-semibold text-[#0a0a0a]"
              @click="adding = true"
            >
              <Plus :size="13" /> Tambah lagu pertama
            </button>
          </div>

          <ol v-else class="space-y-0.5">
            <li
              v-for="(s, i) in songs"
              :key="s.id"
              class="group relative"
            >
              <button
                type="button"
                class="song"
                :aria-current="s.id === activeSongId"
                @click="$emit('select-song', s.id)"
              >
                <span class="font-mono tabular-nums">{{ String(i + 1).padStart(2, '0') }}</span>
                <span class="min-w-0 flex-1">
                  <strong class="block truncate">{{ s.title }}</strong>
                  <small>
                    {{ presetName(s.presetId) }} <span>·</span> {{ s.cues.length }} klip
                  </small>
                </span>
                <AudioLines v-if="s.id === activeSongId" :size="17" aria-label="Aktif" />
              </button>
              <button
                v-if="s.id !== activeSongId"
                type="button"
                title="Hapus dari setlist"
                class="absolute right-2 top-1/2 grid h-7 w-7 -translate-y-1/2 place-items-center rounded-[4px] text-[#8e8c86] opacity-0 hover:bg-[#222220] hover:text-[#e5e0d8] group-hover:opacity-100"
                @click.stop="$emit('delete-song', s.id)"
              >
                <Trash2 :size="13" />
              </button>
            </li>
          </ol>
        </div>

        <!-- Per-song cue strip -->
        <div v-if="activeSong" class="cues">
          <div class="section-head">
            <h3>
              <Clapperboard />
              Klip lagu
            </h3>
            <button
              type="button"
              class="flex h-7 items-center gap-1 rounded-[4px] px-2 text-[11px] font-medium transition-colors"
              :class="
                assignMode
                  ? 'border border-[#965328] bg-[#2c1e14] text-[#ff923e]'
                  : 'bg-[#1c1c1a] text-[#c4c1b9] hover:bg-[#222220]'
              "
              @click="$emit('toggle-assign')"
            >
              <X v-if="assignMode" :size="12" />
              <Plus v-else :size="12" />
              {{ assignMode ? 'Batal' : 'Tambah' }}
            </button>
          </div>

          <p
            v-if="activeSong.cues.length === 0"
            class="mx-3 mb-3 rounded-[4px] border border-dashed border-[#262624] px-3 py-3 text-center text-[11px] text-[#8e8c86]"
          >
            Belum ada klip. Klik <b>Tambah</b> lalu pilih klip di Media untuk Intro/Verse/Chorus.
          </p>

          <div v-else class="cue-grid scroll-thin">
            <div v-for="c in activeSong.cues" :key="c.id" class="group relative">
              <button
                type="button"
                class="cue"
                :aria-pressed="c.id === activeCueId"
                @click="$emit('fire-cue', c)"
              >
                <span class="absolute inset-px overflow-hidden rounded-[3px]">
                  <MediaThumb
                    :src="thumbForUrl(c.url)"
                    :procedural="!c.url"
                  />
                </span>
                <span class="cue-caption">
                  <span class="block truncate text-[11px] font-medium text-[#f2ede4]">
                    {{ c.label }}
                  </span>
                  <span class="cue-layer-tag font-mono text-[10px] font-semibold tabular-nums" :data-layer="c.layer">
                    L{{ c.layer }}
                  </span>
                </span>
              </button>
              <button
                type="button"
                title="Lepas klip"
                class="absolute right-1 top-1 hidden h-5 w-5 place-items-center rounded bg-black/70 text-[#e5e0d8] hover:text-white group-hover:grid"
                @click.stop="$emit('remove-cue', c.id)"
              >
                <X :size="11" />
              </button>
            </div>
          </div>
        </div>
      </template>

      <!-- PRESETS TAB -->
      <template v-else>
        <div class="px-4 pb-2 pt-3">
          <p class="text-[12px] leading-relaxed text-[#8e8c86]">
            Preset menyimpan video, bingkai, gaya lirik, font, dan kecepatan. Terapkan dengan satu klik.
          </p>
        </div>

        <div class="scroll-thin min-h-0 flex-1 space-y-1.5 overflow-y-auto px-3 pb-3">
          <div
            v-for="x in presets"
            :key="x.id"
            class="preset-card"
            :data-active="x.id === activePresetId"
          >
            <div class="flex items-center gap-2.5">
              <span class="h-8 w-14 shrink-0 overflow-hidden rounded-[4px] border border-[#262624]">
                <MediaThumb
                  :src="thumbForUrl(x.look.activeVideo)"
                  :procedural="!x.look.activeVideo"
                />
              </span>
              <div class="min-w-0 flex-1">
                <div class="flex items-center gap-1.5">
                  <span class="preset-name truncate text-[#f2ede4]">{{ x.name }}</span>
                  <Check v-if="x.id === activePresetId" :size="13" class="preset-check shrink-0" />
                </div>
                <p class="truncate text-[11px] text-[#8e8c86]">
                  {{ x.tag }}
                  <span v-if="activeSong?.presetId === x.id" class="text-[#c4c1b9]"> · dipakai lagu aktif</span>
                </p>
              </div>
            </div>

            <div class="mt-2 flex gap-1.5">
              <button
                type="button"
                class="secondary flex-1 font-medium disabled:opacity-50"
                :disabled="x.id === activePresetId && !presetDirty"
                @click="$emit('apply-preset', x.id)"
              >
                {{
                  x.id === activePresetId && !presetDirty
                    ? 'Sedang dipakai'
                    : x.id === activePresetId
                      ? 'Kembalikan'
                      : 'Terapkan'
                }}
              </button>
              <button
                v-if="activeSong && activeSong.presetId !== x.id"
                type="button"
                title="Jadikan preset default lagu aktif"
                class="secondary flex items-center gap-1 px-2"
                @click="$emit('bind-preset', x.id)"
              >
                <Link2 :size="12" /> Pasang
              </button>
            </div>
          </div>
        </div>

        <div class="preset-actions space-y-1.5 border-t border-[#262624] p-3">
          <div v-if="saving" class="flex gap-1.5">
            <input
              v-model="presetTitle"
              type="text"
              placeholder="Nama preset baru"
              class="h-8 min-w-0 flex-1 rounded-[4px] border border-[#262624] bg-[#191918] px-2.5 text-[12px] text-[#f2ede4] outline-none placeholder:text-[#66645e]"
              @keydown.enter="submitPreset"
              @keydown.esc="saving = false"
            />
            <button
              type="button"
              :disabled="!presetTitle.trim()"
              class="h-8 rounded-[4px] bg-[#f2ede4] px-3 text-[12px] font-semibold text-[#0a0a0a] disabled:opacity-40"
              @click="submitPreset"
            >
              Simpan
            </button>
          </div>
          <button
            v-else
            type="button"
            class="flex h-8 w-full items-center justify-center gap-1.5 rounded-[4px] bg-[#1c1c1a] text-[12px] font-medium text-[#e5e0d8] hover:bg-[#222220]"
            @click="saving = true"
          >
            <Save :size="13" /> Simpan tampilan sebagai preset
          </button>

          <button
            type="button"
            :disabled="!activeSong || !presetDirty"
            class="flex h-8 w-full items-center justify-center gap-1.5 rounded-[4px] text-[12px] font-medium text-[#8e8c86] hover:bg-[#222220] hover:text-[#e5e0d8] disabled:pointer-events-none disabled:opacity-40"
            @click="$emit('update-song-preset')"
          >
            <RefreshCw :size="13" /> Perbarui preset lagu
          </button>
        </div>
      </template>
    </div>

    <!-- Compact ProPresenter Bridge Card -->
    <button type="button" class="bridge shrink-0 text-left" @click="$emit('open-pp')">
      <div class="flex items-center justify-between gap-2">
        <span class="flex items-center gap-2 text-[#f2ede4]">
          <span class="status-dot" :data-connected="ppConnected" />
          ProPresenter 7
        </span>
        <span class="flex min-w-0 items-center gap-1 text-[11px] text-[#8e8c86]">
          <span class="truncate font-mono">{{ ppAddress }}</span>
          <ChevronRight :size="12" class="shrink-0" />
        </span>
      </div>

      <div v-if="ppConnected" class="bridge-text">
        <div class="min-w-0">
          <p class="uppercase tracking-wide">Sekarang</p>
          <p class="truncate text-[#e5e0d8]">
            {{ cleanLine(ppCurrent) || '—' }}
          </p>
        </div>
        <div class="min-w-0">
          <p class="uppercase tracking-wide">Berikutnya</p>
          <p class="truncate text-[#a6a39c]">
            {{ cleanLine(ppNext) || '—' }}
          </p>
        </div>
      </div>
      <p v-else class="mt-1.5 text-[11px] text-[#8e8c86]">
        Tidak terhubung. Klik untuk atur koneksi atau kirim lirik manual dari panel kanan.
      </p>
    </button>
  </aside>
</template>

<script setup>
import { computed, ref } from 'vue'
import {
  AudioLines,
  Check,
  ChevronRight,
  Clapperboard,
  Download,
  Layers,
  Link2,
  ListMusic,
  Plus,
  RefreshCw,
  Save,
  Trash2,
  Upload,
  X
} from 'lucide-vue-next'
import MediaThumb from './MediaThumb.vue'

const props = defineProps({
  serviceTitle: { type: String, default: 'Ibadah' },
  songs: { type: Array, default: () => [] },
  presets: { type: Array, default: () => [] },
  mediaList: { type: Array, default: () => [] },
  activeSongId: { type: String, default: null },
  activePresetId: { type: String, default: null },
  presetDirty: { type: Boolean, default: false },
  activeCueId: { type: String, default: null },
  assignMode: { type: Boolean, default: false },
  ppConnected: { type: Boolean, default: false },
  ppAddress: { type: String, default: '' },
  ppCurrent: { type: String, default: '' },
  ppNext: { type: String, default: '' }
})

const emit = defineEmits([
  'select-song',
  'add-song',
  'delete-song',
  'export',
  'import',
  'fire-cue',
  'remove-cue',
  'toggle-assign',
  'apply-preset',
  'save-preset',
  'update-song-preset',
  'bind-preset',
  'open-pp'
])

const tab = ref('presets')
const adding = ref(false)
const newTitle = ref('')
const newPreset = ref(props.presets[0]?.id || '')
const saving = ref(false)
const presetTitle = ref('')
const fileInput = ref(null)

const activeSong = computed(() => props.songs.find((s) => s.id === props.activeSongId) || null)

function presetName(id) {
  return props.presets.find((p) => p.id === id)?.name || 'Tanpa preset'
}

function thumbForUrl(url) {
  if (!url) return ''
  return props.mediaList.find((m) => m.url === url)?.thumbUrl || ''
}

function cleanLine(t) {
  return (t || '').replace(/\*/g, '').replace(/\n/g, ' ').trim()
}

function submitSong() {
  if (!newTitle.value.trim()) return
  emit('add-song', newTitle.value.trim(), newPreset.value || props.presets[0]?.id || '')
  newTitle.value = ''
  adding.value = false
}

function submitPreset() {
  if (!presetTitle.value.trim()) return
  emit('save-preset', presetTitle.value.trim())
  presetTitle.value = ''
  saving.value = false
}

function handleImport(e) {
  const file = e.target.files?.[0]
  if (file) emit('import', file)
  e.target.value = ''
}
</script>
