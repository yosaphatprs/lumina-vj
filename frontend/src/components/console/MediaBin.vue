<template>
  <section class="media flex min-h-0 flex-1 flex-col">
    <div class="section-head">
      <h3>
        <Images />
        Media <small>{{ mediaList.length }} klip</small>
      </h3>

      <div class="relative">
        <Search
          :size="13"
          class="pointer-events-none absolute left-2.5 top-1/2 -translate-y-1/2 text-[#8e8c86]"
        />
        <input
          v-model="query"
          type="text"
          placeholder="Cari klip..."
          class="h-8 w-40 rounded-[4px] border border-[#262624] bg-[#191918] pl-8 pr-7 text-[12px] text-[#f2ede4] outline-none placeholder:text-[#66645e]"
        />
        <button
          v-if="query"
          type="button"
          class="absolute right-1.5 top-1/2 grid h-5 w-5 -translate-y-1/2 place-items-center rounded text-[#8e8c86] hover:text-[#f2ede4]"
          @click="query = ''"
        >
          <X :size="12" />
        </button>
      </div>

      <button
        type="button"
        title="Pindai ulang folder ./media"
        class="grid h-8 w-8 place-items-center rounded-[4px] border border-[#262624] bg-[#191918] text-[#8e8c86] hover:text-[#f2ede4]"
        @click="onRefresh"
      >
        <RefreshCw :size="13" :class="refreshing ? 'animate-spin' : ''" />
      </button>
    </div>

    <div class="filters scroll-thin">
      <button
        type="button"
        :aria-pressed="selectedCat === 'ALL'"
        @click="selectedCat = 'ALL'"
      >
        Semua
      </button>
      <button
        v-for="cat in categories"
        :key="cat"
        type="button"
        :aria-pressed="selectedCat === cat"
        @click="selectedCat = cat"
      >
        {{ cat }}
      </button>

      <span class="destination" :data-layer="target">
        <ArrowRight :size="14" />
        {{ LAYER_META[target].key }} {{ LAYER_META[target].name }}
      </span>
    </div>

    <div
      v-if="assignSong"
      class="assign-banner mx-4 mb-2 flex items-center justify-between px-3 py-1.5 text-[12px] text-[#f2ede4]"
      :data-layer="target"
    >
      <span>Pilih klip untuk <b>{{ assignSong }}</b> ({{ LAYER_META[target].key }})</span>
      <button type="button" class="assign-cancel text-[11px] hover:underline" @click="$emit('cancel-assign')">
        Batal
      </button>
    </div>

    <div class="scroll-thin min-h-0 flex-1 overflow-y-auto px-4 pb-4">
      <div
        v-if="filteredClips.length === 0 && !showStarlight"
        class="flex h-full flex-col items-center justify-center py-12 text-center"
      >
        <div class="mb-3 grid h-10 w-10 place-items-center rounded-full bg-[#1c1c1a] text-[#8e8c86]">
          <FolderOpen :size="18" />
        </div>
        <p class="text-[13px] font-medium text-[#e5e0d8]">Tidak ada klip yang cocok</p>
        <p class="mt-1 max-w-[280px] text-[12px] text-[#8e8c86]">
          Coba kata kunci lain, atau salin file MP4 ke folder <code>./media</code> lalu tekan Refresh.
        </p>
        <button
          type="button"
          class="mt-4 h-8 rounded-[4px] bg-[#1c1c1a] px-3 text-[12px] text-[#e5e0d8] hover:bg-[#222220]"
          @click="resetFilters"
        >
          Reset filter
        </button>
      </div>

      <div v-else class="grid grid-cols-2 gap-x-2.5 gap-y-3 sm:grid-cols-3">
        <!-- Built-in Procedural Starlight -->
        <button
          v-if="showStarlight"
          type="button"
          class="group min-w-0 text-left"
          @click="$emit('pick', { url: '', name: 'Procedural Starlight', thumbUrl: '', procedural: true })"
        >
          <div
            class="media-thumb relative aspect-video overflow-hidden rounded-[4px] bg-black"
            :data-layer-accent="activeVideo === '' ? 1 : null"
          >
            <MediaThumb procedural img-class="transition-transform duration-300 group-hover:scale-[1.04]" />
            <span class="absolute left-1.5 top-1.5 rounded bg-black/65 px-1.5 py-px text-[9px] font-semibold text-[#e5e0d8]">
              BUILT-IN
            </span>
            <span
              v-if="activeVideo === ''"
              class="absolute bottom-1.5 right-1.5 flex gap-0.5"
            >
              <span class="layer-badge" data-layer="1">
                L1
              </span>
            </span>
            <span class="absolute inset-0 grid place-items-center bg-black/45 text-[11px] font-semibold text-[#f2ede4] opacity-0 transition-opacity group-hover:opacity-100">
              {{ assignSong ? '+ Tambah ke lagu' : `Tayangkan di ${LAYER_META[target].key}` }}
            </span>
          </div>
          <div class="mt-1.5 flex items-baseline justify-between gap-2 px-0.5">
            <span class="truncate text-[12px] text-[#e5e0d8]">Starlight</span>
            <span class="shrink-0 font-mono text-[10px] text-[#8e8c86]">Canvas</span>
          </div>
        </button>

        <!-- Local MP4 Clips -->
        <button
          v-for="clip in filteredClips"
          :key="clip.filename"
          type="button"
          class="group min-w-0 text-left"
          @click="$emit('pick', clip)"
        >
          <div
            class="media-thumb relative aspect-video overflow-hidden rounded-[4px] bg-black"
            :data-layer-accent="primaryLayerFor(clip.url)"
          >
            <MediaThumb
              :src="clip.thumbUrl"
              :alt="clip.name"
              img-class="transition-transform duration-300 group-hover:scale-[1.04]"
            />
            <span class="absolute left-1.5 top-1.5 rounded bg-black/65 px-1.5 py-px text-[9px] font-semibold text-[#e5e0d8]">
              {{ clip.category }}
            </span>
            <span
              v-if="clip.heavyWarn"
              class="absolute right-1.5 top-1.5 flex items-center gap-1 rounded bg-[#1c1c1a]/90 px-1.5 py-px text-[9px] font-semibold text-[#ff923e]"
              title="File >180 MB, sebaiknya kompres agar ringan"
            >
              <AlertTriangle :size="9" /> Berat
            </span>
            <span
              v-if="layersFor(clip.url).length > 0"
              class="absolute bottom-1.5 right-1.5 flex gap-0.5"
            >
              <span
                v-for="l in layersFor(clip.url)"
                :key="l.id"
                class="layer-badge"
                :data-layer="l.id"
              >
                {{ l.label }}
              </span>
            </span>
            <span class="absolute inset-0 grid place-items-center bg-black/45 text-[11px] font-semibold text-[#f2ede4] opacity-0 transition-opacity group-hover:opacity-100">
              {{ assignSong ? '+ Tambah ke lagu' : `Tayangkan di ${LAYER_META[target].key}` }}
            </span>
          </div>
          <div class="mt-1.5 flex items-baseline justify-between gap-2 px-0.5">
            <span class="truncate text-[12px] text-[#e5e0d8]" :title="clip.name">
              {{ clip.name }}
            </span>
            <span class="shrink-0 font-mono text-[10px] text-[#8e8c86]">
              {{ clip.sizeMb }} MB
            </span>
          </div>
        </button>
      </div>

      <div
        v-if="mediaList.length === 0"
        class="mt-3 rounded-[4px] border border-[#262624] bg-[#191918] px-3 py-2.5 text-[12px] text-[#a6a39c]"
      >
        Folder <code class="font-mono text-[#e5e0d8]">./media</code> masih kosong. Salin klip MP4 1080p ke folder
        <code class="font-mono text-[#e5e0d8]">media/</code> lalu klik <b>Refresh</b>.
      </div>
    </div>
  </section>
</template>

<script setup>
import { computed, ref } from 'vue'
import { AlertTriangle, ArrowRight, FolderOpen, Images, RefreshCw, Search, X } from 'lucide-vue-next'
import { LAYER_META } from '../../lib/consolePresets'
import MediaThumb from './MediaThumb.vue'

const props = defineProps({
  mediaList: { type: Array, default: () => [] },
  activeVideo: { type: String, default: '' },
  layer2Video: { type: String, default: '' },
  layer3Video: { type: String, default: '' },
  target: { type: Number, default: 1 },
  assignSong: { type: String, default: '' }
})

const emit = defineEmits(['pick', 'refresh', 'cancel-assign'])

const query = ref('')
const selectedCat = ref('ALL')
const refreshing = ref(false)

const categories = computed(() => {
  const set = new Set(props.mediaList.map((m) => m.category))
  return Array.from(set).sort()
})

const showStarlight = computed(() => {
  if (selectedCat.value !== 'ALL') return false
  if (!query.value.trim()) return true
  return 'starlight procedural canvas'.includes(query.value.toLowerCase())
})

const filteredClips = computed(() => {
  const q = query.value.trim().toLowerCase()
  return props.mediaList.filter((m) => {
    const matchCat = selectedCat.value === 'ALL' || m.category === selectedCat.value
    const matchQ = !q || m.name.toLowerCase().includes(q) || m.filename.toLowerCase().includes(q)
    return matchCat && matchQ
  })
})

function layersFor(url) {
  const res = []
  if (props.activeVideo === url) res.push({ id: 1, label: 'L1' })
  if (props.layer2Video === url) res.push({ id: 2, label: 'L2' })
  if (props.layer3Video === url) res.push({ id: 3, label: 'L3' })
  return res
}

function primaryLayerFor(url) {
  const active = layersFor(url)
  if (active.length === 0) return null
  if (active.some((l) => l.id === props.target)) return props.target
  return active[active.length - 1].id
}

function resetFilters() {
  query.value = ''
  selectedCat.value = 'ALL'
}

function onRefresh() {
  refreshing.value = true
  emit('refresh')
  setTimeout(() => {
    refreshing.value = false
  }, 600)
}
</script>
