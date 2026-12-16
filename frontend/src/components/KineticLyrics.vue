<template>
  <div class="pointer-events-none absolute inset-0 flex items-center justify-center p-[6vw]">
    <!-- SVG Filter Retro / Used (Roughen Edges + Grit) -->
    <svg width="0" height="0" class="absolute" aria-hidden="true">
      <defs>
        <filter id="lumina-retro-used" x="-10%" y="-10%" width="120%" height="120%">
          <feTurbulence
            ref="edgeNoiseRef"
            type="fractalNoise"
            baseFrequency="0.055"
            numOctaves="3"
            seed="2"
            result="noise"
          />
          <feDisplacementMap
            in="SourceGraphic"
            in2="noise"
            scale="2.1"
            xChannelSelector="R"
            yChannelSelector="G"
            result="roughened"
          />
          <feTurbulence
            type="fractalNoise"
            baseFrequency="0.32"
            numOctaves="2"
            seed="9"
            result="grain"
          />
          <feColorMatrix
            in="grain"
            type="matrix"
            values="0 0 0 0 0
                    0 0 0 0 0
                    0 0 0 0 0
                    4.5 0 0 0 -2.6"
            result="gritMask"
          />
          <feComposite in="roughened" in2="gritMask" operator="out" result="wornText" />
          <feComponentTransfer in="roughened" result="baseSoft">
            <feFuncA type="linear" slope="0.80" />
          </feComponentTransfer>
          <feMerge>
            <feMergeNode in="baseSoft" />
            <feMergeNode in="wornText" />
          </feMerge>
        </filter>
      </defs>
    </svg>

    <div
      v-if="visible && text && text.trim()"
      ref="stageRef"
      class="w-full max-w-[88vw] text-center select-none"
      :class="stageClass"
      :style="stageStyle"
    />
  </div>
</template>

<script setup>
import { ref, computed, watch, onUnmounted } from 'vue'

const props = defineProps({
  text: { type: String, default: '' },
  visible: { type: Boolean, default: true },
  lyricStyle: { type: String, default: 'retro' }, // retro | mix | clean
  revealMode: { type: String, default: 'sequential' }, // sequential | random | static
  usedEffect: { type: Boolean, default: true },
  jitterMode: { type: String, default: 'fps' }, // fps | bpm | off
  jitterFps: { type: Number, default: 7 },
  targetBpm: { type: Number, default: 100 },
  scale: { type: Number, default: 1.0 }
})

const stageRef = ref(null)
const edgeNoiseRef = ref(null)

let jitterTimer = null
let allCharSpans = []
let seedTick = 1
let boilTick = 0

const stageClass = computed(() => {
  if (props.lyricStyle === 'retro') {
    return 'font-serifRetro italic font-normal leading-[1.15] tracking-[0.015em]'
  }
  if (props.lyricStyle === 'mix') {
    return 'font-sansClean font-semibold uppercase leading-[1.35] tracking-[0.08em]'
  }
  return 'font-sansClean font-bold uppercase leading-[1.25] tracking-[0.04em]'
})

const stageStyle = computed(() => {
  const baseVw = props.lyricStyle === 'retro' ? 6.0 : props.lyricStyle === 'mix' ? 3.5 : 4.2
  const fontSize = `${(baseVw * props.scale).toFixed(2)}vw`
  const useFilter = props.usedEffect && props.lyricStyle !== 'clean'
  return {
    fontSize,
    color: props.lyricStyle === 'clean' ? '#ffffff' : '#f4eee1',
    filter: useFilter ? 'url(#lumina-retro-used)' : 'none',
    textShadow:
      props.lyricStyle === 'clean'
        ? '0 0 18px rgba(255,255,255,0.45), 0 4px 16px rgba(0,0,0,0.85)'
        : '-1.5px 0 1px rgba(255,90,90,0.28), 1.5px 0 1px rgba(90,190,255,0.25), 0 0 22px rgba(255,232,185,0.5), 0 6px 20px rgba(0,0,0,0.85)'
  }
})

function startJitterLoop() {
  clearInterval(jitterTimer)
  if (props.jitterMode === 'off') {
    for (const el of allCharSpans) {
      el.style.transform = ''
    }
    return
  }

  let intervalMs = Math.round(1000 / Math.max(2, props.jitterFps))
  if (props.jitterMode === 'bpm') {
    // Lompat patah-patah tiap setengah ketukan BPM (eighth note)
    intervalMs = Math.max(80, Math.round((60000 / Math.max(30, props.targetBpm)) / 2))
  }

  jitterTimer = setInterval(() => {
    boilTick = (boilTick + 1) % 2
    if (props.usedEffect && edgeNoiseRef.value && boilTick === 0) {
      seedTick = (seedTick % 12) + 1
      edgeNoiseRef.value.setAttribute('seed', String(seedTick))
    }

    for (const el of allCharSpans) {
      if (!el.classList.contains('is-idle') && !el.classList.contains('is-static')) continue
      const dx = (Math.random() - 0.5) * 3.0
      const dy = (Math.random() - 0.5) * 3.0
      const rot = (Math.random() - 0.5) * 2.0
      el.style.transform = `translate(${dx.toFixed(1)}px, ${dy.toFixed(1)}px) rotate(${rot.toFixed(1)}deg)`
    }
  }, intervalMs)
}

function rebuildLyrics() {
  clearInterval(jitterTimer)
  allCharSpans = []

  const stage = stageRef.value
  if (!stage || !props.visible || !props.text || !props.text.trim()) return

  stage.innerHTML = ''
  const lines = props.text.split('\n')

  lines.forEach((line) => {
    const lineEl = document.createElement('div')
    lineEl.style.margin = '0.08em 0'

    const tokens = line.trim().split(/\s+/).filter(Boolean)
    tokens.forEach((token) => {
      const isAccent = token.startsWith('*') && token.endsWith('*') && token.length > 2
      const cleanWord = isAccent ? token.slice(1, -1) : token

      const wordEl = document.createElement('span')
      wordEl.style.display = 'inline-block'
      wordEl.style.whiteSpace = 'nowrap'
      wordEl.style.marginRight = '0.25em'

      if (isAccent && props.lyricStyle === 'mix') {
        wordEl.style.fontFamily = '"Instrument Serif", Georgia, serif'
        wordEl.style.fontStyle = 'italic'
        wordEl.style.fontWeight = '400'
        wordEl.style.fontSize = '1.85em'
        wordEl.style.textTransform = 'none'
        wordEl.style.letterSpacing = '0.01em'
        wordEl.style.verticalAlign = '-0.06em'
        wordEl.style.margin = '0 0.1em'
      }

      for (const ch of cleanWord) {
        const charEl = document.createElement('span')
        charEl.className = props.revealMode === 'static' ? 'lyric-char is-static' : 'lyric-char'
        charEl.textContent = ch
        wordEl.appendChild(charEl)
        allCharSpans.push(charEl)
      }

      lineEl.appendChild(wordEl)
    })

    stage.appendChild(lineEl)
  })

  if (props.revealMode !== 'static') {
    const maxRevealMs = 160
    const total = allCharSpans.length || 1
    const stepDelay = Math.min(10, maxRevealMs / total)

    const order = allCharSpans.map((_, i) => i)
    if (props.revealMode === 'random') {
      for (let i = order.length - 1; i > 0; i--) {
        const j = Math.floor(Math.random() * (i + 1))
        ;[order[i], order[j]] = [order[j], order[i]]
      }
    }

    order.forEach((charIndex, seqPos) => {
      const el = allCharSpans[charIndex]
      el.style.setProperty('--delay', `${Math.round(seqPos * stepDelay)}ms`)
      el.addEventListener('animationend', () => el.classList.add('is-idle'), { once: true })
    })
  }

  startJitterLoop()
}

watch(
  () => [props.text, props.visible, props.lyricStyle, props.revealMode],
  () => rebuildLyrics(),
  { immediate: true, flush: 'post' }
)

watch(
  () => [props.jitterMode, props.jitterFps, props.targetBpm, props.usedEffect],
  () => startJitterLoop()
)

onUnmounted(() => {
  clearInterval(jitterTimer)
})
</script>
