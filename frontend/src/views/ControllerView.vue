<template>
  <div class="console flex h-screen min-w-[1080px] flex-col overflow-hidden bg-[#0a0a0a] text-[#f2ede4]">
    <ConsoleTopBar
      :connected="connected"
      :song-label="activeSongLabel"
      :preset-label="activePreset?.name || ''"
      :preset-dirty="presetDirty"
      :pp-connected="state.proPresenterConnected"
      :pp-address="`${ppForm.host}:${ppForm.port}`"
      :panic="state.lyricReveal === 'static'"
      :hide-lyrics="!state.lyricVisible"
      :blackout="state.blackout"
      :monitor="monitor"
      @toggle-panic="togglePanicStatic"
      @toggle-hide-lyrics="patchState({ lyricVisible: !state.lyricVisible })"
      @toggle-blackout="patchState({ blackout: !state.blackout })"
      @toggle-monitor="monitor = !monitor"
      @open-pp="ppOpen = true"
      @open-help="helpOpen = true"
    />

    <div
      v-if="state.blackout"
      class="shrink-0 bg-[#dc2626] py-1 text-center text-[11px] font-semibold tracking-wide text-[#f2ede4]"
    >
      LAYAR OUTPUT SEDANG HITAM · tekan BLACKOUT atau B untuk kembali
    </div>

    <main class="desk min-h-0 flex-1">
      <SetlistPanel
        service-title="Setlist Ibadah"
        :songs="songs"
        :presets="presets"
        :media-list="mediaList"
        :active-song-id="activeSongId"
        :active-preset-id="activePresetId"
        :preset-dirty="presetDirty"
        :active-cue-id="activeCueId"
        :assign-mode="assignMode"
        :pp-connected="state.proPresenterConnected"
        :pp-address="`${ppForm.host}:${ppForm.port}`"
        :pp-current="state.lyricText"
        :pp-next="state.proPresenterNextText"
        @select-song="selectSong"
        @add-song="addSong"
        @delete-song="deleteSong"
        @export="exportSetlist"
        @import="importSetlist"
        @fire-cue="fireCue"
        @remove-cue="removeCue"
        @toggle-assign="assignMode = !assignMode"
        @apply-preset="(id) => applyPreset(id, false)"
        @save-preset="savePreset"
        @update-song-preset="updateSongPreset"
        @bind-preset="bindPresetToSong"
        @open-pp="ppOpen = true"
      />

      <div class="flex min-h-0 flex-col">
        <LayerMixer
          :target="activeLayer"
          :active-video="state.activeVideo"
          :layer1-opacity="state.layer1Opacity"
          :layer2-video="state.layer2Video"
          :layer2-opacity="state.layer2Opacity"
          :layer2-blend="state.layer2Blend"
          :layer3-video="state.layer3Video"
          :layer3-opacity="state.layer3Opacity"
          :layer3-blend="state.layer3Blend"
          :layer3-trigger-id="state.layer3TriggerId"
          :crossfade-ms="state.crossfadeMs"
          :media-list="mediaList"
          @select-target="(l) => (activeLayer = l)"
          @opacity="setLayerOpacity"
          @blend="setLayerBlend"
          @clear="clearLayer"
          @crossfade="(ms) => patchState({ crossfadeMs: ms })"
          @retrigger="retriggerLayer3"
        />

        <MediaBin
          :media-list="mediaList"
          :active-video="state.activeVideo"
          :layer2-video="state.layer2Video"
          :layer3-video="state.layer3Video"
          :target="activeLayer"
          :assign-song="assignMode && activeSong ? activeSong.title : ''"
          @pick="pickClip"
          @refresh="loadMedia"
          @cancel-assign="assignMode = false"
        />
      </div>

      <InspectorPanel
        :state="state"
        :preset-look="activePreset?.look || null"
        :media-list="mediaList"
        :font-families="fontFamilies"
        :slides="activeSong?.slides || []"
        :song-title="activeSong?.title || ''"
        :monitor="monitor"
        :tap-pulse="tapPulse"
        :active-fx="activeFx"
        :preview-fx="previewFx"
        @patch="patchState"
        @toggle-monitor="monitor = !monitor"
        @send-lyric="sendLyricSlide"
        @clear-lyric="clearLyric"
        @replay-lyric="replayLyricAnimation"
        @reload-fonts="reloadFonts"
        @tap="handleTapTempo"
        @nudge-bpm="nudgeBpm"
        @fx="fireFx"
      />
    </main>

    <ProPresenterDrawer
      :open="ppOpen"
      :form="ppForm"
      :connected="state.proPresenterConnected"
      :error-message="state.proPresenterError"
      :test-loading="ppTestLoading"
      :test-result="ppTestResult"
      :use-slide-notes-override="state.useSlideNotesOverride"
      :current="state.lyricText"
      :next-text="state.proPresenterNextText"
      @close="ppOpen = false"
      @update-form="(p) => Object.assign(ppForm, p)"
      @test="testProPresenterConnection"
      @toggle-connect="toggleProPresenter"
      @toggle-notes="(v) => patchState({ useSlideNotesOverride: v })"
    />

    <HelpDialog :open="helpOpen" @close="helpOpen = false" />

    <div
      v-if="toast"
      :key="toast.key"
      class="pointer-events-none fixed bottom-5 left-1/2 z-50 -translate-x-1/2"
    >
      <div
        class="rounded-[4px] border border-[#262624] bg-[#222220] px-4 py-2 text-[12px] font-medium text-[#f2ede4]"
        style="animation: toast-in 0.18s ease-out"
      >
        {{ toast.msg }}
      </div>
    </div>

    <span class="sr-only" aria-live="polite">
      Lapisan tujuan L{{ activeLayer }} {{ LAYER_META[activeLayer].name }}
    </span>
  </div>
</template>

<script setup>
import { computed, onMounted, onUnmounted, reactive, ref, watch } from 'vue'
import { useLocalFonts } from '../composables/useLocalFonts'
import { useVjSocket } from '../composables/useVjSocket'
import {
  DEFAULT_PRESETS,
  DEFAULT_SONGS,
  LAYER_META,
  SECTION_LABELS,
  cloneLook,
  extractLook,
  lookSignature,
  uid
} from '../lib/consolePresets'
import ConsoleTopBar from '../components/console/ConsoleTopBar.vue'
import HelpDialog from '../components/console/HelpDialog.vue'
import InspectorPanel from '../components/console/InspectorPanel.vue'
import LayerMixer from '../components/console/LayerMixer.vue'
import MediaBin from '../components/console/MediaBin.vue'
import ProPresenterDrawer from '../components/console/ProPresenterDrawer.vue'
import SetlistPanel from '../components/console/SetlistPanel.vue'

const PP_STORAGE_KEY = 'lumina_vj_pp_form'
const SONGS_STORAGE_KEY = 'lumina_vj_setlist_v1'
const PRESETS_STORAGE_KEY = 'lumina_vj_presets_v1'

const { connected, state, patchState, triggerFx } = useVjSocket()
const { fontFamilies, loadLocalFonts } = useLocalFonts()

function readStorage(key, fallback) {
  try {
    const raw = localStorage.getItem(key)
    if (!raw) return fallback
    const parsed = JSON.parse(raw)
    return parsed ?? fallback
  } catch {
    return fallback
  }
}

function loadSavedPpForm() {
  const parsed = readStorage(PP_STORAGE_KEY, null)
  if (!parsed || typeof parsed !== 'object') return null
  return {
    host: typeof parsed.host === 'string' && parsed.host.trim() ? parsed.host.trim() : '192.168.50.10',
    port: Number.isFinite(Number(parsed.port)) && Number(parsed.port) > 0 ? Number(parsed.port) : 1025,
    mode: parsed.mode === 'v7_stagedisplay' ? 'v7_stagedisplay' : 'v7_http'
  }
}

const savedPpForm = loadSavedPpForm()
const songs = ref(readStorage(SONGS_STORAGE_KEY, DEFAULT_SONGS))
const presets = ref(readStorage(PRESETS_STORAGE_KEY, DEFAULT_PRESETS))
const activeSongId = ref(songs.value[0]?.id || null)
const activePresetId = ref(presets.value[0]?.id || null)
const activeCueId = ref(null)
const assignMode = ref(false)
const activeLayer = ref(1)
const mediaList = ref([])
const monitor = ref(false)
const ppOpen = ref(false)
const helpOpen = ref(false)
const tapPulse = ref(0)
const activeFx = ref('')
const previewFx = ref(null)
const toast = ref(null)
let toastTimer = null
let fxClearTimer = null

const ppForm = reactive({
  host: savedPpForm?.host || '192.168.50.10',
  port: savedPpForm?.port || 1025,
  mode: savedPpForm?.mode || 'v7_http',
  password: ''
})
const ppTestLoading = ref(false)
const ppTestResult = ref(null)

watch(
  () => [ppForm.host, ppForm.port, ppForm.mode],
  ([host, port, mode]) => {
    try {
      localStorage.setItem(PP_STORAGE_KEY, JSON.stringify({ host, port, mode }))
    } catch {
      // Ignore storage errors
    }
  }
)

watch(
  songs,
  (val) => {
    try {
      localStorage.setItem(SONGS_STORAGE_KEY, JSON.stringify(val))
    } catch {
      // Ignore storage errors
    }
  },
  { deep: true }
)

watch(
  presets,
  (val) => {
    try {
      localStorage.setItem(PRESETS_STORAGE_KEY, JSON.stringify(val))
    } catch {
      // Ignore storage errors
    }
  },
  { deep: true }
)

const activeSong = computed(() => songs.value.find((s) => s.id === activeSongId.value) || null)
const activeSongIndex = computed(() => (activeSong.value ? songs.value.indexOf(activeSong.value) : -1))
const activeSongLabel = computed(() =>
  activeSong.value
    ? `${String(activeSongIndex.value + 1).padStart(2, '0')}. ${activeSong.value.title}`
    : ''
)
const activePreset = computed(() => presets.value.find((p) => p.id === activePresetId.value) || null)
const presetDirty = computed(() => {
  if (!activePreset.value) return false
  return lookSignature(extractLook(state)) !== lookSignature(activePreset.value.look)
})

function notify(msg) {
  toast.value = { msg, key: Date.now() }
  clearTimeout(toastTimer)
  toastTimer = setTimeout(() => {
    toast.value = null
  }, 2200)
}

async function loadMedia() {
  try {
    const res = await fetch('/api/media')
    if (res.ok) {
      mediaList.value = await res.json()
    }
  } catch (err) {
    console.error('Failed to scan media', err)
  }
}

async function reloadFonts() {
  await loadLocalFonts()
  notify('Daftar font lokal diperbarui')
}

function setLayerOpacity(layer, value) {
  if (layer === 1) patchState({ layer1Opacity: value })
  else if (layer === 2) patchState({ layer2Opacity: value })
  else if (layer === 3) patchState({ layer3Opacity: value })
}

function setLayerBlend(layer, value) {
  if (layer === 2) patchState({ layer2Blend: value })
  else if (layer === 3) patchState({ layer3Blend: value })
}

function clearLayer(layer) {
  if (layer === 1) patchState({ activeVideo: '' })
  else if (layer === 2) patchState({ layer2Video: '' })
  else if (layer === 3) patchState({ layer3Video: '' })
}

function retriggerLayer3() {
  if (!state.layer3Video) return
  patchState({ layer3TriggerId: (state.layer3TriggerId || 0) + 1 })
}

function pickClip(clip) {
  const url = clip?.url || ''
  if (assignMode.value && activeSong.value) {
    const used = new Set(activeSong.value.cues.map((c) => c.label))
    const label =
      SECTION_LABELS.find((l) => !used.has(l)) || `Cue ${activeSong.value.cues.length + 1}`
    const cue = { id: uid(), label, url, layer: activeLayer.value }
    songs.value = songs.value.map((s) =>
      s.id === activeSong.value.id ? { ...s, cues: [...s.cues, cue] } : s
    )
    assignMode.value = false
    notify(`Klip ditambahkan sebagai "${label}" (L${activeLayer.value})`)
    return
  }

  activeCueId.value = null
  if (activeLayer.value === 1) {
    patchState({ activeVideo: url })
  } else if (activeLayer.value === 2) {
    patchState({ layer2Video: url })
  } else {
    if (!url) {
      patchState({ layer3Video: '' })
    } else {
      patchState({
        layer3Video: url,
        layer3TriggerId: (state.layer3TriggerId || 0) + 1
      })
    }
  }
}

function fireCue(cue) {
  activeCueId.value = cue.id
  if (cue.layer === 1) {
    patchState({ activeVideo: cue.url })
  } else if (cue.layer === 2) {
    patchState({ layer2Video: cue.url })
  } else {
    patchState({
      layer3Video: cue.url,
      layer3TriggerId: (state.layer3TriggerId || 0) + 1
    })
  }
}

function removeCue(cueId) {
  if (!activeSong.value) return
  songs.value = songs.value.map((s) =>
    s.id === activeSong.value.id ? { ...s, cues: s.cues.filter((c) => c.id !== cueId) } : s
  )
  if (activeCueId.value === cueId) activeCueId.value = null
}

function applyPreset(id, quiet = false) {
  const pr = presets.value.find((x) => x.id === id)
  if (!pr) return
  activePresetId.value = id
  patchState({
    ...cloneLook(pr.look),
    lyricTriggerId: (state.lyricTriggerId || 0) + 1
  })
  if (!quiet) notify(`Preset "${pr.name}" diterapkan`)
}

function selectSong(id) {
  const s = songs.value.find((x) => x.id === id)
  if (!s) return
  activeSongId.value = id
  assignMode.value = false
  activeCueId.value = null
  if (s.presetId) applyPreset(s.presetId, true)
  if (s.slides?.length && !state.proPresenterConnected) {
    sendLyricSlide(s.slides[0])
  }
  notify(`${s.title} aktif`)
}

function addSong(title, presetId) {
  const s = { id: uid(), title, presetId, cues: [], slides: [] }
  songs.value = [...songs.value, s]
  notify(`"${title}" ditambahkan`)
}

function deleteSong(id) {
  songs.value = songs.value.filter((s) => s.id !== id)
  if (activeSongId.value === id) activeSongId.value = null
}

function savePreset(name) {
  const look = extractLook(state)
  const fontLabel = look.lyricMainFont || 'System'
  const pr = {
    id: uid(),
    name,
    tag: `${fontLabel} · ${look.lyricAnimation} ${look.lyricAnimSpeed.toFixed(2)}x`,
    look
  }
  presets.value = [...presets.value, pr]
  activePresetId.value = pr.id
  notify(`Preset "${name}" disimpan`)
}

function updateSongPreset() {
  if (!activeSong.value?.presetId) return
  const look = extractLook(state)
  presets.value = presets.value.map((p) =>
    p.id === activeSong.value.presetId ? { ...p, look } : p
  )
  activePresetId.value = activeSong.value.presetId
  notify('Preset lagu diperbarui')
}

function bindPresetToSong(presetId) {
  if (!activeSong.value) return
  songs.value = songs.value.map((s) =>
    s.id === activeSong.value.id ? { ...s, presetId } : s
  )
  notify('Preset dipasang ke lagu aktif')
}

function exportSetlist() {
  const blob = new Blob([JSON.stringify({ songs: songs.value, presets: presets.value }, null, 2)], {
    type: 'application/json'
  })
  const a = document.createElement('a')
  a.href = URL.createObjectURL(blob)
  a.download = 'lumina-setlist.json'
  a.click()
  URL.revokeObjectURL(a.href)
  notify('Setlist diekspor')
}

function importSetlist(file) {
  file
    .text()
    .then((text) => {
      const data = JSON.parse(text)
      if (!Array.isArray(data.songs)) throw new Error('invalid')
      songs.value = data.songs
      if (Array.isArray(data.presets) && data.presets.length > 0) {
        presets.value = data.presets
      }
      activeSongId.value = data.songs[0]?.id || null
      notify(`${data.songs.length} lagu diimpor`)
    })
    .catch(() => notify('File JSON setlist tidak valid'))
}

function sendLyricSlide(text) {
  patchState({
    lyricText: text,
    lyricVisible: true,
    lyricTriggerId: (state.lyricTriggerId || 0) + 1
  })
}

function clearLyric() {
  patchState({ lyricText: '' })
}

function replayLyricAnimation() {
  patchState({ lyricTriggerId: (state.lyricTriggerId || 0) + 1 })
}

function nudgeBpm(delta) {
  const next = Math.max(40, Math.min(240, Math.round(Number(state.targetBpm || 100) + delta)))
  patchState({ targetBpm: next })
}

let tapTimes = []
function handleTapTempo() {
  const now = performance.now()
  if (tapTimes.length > 0 && now - tapTimes[tapTimes.length - 1] > 2000) {
    tapTimes = []
  }
  tapTimes.push(now)
  if (tapTimes.length > 5) tapTimes.shift()
  tapPulse.value++

  if (tapTimes.length >= 2) {
    let total = 0
    for (let i = 1; i < tapTimes.length; i++) {
      total += tapTimes[i] - tapTimes[i - 1]
    }
    const avgMs = total / (tapTimes.length - 1)
    const bpm = Math.round(60000 / avgMs)
    if (bpm >= 40 && bpm <= 240) {
      patchState({ targetBpm: bpm })
    }
  }
}

function fireFx(effect) {
  triggerFx(effect)
  activeFx.value = effect
  previewFx.value = { type: effect, key: Date.now() }
  clearTimeout(fxClearTimer)
  fxClearTimer = setTimeout(() => {
    activeFx.value = ''
    previewFx.value = null
  }, 1350)
}

function togglePanicStatic() {
  const turningOn = state.lyricReveal !== 'static'
  patchState({
    lyricReveal: turningOn ? 'static' : 'sequential',
    lyricJitterMode: turningOn ? 'off' : 'fps'
  })
}

async function loadProPresenterConfig() {
  try {
    const res = await fetch('/api/propresenter/config')
    if (res.ok) {
      const cfg = await res.json()
      if (!savedPpForm || state.proPresenterConnected) {
        if (cfg.host) ppForm.host = cfg.host
        if (cfg.port) ppForm.port = cfg.port
        if (cfg.mode) ppForm.mode = cfg.mode
      }
    }
  } catch (err) {
    console.error('Failed to load ProPresenter config', err)
  }
}

async function testProPresenterConnection() {
  ppTestLoading.value = true
  ppTestResult.value = null
  try {
    const res = await fetch('/api/propresenter/test', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ host: ppForm.host, port: ppForm.port })
    })
    const data = await res.json().catch(() => ({}))
    if (res.ok && data.ok) {
      const v = data.version || {}
      const label = [v.host_description || v.name || 'ProPresenter', v.api_version ? `API ${v.api_version}` : '']
        .filter(Boolean)
        .join(' • ')
      ppTestResult.value = { ok: true, message: `Terhubung · ${label}` }
    } else {
      ppTestResult.value = {
        ok: false,
        message: data.error || data.message || `HTTP ${res.status}`
      }
    }
  } catch (err) {
    ppTestResult.value = { ok: false, message: err?.message || 'Gagal menghubungi server' }
  } finally {
    ppTestLoading.value = false
  }
}

async function toggleProPresenter() {
  if (state.proPresenterConnected) {
    await fetch('/api/propresenter/disconnect', { method: 'POST' })
    notify('ProPresenter diputus')
    return
  }
  await fetch('/api/propresenter/connect', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({
      ...ppForm,
      useSlideNotesOverride: state.useSlideNotesOverride
    })
  })
  notify(`Menghubungkan ke ${ppForm.host}:${ppForm.port}...`)
}

function onKeyDown(e) {
  const tag = document.activeElement?.tagName
  if (tag === 'INPUT' || tag === 'TEXTAREA' || tag === 'SELECT') return
  if (e.metaKey || e.ctrlKey || e.altKey) return

  const key = e.key.toLowerCase()
  if (e.code === 'Space') {
    e.preventDefault()
    handleTapTempo()
  } else if (key === '1') {
    activeLayer.value = 1
  } else if (key === '2') {
    activeLayer.value = 2
  } else if (key === '3') {
    activeLayer.value = 3
  } else if (key === 'q') {
    fireFx('flash')
  } else if (key === 'w') {
    fireFx('sweep')
  } else if (key === 'e') {
    fireFx('burst')
  } else if (key === 'r') {
    fireFx('cross')
  } else if (key === 'b') {
    patchState({ blackout: !state.blackout })
  } else if (key === 'h') {
    patchState({ lyricVisible: !state.lyricVisible })
  } else if (key === 'p') {
    togglePanicStatic()
  } else if (key === 'escape') {
    ppOpen.value = false
    helpOpen.value = false
    assignMode.value = false
  }
}

onMounted(() => {
  loadMedia()
  loadLocalFonts()
  loadProPresenterConfig()
  window.addEventListener('keydown', onKeyDown)
})

onUnmounted(() => {
  window.removeEventListener('keydown', onKeyDown)
  clearTimeout(toastTimer)
  clearTimeout(fxClearTimer)
})
</script>
