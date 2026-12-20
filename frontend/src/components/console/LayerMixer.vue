<template>
  <section class="mixer shrink-0">
    <div class="section-head">
      <h3>
        <Layers />
        Lapisan video
      </h3>
      <small>
        Pilih tujuan dengan <kbd>1</kbd> <kbd>2</kbd> <kbd>3</kbd>
      </small>
    </div>

    <div>
      <!-- Urutan Z-order visual dari atas ke bawah: L3 -> L2 -> L1 -->
      <div
        v-for="id in layerOrder"
        :key="id"
        class="channel"
        :data-layer="id"
        :data-selected="target === id"
      >
        <button
          type="button"
          class="channel-name"
          :aria-pressed="target === id"
          :title="LAYER_META[id].hint"
          @click="$emit('select-target', id)"
        >
          <b>{{ LAYER_META[id].key }}</b>
          {{ LAYER_META[id].name }}
        </button>

        <div class="flex min-w-0 flex-1 items-center gap-3">
          <button
            type="button"
            class="channel-thumb"
            :title="`Pilih ${LAYER_META[id].key}`"
            @click="$emit('select-target', id)"
          >
            <MediaThumb
              v-if="id === 1"
              :src="clipThumb(activeVideo)"
              :video-src="activeVideo"
              :procedural="!activeVideo"
            />
            <MediaThumb
              v-else-if="layerClipUrl(id)"
              :src="clipThumb(layerClipUrl(id))"
              :video-src="layerClipUrl(id)"
            />
            <Film v-else :size="17" />

            <span
              v-if="id === 3 && layer3Video"
              :key="layer3TriggerId"
              class="absolute inset-x-0 bottom-0 h-0.5 origin-left"
              style="background: var(--l3); animation: oneshot 6s linear both"
            />
          </button>

          <div class="min-w-0 flex-1">
            <p
              class="truncate text-[12px]"
              :class="hasLabel(id) ? 'text-[#e5e0d8]' : 'text-[#8e8c86]'"
              :title="clipLabel(id)"
            >
              {{ clipLabel(id) }}
            </p>
            <div class="mt-1.5 flex items-center gap-2">
              <ConsoleSlider
                class="flex-1"
                :min="0"
                :max="100"
                :step="1"
                :model-value="Math.round(layerOpacity(id) * 100)"
                @update:model-value="(v) => $emit('opacity', id, v / 100)"
              />
              <span class="w-8 shrink-0 text-right font-mono text-[10px] tabular-nums text-[#8e8c86]">
                {{ Math.round(layerOpacity(id) * 100) }}%
              </span>
            </div>
          </div>
        </div>

        <div class="layer-tools">
          <label
            v-if="id === 1"
            class="flex h-8 items-center gap-1 rounded-[4px] border border-[#262624] bg-[#222220] px-2"
            title="Durasi transisi antar klip latar (ms)"
          >
            <span class="text-[10px] text-[#8e8c86]">Transisi</span>
            <input
              type="number"
              min="100"
              max="2000"
              step="100"
              :value="crossfadeMs"
              class="w-10 bg-transparent text-right font-mono text-[11px] tabular-nums text-[#e5e0d8] outline-none"
              @change="(e) => $emit('crossfade', Math.max(100, Math.min(2000, Number(e.target.value) || 800)))"
            />
            <span class="text-[10px] text-[#8e8c86]">ms</span>
          </label>

          <select
            v-else
            class="c-select w-full"
            :value="id === 2 ? layer2Blend : layer3Blend"
            :title="`Mode campur ${LAYER_META[id].key}`"
            @change="(e) => $emit('blend', id, e.target.value)"
          >
            <option v-for="bm in BLENDS" :key="bm.value" :value="bm.value">
              {{ bm.label }}
            </option>
          </select>

          <button
            v-if="id === 3"
            type="button"
            :disabled="!layer3Video"
            title="Putar ulang efek L3"
            class="grid h-8 w-8 place-items-center rounded-[4px] text-[#8e8c86] hover:bg-[#222220] hover:text-[#f2ede4] disabled:opacity-30"
            @click="$emit('retrigger')"
          >
            <RotateCw :size="14" />
          </button>

          <button
            type="button"
            :disabled="!layerClipUrl(id)"
            :title="id === 1 ? 'Kembalikan L1 ke Starlight' : `Kosongkan L${id}`"
            class="grid h-8 w-8 place-items-center rounded-[4px] text-[#8e8c86] hover:bg-[#222220] hover:text-[#f2ede4] disabled:opacity-30"
            @click="$emit('clear', id)"
          >
            <X :size="14" />
          </button>
        </div>
      </div>
    </div>
  </section>
</template>

<script setup>
import { Film, Layers, RotateCw, X } from 'lucide-vue-next'
import { BLENDS, LAYER_META } from '../../lib/consolePresets'
import ConsoleSlider from './ConsoleSlider.vue'
import MediaThumb from './MediaThumb.vue'

const props = defineProps({
  target: { type: Number, default: 1 },
  activeVideo: { type: String, default: '' },
  layer1Opacity: { type: Number, default: 1 },
  layer2Video: { type: String, default: '' },
  layer2Opacity: { type: Number, default: 0.75 },
  layer2Blend: { type: String, default: 'screen' },
  layer3Video: { type: String, default: '' },
  layer3Opacity: { type: Number, default: 1 },
  layer3Blend: { type: String, default: 'screen' },
  layer3TriggerId: { type: Number, default: 0 },
  crossfadeMs: { type: Number, default: 800 },
  mediaList: { type: Array, default: () => [] }
})

defineEmits(['select-target', 'opacity', 'blend', 'clear', 'crossfade', 'retrigger'])

const layerOrder = [3, 2, 1]

function layerClipUrl(id) {
  if (id === 1) return props.activeVideo
  if (id === 2) return props.layer2Video
  return props.layer3Video
}

function layerOpacity(id) {
  if (id === 1) return props.layer1Opacity
  if (id === 2) return props.layer2Opacity
  return props.layer3Opacity
}

function findMedia(url) {
  if (!url) return null
  return props.mediaList.find((m) => m.url === url) || null
}

function clipThumb(url) {
  const found = findMedia(url)
  return found?.thumbUrl || ''
}

function hasLabel(id) {
  if (id === 1) return true
  return Boolean(layerClipUrl(id))
}

function clipLabel(id) {
  const url = layerClipUrl(id)
  if (!url) {
    return id === 1 ? 'Procedural Starlight' : 'Belum ada klip'
  }
  const found = findMedia(url)
  if (found) return found.name
  try {
    return decodeURIComponent(url.split('/').pop() || 'Klip')
  } catch {
    return 'Klip'
  }
}
</script>
