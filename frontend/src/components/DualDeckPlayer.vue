<template>
  <div class="absolute inset-0 overflow-hidden bg-black">
    <!-- Built-in Procedural Starlight BG saat tidak ada video dipilih -->
    <canvas
      v-show="!hasVideo"
      ref="ambientCanvas"
      class="absolute inset-0 h-full w-full object-cover"
      width="1280"
      height="720"
    />

    <!-- Dual-Deck Video Crossfade -->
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

    <!-- Background Dimmer (supaya teks lirik tetap kontras dibaca jemaat) -->
    <div
      class="pointer-events-none absolute inset-0 bg-black transition-opacity duration-200"
      :style="{ opacity: Math.max(0, Math.min(1, 1 - dimmer)) }"
    />
  </div>
</template>

<script setup>
import { ref, computed, watch, onMounted, onUnmounted } from 'vue'

const props = defineProps({
  activeVideo: { type: String, default: '' },
  baseBpm: { type: Number, default: 100 },
  targetBpm: { type: Number, default: 100 },
  crossfadeMs: { type: Number, default: 800 },
  dimmer: { type: Number, default: 0.85 }
})

const deckA = ref(null)
const deckB = ref(null)
const ambientCanvas = ref(null)
const activeDeck = ref('A')

const hasVideo = computed(() => Boolean(props.activeVideo))

const playbackRate = computed(() => {
  const base = props.baseBpm > 0 ? props.baseBpm : 100
  const rate = props.targetBpm / base
  return Math.max(0.25, Math.min(4.0, rate))
})

function applyRate() {
  if (deckA.value) deckA.value.playbackRate = playbackRate.value
  if (deckB.value) deckB.value.playbackRate = playbackRate.value
}

watch(playbackRate, applyRate)

watch(
  () => props.activeVideo,
  (nextSrc) => {
    if (!nextSrc) return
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
  },
  { immediate: true }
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
  if (canvas && !hasVideo.value) {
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
  applyRate()
  rafId = requestAnimationFrame(drawAmbient)
})

onUnmounted(() => {
  if (rafId) cancelAnimationFrame(rafId)
})
</script>
