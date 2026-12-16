<template>
  <div class="min-h-screen bg-base-300 text-base-content flex flex-col">
    <!-- Top Header Bar -->
    <header class="navbar bg-base-200 border-b border-base-100 px-4 gap-3">
      <div class="flex-1 flex items-center gap-3">
        <span class="font-serifRetro italic text-2xl tracking-wide text-amber-200">Lumina VJ</span>
        <span
          class="badge badge-sm gap-1.5"
          :class="connected ? 'badge-success' : 'badge-error'"
        >
          <span class="w-1.5 h-1.5 rounded-full bg-current" />
          {{ connected ? 'Synced' : 'Reconnecting...' }}
        </span>
        <span
          v-if="state.proPresenterConnected"
          class="badge badge-info badge-sm"
        >
          ProPresenter Live
        </span>
      </div>

      <div class="flex items-center gap-2 flex-wrap">
        <button
          class="btn btn-sm"
          :class="state.lyricReveal === 'static' ? 'btn-warning' : 'btn-outline'"
          @click="togglePanicStatic"
          title="Matikan animasi huruf jika butuh respon instan"
        >
          {{ state.lyricReveal === 'static' ? 'Static ON' : 'Panic: Static' }}
        </button>

        <button
          class="btn btn-sm"
          :class="!state.lyricVisible ? 'btn-secondary' : 'btn-outline'"
          @click="patchState({ lyricVisible: !state.lyricVisible })"
        >
          {{ state.lyricVisible ? 'Hide Lyrics' : 'Show Lyrics' }}
        </button>

        <button
          class="btn btn-sm"
          :class="state.blackout ? 'btn-error' : 'btn-outline btn-error'"
          @click="patchState({ blackout: !state.blackout })"
        >
          {{ state.blackout ? 'BLACKOUT ON' : 'Blackout' }}
        </button>

        <a
          href="/output"
          target="_blank"
          class="btn btn-sm btn-primary"
        >
          Open /output ↗
        </a>
      </div>
    </header>

    <!-- Main 3-Column VJ Workspace -->
    <main class="flex-1 grid grid-cols-1 lg:grid-cols-12 gap-4 p-4">
      <!-- LEFT COLUMN: BPM + FX Hits + Mask & Dimmer -->
      <section class="lg:col-span-3 flex flex-col gap-4">
        <!-- BPM Engine -->
        <div class="card bg-base-200 border border-base-100">
          <div class="card-body p-4 gap-3">
            <div class="flex items-center justify-between">
              <h2 class="text-xs font-bold uppercase tracking-wider opacity-70">BPM Engine</h2>
              <span class="text-xs font-mono opacity-60">
                Rate: {{ (state.targetBpm / Math.max(1, state.baseBpm)).toFixed(2) }}x
              </span>
            </div>

            <div class="grid grid-cols-2 gap-2">
              <label class="form-control">
                <span class="label-text text-xs opacity-70">Base Clip BPM</span>
                <input
                  type="number"
                  min="40"
                  max="240"
                  class="input input-sm input-bordered font-mono"
                  :value="state.baseBpm"
                  @change="patchState({ baseBpm: Number($event.target.value) || 100 })"
                />
              </label>

              <label class="form-control">
                <span class="label-text text-xs opacity-70">Song BPM</span>
                <input
                  type="number"
                  min="40"
                  max="240"
                  class="input input-sm input-bordered font-mono text-amber-300 font-bold"
                  :value="state.targetBpm"
                  @change="patchState({ targetBpm: Number($event.target.value) || 100 })"
                />
              </label>
            </div>

            <div class="grid grid-cols-4 gap-1">
              <button class="btn btn-xs" @click="nudgeBpm(-5)">-5</button>
              <button class="btn btn-xs" @click="nudgeBpm(-1)">-1</button>
              <button class="btn btn-xs" @click="nudgeBpm(1)">+1</button>
              <button class="btn btn-xs" @click="nudgeBpm(5)">+5</button>
            </div>

            <button
              class="btn btn-accent btn-sm w-full font-mono"
              @click="handleTapTempo"
            >
              TAP TEMPO [SPACE]
            </button>
          </div>
        </div>

        <!-- FX Hit Pads -->
        <div class="card bg-base-200 border border-base-100">
          <div class="card-body p-4 gap-3">
            <h2 class="text-xs font-bold uppercase tracking-wider opacity-70">
              One-Shot FX Hits
            </h2>
            <div class="grid grid-cols-2 gap-2">
              <button class="btn btn-sm btn-outline" @click="triggerFx('flash')">
                Flash <kbd class="kbd kbd-xs">Q</kbd>
              </button>
              <button class="btn btn-sm btn-outline" @click="triggerFx('sweep')">
                Sweep <kbd class="kbd kbd-xs">W</kbd>
              </button>
              <button class="btn btn-sm btn-outline" @click="triggerFx('burst')">
                Flare <kbd class="kbd kbd-xs">E</kbd>
              </button>
              <button class="btn btn-sm btn-outline" @click="triggerFx('cross')">
                Cross <kbd class="kbd kbd-xs">R</kbd>
              </button>
            </div>
          </div>
        </div>

        <!-- Mask & Master Dimmer -->
        <div class="card bg-base-200 border border-base-100">
          <div class="card-body p-4 gap-3">
            <h2 class="text-xs font-bold uppercase tracking-wider opacity-70">
              Shaping Mask & Output
            </h2>

            <div class="flex flex-wrap gap-1.5">
              <button
                v-for="m in maskOptions"
                :key="m.value"
                class="btn btn-xs"
                :class="state.maskStyle === m.value ? 'btn-primary' : 'btn-ghost bg-base-300'"
                @click="patchState({ maskStyle: m.value })"
              >
                {{ m.label }}
              </button>
            </div>

            <div>
              <div class="flex justify-between text-xs mb-1">
                <span>Mask Opacity</span>
                <span class="font-mono">{{ Math.round(state.maskOpacity * 100) }}%</span>
              </div>
              <input
                type="range"
                min="0"
                max="1"
                step="0.05"
                class="range range-xs range-primary"
                :value="state.maskOpacity"
                @input="patchState({ maskOpacity: Number($event.target.value) })"
              />
            </div>

            <div>
              <div class="flex justify-between text-xs mb-1">
                <span>BG Brightness (Dimmer)</span>
                <span class="font-mono">{{ Math.round(state.dimmer * 100) }}%</span>
              </div>
              <input
                type="range"
                min="0.1"
                max="1"
                step="0.05"
                class="range range-xs range-warning"
                :value="state.dimmer"
                @input="patchState({ dimmer: Number($event.target.value) })"
              />
            </div>

            <div>
              <div class="flex justify-between text-xs mb-1">
                <span>Crossfade Duration</span>
                <span class="font-mono">{{ state.crossfadeMs }} ms</span>
              </div>
              <input
                type="range"
                min="100"
                max="2000"
                step="100"
                class="range range-xs"
                :value="state.crossfadeMs"
                @input="patchState({ crossfadeMs: Number($event.target.value) })"
              />
            </div>
          </div>
        </div>
      </section>

      <!-- CENTER COLUMN: Media Bin -->
      <section class="lg:col-span-5 flex flex-col gap-4">
        <div class="card bg-base-200 border border-base-100 flex-1">
          <div class="card-body p-4 gap-3">
            <div class="flex items-center justify-between gap-2">
              <h2 class="text-xs font-bold uppercase tracking-wider opacity-70">
                Media Clips (./media) — {{ filteredMedia.length }} files
              </h2>
              <button class="btn btn-xs btn-ghost" @click="loadMedia">Refresh</button>
            </div>

            <!-- Category Chips -->
            <div class="flex flex-wrap gap-1.5">
              <button
                class="btn btn-xs"
                :class="selectedCategory === 'ALL' ? 'btn-primary' : 'btn-ghost bg-base-300'"
                @click="selectCategory('ALL')"
              >
                All
              </button>
              <button
                v-for="cat in categories"
                :key="cat"
                class="btn btn-xs"
                :class="selectedCategory === cat ? 'btn-primary' : 'btn-ghost bg-base-300'"
                @click="selectCategory(cat)"
              >
                {{ cat }}
              </button>
            </div>

            <!-- Clip Grid -->
            <div class="max-h-[65vh] overflow-y-auto pr-1">
              <div class="grid grid-cols-2 sm:grid-cols-3 gap-2 auto-rows-max items-start">
                <!-- Built-in Procedural Card -->
                <button
                  class="w-full rounded-lg border text-left transition overflow-hidden flex flex-col"
                  :class="
                    state.activeVideo === ''
                      ? 'border-amber-400 bg-amber-500/15'
                      : 'border-base-100 bg-base-300 hover:border-base-content/30'
                  "
                  @click="patchState({ activeVideo: '' })"
                >
                  <div
                    class="relative aspect-video w-full shrink-0 overflow-hidden flex items-start justify-between p-1.5"
                    style="background: radial-gradient(circle at 50% 45%, rgba(45, 70, 130, 0.9), #070b17 75%)"
                  >
                    <span class="badge badge-xs badge-accent">Built-in</span>
                  </div>
                  <div class="p-2 w-full min-w-0">
                    <div class="text-xs font-semibold truncate">Procedural Starlight</div>
                    <div class="text-[11px] opacity-60">Canvas • Zero RAM</div>
                  </div>
                </button>

                <!-- Local MP4 Clips -->
                <button
                  v-for="item in filteredMedia"
                  :key="item.filename"
                  class="w-full rounded-lg border text-left transition overflow-hidden flex flex-col"
                  :class="
                    state.activeVideo === item.url
                      ? 'border-amber-400 bg-amber-500/15'
                      : 'border-base-100 bg-base-300 hover:border-base-content/30'
                  "
                  @click="patchState({ activeVideo: item.url })"
                >
                  <div class="relative aspect-video w-full shrink-0 overflow-hidden bg-black/60">
                    <img
                      v-if="item.thumbUrl && !failedThumbs[item.filename]"
                      :src="item.thumbUrl"
                      :alt="item.name"
                      loading="lazy"
                      decoding="async"
                      class="absolute inset-0 h-full w-full object-cover"
                      @error="failedThumbs[item.filename] = true"
                    />
                    <div
                      class="absolute inset-x-0 top-0 p-1.5 flex items-center justify-between gap-1 bg-gradient-to-b from-black/70 to-transparent"
                    >
                      <span class="badge badge-xs badge-neutral">{{ item.category }}</span>
                      <span
                        v-if="item.heavyWarn"
                        class="badge badge-xs badge-warning"
                        title="File >180MB, sebaiknya kompres dengan scripts/compress-media.sh"
                      >
                        Heavy
                      </span>
                    </div>
                  </div>
                  <div class="p-2 w-full min-w-0">
                    <div class="text-xs font-semibold truncate" :title="item.name">
                      {{ item.name }}
                    </div>
                    <div class="text-[11px] opacity-60">{{ item.sizeMb }} MB</div>
                  </div>
                </button>
              </div>
            </div>

            <div
              v-if="mediaList.length === 0"
              class="alert text-xs bg-base-300 border border-base-100"
            >
              <span>
                Folder <code>./media</code> masih kosong. Salin klip MP4 1080p kamu ke folder
                <code>media/</code> lalu klik <b>Refresh</b>.
              </span>
            </div>
          </div>
        </div>
      </section>

      <!-- RIGHT COLUMN: Preview + Kinetic Lyrics + ProPresenter Bridge + Manual Slides -->
      <section class="lg:col-span-4 flex flex-col gap-4">
        <!-- Mini Live Preview -->
        <div class="card bg-base-200 border border-base-100 overflow-hidden">
          <div class="px-4 py-2 flex items-center justify-between border-b border-base-100">
            <span class="text-xs font-bold uppercase tracking-wider opacity-70">Live Output Monitor</span>
            <label class="label cursor-pointer gap-2 p-0">
              <span class="text-xs opacity-70">Preview</span>
              <input type="checkbox" class="toggle toggle-xs toggle-primary" v-model="showPreview" />
            </label>
          </div>
          <div v-if="showPreview" class="relative w-full aspect-video bg-black">
            <iframe
              src="/output"
              class="w-full h-full border-0 pointer-events-none"
              title="Output Preview"
            />
          </div>
        </div>

        <!-- Kinetic Lyrics Styling -->
        <div class="card bg-base-200 border border-base-100">
          <div class="card-body p-4 gap-3">
            <h2 class="text-xs font-bold uppercase tracking-wider opacity-70">
              Kinetic Lyrics Style
            </h2>

            <div class="grid grid-cols-3 gap-1.5">
              <button
                v-for="st in ['retro', 'mix', 'clean']"
                :key="st"
                class="btn btn-xs capitalize"
                :class="state.lyricStyle === st ? 'btn-primary' : 'btn-ghost bg-base-300'"
                @click="patchState({ lyricStyle: st })"
              >
                {{ st }}
              </button>
            </div>

            <div class="grid grid-cols-3 gap-1.5">
              <button
                v-for="rv in ['sequential', 'random', 'static']"
                :key="rv"
                class="btn btn-xs capitalize"
                :class="state.lyricReveal === rv ? 'btn-secondary' : 'btn-ghost bg-base-300'"
                @click="patchState({ lyricReveal: rv })"
              >
                {{ rv }}
              </button>
            </div>

            <div class="flex items-center justify-between">
              <span class="text-xs">Used / Worn Edge Texture</span>
              <input
                type="checkbox"
                class="toggle toggle-xs toggle-warning"
                :checked="state.lyricUsedEffect"
                @change="patchState({ lyricUsedEffect: $event.target.checked })"
              />
            </div>

            <div class="grid grid-cols-3 gap-1.5">
              <button
                v-for="jm in [
                  { v: 'fps', l: 'Choppy FPS' },
                  { v: 'bpm', l: 'BPM Sync' },
                  { v: 'off', l: 'Jitter Off' }
                ]"
                :key="jm.v"
                class="btn btn-xs"
                :class="state.lyricJitterMode === jm.v ? 'btn-accent' : 'btn-ghost bg-base-300'"
                @click="patchState({ lyricJitterMode: jm.v })"
              >
                {{ jm.l }}
              </button>
            </div>

            <div v-if="state.lyricJitterMode === 'fps'">
              <div class="flex justify-between text-xs mb-1">
                <span>Choppy Speed</span>
                <span class="font-mono">{{ state.lyricJitterFps }} FPS</span>
              </div>
              <input
                type="range"
                min="3"
                max="12"
                step="1"
                class="range range-xs"
                :value="state.lyricJitterFps"
                @input="patchState({ lyricJitterFps: Number($event.target.value) })"
              />
            </div>

            <div>
              <div class="flex justify-between text-xs mb-1">
                <span>Font Scale</span>
                <span class="font-mono">{{ Math.round(state.lyricScale * 100) }}%</span>
              </div>
              <input
                type="range"
                min="0.6"
                max="1.5"
                step="0.05"
                class="range range-xs"
                :value="state.lyricScale"
                @input="patchState({ lyricScale: Number($event.target.value) })"
              />
            </div>
          </div>
        </div>

        <!-- ProPresenter 7 Bridge -->
        <div class="card bg-base-200 border border-base-100">
          <div class="card-body p-4 gap-2.5">
            <h2 class="text-xs font-bold uppercase tracking-wider opacity-70">
              ProPresenter 7 Bridge
            </h2>

            <div class="grid grid-cols-3 gap-2">
              <input
                v-model="ppForm.host"
                type="text"
                placeholder="192.168.1.10"
                class="input input-xs input-bordered col-span-2 font-mono"
              />
              <input
                v-model.number="ppForm.port"
                type="number"
                placeholder="1025"
                class="input input-xs input-bordered font-mono"
              />
            </div>

            <div class="grid grid-cols-2 gap-2">
              <select v-model="ppForm.mode" class="select select-xs select-bordered">
                <option value="v7_http">v7.9+ HTTP API</option>
                <option value="v7_stagedisplay">v7.0–7.8 Stage WS</option>
              </select>
              <input
                v-if="ppForm.mode === 'v7_stagedisplay'"
                v-model="ppForm.password"
                type="password"
                placeholder="Stage Password"
                class="input input-xs input-bordered"
              />
              <button
                v-else
                class="btn btn-xs"
                :class="state.proPresenterConnected ? 'btn-error' : 'btn-primary'"
                @click="toggleProPresenter"
              >
                {{ state.proPresenterConnected ? 'Disconnect' : 'Connect' }}
              </button>
            </div>

            <div v-if="ppForm.mode === 'v7_http'" class="flex items-center gap-2">
              <button
                class="btn btn-xs btn-outline flex-1"
                :disabled="ppTestLoading"
                @click="testProPresenterConnection"
              >
                {{ ppTestLoading ? 'Testing...' : 'Test /version' }}
              </button>
              <span
                v-if="ppTestResult"
                class="text-[11px] truncate max-w-[160px]"
                :class="ppTestResult.ok ? 'text-success' : 'text-error'"
                :title="ppTestResult.message"
              >
                {{ ppTestResult.message }}
              </span>
            </div>

            <label
              v-if="ppForm.mode === 'v7_http'"
              class="flex items-center justify-between gap-2 cursor-pointer pt-0.5"
              title="Jika slide ProPresenter memiliki Notes, tampilkan Notes sebagai lirik di Lumina VJ tanpa mengubah output Stage/OBS"
            >
              <span class="text-xs">Slide Notes Override</span>
              <input
                type="checkbox"
                class="toggle toggle-xs toggle-accent"
                :checked="state.useSlideNotesOverride"
                @change="patchState({ useSlideNotesOverride: $event.target.checked })"
              />
            </label>

            <button
              v-if="ppForm.mode === 'v7_stagedisplay'"
              class="btn btn-xs w-full"
              :class="state.proPresenterConnected ? 'btn-error' : 'btn-primary'"
              @click="toggleProPresenter"
            >
              {{ state.proPresenterConnected ? 'Disconnect' : 'Connect Stage WS' }}
            </button>

            <p v-if="state.proPresenterError" class="text-[11px] text-error truncate">
              {{ state.proPresenterError }}
            </p>
          </div>
        </div>

        <!-- Manual Slide Tester / Standalone Mode -->
        <div class="card bg-base-200 border border-base-100">
          <div class="card-body p-4 gap-2.5">
            <div class="flex items-center justify-between">
              <h2 class="text-xs font-bold uppercase tracking-wider opacity-70">
                Quick Lyric Tester
              </h2>
              <button class="btn btn-xs btn-ghost" @click="patchState({ lyricText: '' })">
                Clear Text
              </button>
            </div>

            <div class="flex flex-col gap-1.5">
              <button
                v-for="(slide, idx) in sampleSlides"
                :key="idx"
                class="btn btn-xs justify-start font-normal truncate"
                :class="state.lyricText === slide ? 'btn-primary' : 'btn-ghost bg-base-300'"
                @click="patchState({ lyricText: slide, lyricVisible: true })"
              >
                {{ slide.replace(/\n/g, ' / ') }}
              </button>
            </div>

            <textarea
              v-model="customLyric"
              rows="2"
              class="textarea textarea-bordered textarea-xs font-mono"
              placeholder="Ketik lirik manual... gunakan *kata* untuk aksen di mode Mix"
            />
            <button
              class="btn btn-xs btn-outline w-full"
              @click="patchState({ lyricText: customLyric, lyricVisible: true })"
            >
              Send Custom Lyric
            </button>
          </div>
        </div>
      </section>
    </main>
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted, onUnmounted } from 'vue'
import { useVjSocket } from '../composables/useVjSocket'

const { connected, state, patchState, triggerFx } = useVjSocket()

const showPreview = ref(true)
const mediaList = ref([])
const failedThumbs = reactive({})
const selectedCategory = ref('ALL')
const customLyric = ref('Gita sorga bergema\nLahir *Raja* Mulia')

const ppForm = reactive({
  host: '127.0.0.1',
  port: 1025,
  mode: 'v7_http',
  password: ''
})
const ppTestLoading = ref(false)
const ppTestResult = ref(null)

const maskOptions = [
  { value: 'vertical-panels', label: 'Panels' },
  { value: 'arch', label: 'Arch' },
  { value: 'bars', label: 'Bars' },
  { value: 'circular', label: 'Circular' },
  { value: 'none', label: 'None' }
]

const sampleSlides = [
  'Malam *Kudus* sunyi senyap\nDunia terlelap',
  'A thousand generations\nfalling down in *Worship*',
  'You will always be\n*Holy* Forever',
  'Damai dan sejahtera\nTurun dalam *Dunia*'
]

const categories = computed(() => {
  const set = new Set(mediaList.value.map((m) => m.category))
  return Array.from(set).sort()
})

const filteredMedia = computed(() => {
  if (selectedCategory.value === 'ALL') return mediaList.value
  return mediaList.value.filter((m) => m.category === selectedCategory.value)
})

async function loadMedia() {
  try {
    const res = await fetch('/api/media')
    if (res.ok) {
      for (const key of Object.keys(failedThumbs)) {
        delete failedThumbs[key]
      }
      mediaList.value = await res.json()
    }
  } catch (err) {
    console.error('Failed to scan media', err)
  }
}

function selectCategory(cat) {
  for (const key of Object.keys(failedThumbs)) {
    delete failedThumbs[key]
  }
  selectedCategory.value = cat
}

function nudgeBpm(delta) {
  const next = Math.max(40, Math.min(240, Math.round(state.targetBpm + delta)))
  patchState({ targetBpm: next })
}

// Tap Tempo Logic (rata-rata 4 ketukan terakhir)
let tapTimes = []
function handleTapTempo() {
  const now = performance.now()
  if (tapTimes.length > 0 && now - tapTimes[tapTimes.length - 1] > 2000) {
    tapTimes = []
  }
  tapTimes.push(now)
  if (tapTimes.length > 5) tapTimes.shift()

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

function togglePanicStatic() {
  patchState({
    lyricReveal: state.lyricReveal === 'static' ? 'sequential' : 'static',
    lyricJitterMode: state.lyricReveal === 'static' ? 'fps' : 'off'
  })
}

async function loadProPresenterConfig() {
  try {
    const res = await fetch('/api/propresenter/config')
    if (res.ok) {
      const cfg = await res.json()
      if (cfg.host) ppForm.host = cfg.host
      if (cfg.port) ppForm.port = cfg.port
      if (cfg.mode) ppForm.mode = cfg.mode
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
      ppTestResult.value = { ok: true, message: `OK (${label})` }
    } else {
      ppTestResult.value = {
        ok: false,
        message: data.error || data.message || `HTTP ${res.status} (restart Go backend?)`
      }
    }
  } catch (err) {
    ppTestResult.value = { ok: false, message: err?.message || 'Network error' }
  } finally {
    ppTestLoading.value = false
  }
}

async function toggleProPresenter() {
  if (state.proPresenterConnected) {
    await fetch('/api/propresenter/disconnect', { method: 'POST' })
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
}

// Keyboard Shortcuts (nonaktif otomatis saat fokus di input/textarea)
function onKeyDown(e) {
  const tag = document.activeElement?.tagName
  if (tag === 'INPUT' || tag === 'TEXTAREA' || tag === 'SELECT') return

  if (e.code === 'Space') {
    e.preventDefault()
    handleTapTempo()
  } else if (e.key.toLowerCase() === 'q') {
    triggerFx('flash')
  } else if (e.key.toLowerCase() === 'w') {
    triggerFx('sweep')
  } else if (e.key.toLowerCase() === 'e') {
    triggerFx('burst')
  } else if (e.key.toLowerCase() === 'r') {
    triggerFx('cross')
  }
}

onMounted(() => {
  loadMedia()
  loadProPresenterConfig()
  window.addEventListener('keydown', onKeyDown)
})

onUnmounted(() => {
  window.removeEventListener('keydown', onKeyDown)
})
</script>
