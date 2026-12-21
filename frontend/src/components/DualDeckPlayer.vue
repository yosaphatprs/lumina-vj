<template>
  <div class="absolute inset-0 overflow-hidden bg-black">
    <!-- L1 BASE LAYER: Built-in Procedural Starlight BG + Dual-Deck Video Crossfade -->
    <div
      class="absolute inset-0 transition-opacity duration-150"
      :style="{ opacity: clamp01(layer1Opacity) }"
    >
      <canvas
        v-show="!hasVideo"
        ref="ambientCanvas"
        class="absolute inset-0 h-full w-full object-cover"
        width="1280"
        height="720"
      />

      <video
        ref="deckA"
        class="absolute inset-0 h-full w-full object-cover transition-opacity ease-linear"
        :style="{
          opacity: activeDeck === 'A' && hasVideo ? 1 : 0,
          transitionDuration: `${crossfadeMs}ms`
        }"
        muted
        loop
        playsinline
        preload="auto"
      />

      <video
        ref="deckB"
        class="absolute inset-0 h-full w-full object-cover transition-opacity ease-linear"
        :style="{
          opacity: activeDeck === 'B' && hasVideo ? 1 : 0,
          transitionDuration: `${crossfadeMs}ms`
        }"
        muted
        loop
        playsinline
        preload="auto"
      />
    </div>

    <!-- L2 OVERLAY LAYER: Loop video dengan CSS mix-blend-mode -->
    <video
      ref="layer2Deck"
      class="pointer-events-none absolute inset-0 h-full w-full object-cover transition-opacity duration-200"
      :style="{
        opacity: hasLayer2 ? clamp01(layer2Opacity) : 0,
        mixBlendMode: layer2Blend || 'screen'
      }"
      muted
      loop
      playsinline
      preload="auto"
    />

    <!-- L3 FX LAYER: Play Once & Clear (non-loop one-shot video) -->
    <video
      ref="layer3Deck"
      class="pointer-events-none absolute inset-0 h-full w-full object-cover transition-opacity duration-150"
      :style="{
        opacity: layer3Playing ? clamp01(layer3Opacity) : 0,
        mixBlendMode: layer3Blend || 'screen'
      }"
      muted
      playsinline
      preload="auto"
      @ended="onLayer3Ended"
      @error="onLayer3Ended"
    />

    <!-- Background Dimmer (supaya teks lirik tetap kontras dibaca jemaat) -->
    <div
      class="pointer-events-none absolute inset-0 bg-black transition-opacity duration-200"
      :style="{ opacity: clamp01(1 - dimmer) }"
    />
  </div>
</template>

<script setup>
import { ref, computed, watch, onMounted, onUnmounted } from 'vue'

const props = defineProps({
  activeVideo: { type: String, default: '' },
  layer1Opacity: { type: Number, default: 1.0 },
  layer2Video: { type: String, default: '' },
  layer2Opacity: { type: Number, default: 0.75 },
  layer2Blend: { type: String, default: 'screen' },
  layer3Video: { type: String, default: '' },
  layer3Opacity: { type: Number, default: 1.0 },
  layer3Blend: { type: String, default: 'screen' },
  layer3TriggerId: { type: Number, default: 0 },
  baseBpm: { type: Number, default: 100 },
  targetBpm: { type: Number, default: 100 },
  crossfadeMs: { type: Number, default: 800 },
  dimmer: { type: Number, default: 0.85 }
})

const deckA = ref(null)
const deckB = ref(null)
const layer2Deck = ref(null)
const layer3Deck = ref(null)
const ambientCanvas = ref(null)
const activeDeck = ref('A')
const layer3Playing = ref(false)

let lastLayer3Src = ''
let lastLayer3Trigger = props.layer3TriggerId
let mounted = false

const hasVideo = computed(() => Boolean(props.activeVideo))
const hasLayer2 = computed(() => Boolean(props.layer2Video))

function clamp01(v) {
  return Math.max(0, Math.min(1, Number.isFinite(v) ? v : 0))
}

const playbackRate = computed(() => {
  const base = props.baseBpm > 0 ? props.baseBpm : 100
  const rate = props.targetBpm / base
  return Math.max(0.25, Math.min(4.0, rate))
})

function applyRate() {
  const rate = playbackRate.value
  if (deckA.value) deckA.value.playbackRate = rate
  if (deckB.value) deckB.value.playbackRate = rate
  if (layer2Deck.value) layer2Deck.value.playbackRate = rate
  if (layer3Deck.value) layer3Deck.value.playbackRate = rate
}

watch(playbackRate, applyRate)

// L1 Base Dual-Deck Crossfade
function loadBaseVideo(nextSrc) {
  if (!nextSrc) {
    deckA.value?.pause()
    deckB.value?.pause()
    return
  }
  const nextDeckName = activeDeck.value === 'A' ? 'B' : 'A'
  const targetEl = nextDeckName === 'A' ? deckA.value : deckB.value
  const prevEl = activeDeck.value === 'A' ? deckA.value : deckB.value

  if (!targetEl) return
  targetEl.src = nextSrc
  targetEl.load()
  targetEl.playbackRate = playbackRate.value
  targetEl
    .play()
    .then(() => {
      activeDeck.value = nextDeckName
      setTimeout(() => {
        if (activeDeck.value !== (prevEl === deckA.value ? 'A' : 'B') && prevEl) {
          prevEl.pause()
        }
      }, props.crossfadeMs + 150)
    })
    .catch(() => {})
}

watch(
  () => props.activeVideo,
  (nextSrc) => {
    loadBaseVideo(nextSrc)
  },
  { immediate: true }
)

// L2 Overlay Loop
watch(
  () => props.layer2Video,
  (nextSrc) => {
    const el = layer2Deck.value
    if (!el) return
    if (!nextSrc) {
      el.pause()
      el.removeAttribute('src')
      el.load()
      return
    }
    el.src = nextSrc
    el.load()
    el.playbackRate = playbackRate.value
    el.play().catch(() => {})
  },
  { immediate: true }
)

// L3 FX Play Once & Clear
function onLayer3Ended() {
  layer3Playing.value = false
  if (layer3Deck.value) {
    layer3Deck.value.pause()
  }
}

watch(
  () => [props.layer3TriggerId, props.layer3Video],
  ([triggerId, nextSrc]) => {
    const el = layer3Deck.value
    if (!el) return

    if (!nextSrc) {
      layer3Playing.value = false
      el.pause()
      el.removeAttribute('src')
      el.load()
      lastLayer3Src = ''
      lastLayer3Trigger = triggerId
      return
    }

    // Hindari auto-play FX lama saat halaman /output baru dibuka
    if (!mounted && triggerId === lastLayer3Trigger) return

    if (triggerId === lastLayer3Trigger && nextSrc === lastLayer3Src) return
    lastLayer3Trigger = triggerId

    if (nextSrc !== lastLayer3Src) {
      el.src = nextSrc
      el.load()
      lastLayer3Src = nextSrc
    } else {
      try {
        el.currentTime = 0
      } catch {
        el.load()
      }
    }

    el.playbackRate = playbackRate.value
    el.play()
      .then(() => {
        layer3Playing.value = true
      })
      .catch(() => {
        layer3Playing.value = false
      })
  }
)

// Procedural ambient canvas (fallback elegan jika folder media masih kosong)
let rafId = null
const stars = Array.from({ length: 75 }, () => ({
  x: Math.random(),
  y: Math.random(),
  r: 0.8 + Math.random() * 2.2,
  speed: 0.008 + Math.random() * 0.025,
  phase: Math.random() * Math.PI * 2
}))

function drawAmbient(now) {
  const canvas = ambientCanvas.value
  if (canvas && !hasVideo.value && props.layer1Opacity > 0.01) {
    const ctx = canvas.getContext('2d')
    const w = canvas.width
    const h = canvas.height
    const beatSec = 60 / Math.max(30, props.targetBpm)
    const beatPhase = ((now / 1000) % beatSec) / beatSec
    const pulse = Math.pow(1 - beatPhase, 2.5) * 0.14

    const grad = ctx.createRadialGradient(w * 0.5, h * 0.45, 40, w * 0.5, h * 0.5, w * 0.75)
    grad.addColorStop(0, `rgba(38, 56, 108, ${0.85 + pulse})`)
    grad.addColorStop(0.55, '#0b1021')
    grad.addColorStop(1, '#04060c')
    ctx.fillStyle = grad
    ctx.fillRect(0, 0, w, h)

    // Soft warm glow orb
    const orbX = w * (0.5 + Math.sin(now * 0.0003) * 0.14)
    const orbY = h * (0.48 + Math.cos(now * 0.00025) * 0.08)
    const orb = ctx.createRadialGradient(orbX, orbY, 10, orbX, orbY, 340 + pulse * 260)
    orb.addColorStop(0, `rgba(245, 206, 132, ${0.22 + pulse * 0.7})`)
    orb.addColorStop(1, 'rgba(245, 206, 132, 0)')
    ctx.fillStyle = orb
    ctx.fillRect(0, 0, w, h)

    const t = now * 0.001 * (props.targetBpm / 100)
    for (const s of stars) {
      const y = ((s.y - t * s.speed) % 1 + 1) % 1
      const alpha = 0.25 + 0.55 * (0.5 + 0.5 * Math.sin(t * 2 + s.phase))
      ctx.fillStyle = `rgba(255, 244, 220, ${alpha.toFixed(2)})`
      ctx.beginPath()
      ctx.arc(s.x * w, y * h, s.r, 0, Math.PI * 2)
      ctx.fill()
    }
  }
  rafId = requestAnimationFrame(drawAmbient)
}

onMounted(() => {
  mounted = true
  applyRate()
  if (props.activeVideo) {
    loadBaseVideo(props.activeVideo)
  }
  if (props.layer2Video && layer2Deck.value) {
    layer2Deck.value.src = props.layer2Video
    layer2Deck.value.load()
    layer2Deck.value.playbackRate = playbackRate.value
    layer2Deck.value.play().catch(() => {})
  }
  rafId = requestAnimationFrame(drawAmbient)
})

onUnmounted(() => {
  if (rafId) cancelAnimationFrame(rafId)
})
</script>
