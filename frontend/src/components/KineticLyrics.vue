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
  animation: { type: String, default: 'choppy' }, // choppy | fade | slide-up | zoom | blur | typewriter
  animSpeed: { type: Number, default: 1.0 }, // 0.15 - 3.0 (higher = faster)
  triggerId: { type: Number, default: 0 },
  slideUuid: { type: String, default: '' },
  usedEffect: { type: Boolean, default: true },
  jitterMode: { type: String, default: 'fps' }, // fps | bpm | off
  jitterFps: { type: Number, default: 7 },
  targetBpm: { type: Number, default: 100 },
  scale: { type: Number, default: 1.0 },
  mainFont: { type: String, default: '' },
  accentFont: { type: String, default: '' },
  mainItalic: { type: Boolean, default: false },
  mainWeight: { type: Number, default: 600 },
  accentItalic: { type: Boolean, default: true },
  accentWeight: { type: Number, default: 400 }
})

const stageRef = ref(null)
const edgeNoiseRef = ref(null)
const blurEntranceActive = ref(false)

let jitterTimer = null
let blurFilterTimer = null
let allCharSpans = []
let accentWordEls = []
let seedTick = 1
let boilTick = 0

const ALLOWED_ANIMS = new Set(['choppy', 'fade', 'slide-up', 'zoom', 'blur', 'typewriter'])
const BASE_ANIM_DUR_MS = {
  choppy: 150,
  fade: 420,
  'slide-up': 280,
  zoom: 260,
  blur: 480,
  typewriter: 50
}

function quoteFamily(name) {
  if (!name) return ''
  return `"${name.replace(/"/g, '')}"`
}

const resolvedMainFontFamily = computed(() => {
  if (props.lyricStyle === 'retro') {
    const pick = quoteFamily(props.accentFont || props.mainFont)
    return pick ? `${pick}, Georgia, serif` : 'Georgia, "Times New Roman", serif'
  }
  const pick = quoteFamily(props.mainFont)
  return pick ? `${pick}, system-ui, -apple-system, sans-serif` : 'system-ui, -apple-system, "Segoe UI", sans-serif'
})

const resolvedAccentFontFamily = computed(() => {
  const pick = quoteFamily(props.accentFont || props.mainFont)
  return pick ? `${pick}, Georgia, serif` : 'Georgia, "Times New Roman", serif'
})

const stageClass = computed(() => {
  if (props.lyricStyle === 'retro') {
    return 'leading-[1.15] tracking-[0.015em]'
  }
  if (props.lyricStyle === 'mix') {
    return 'uppercase leading-[1.35] tracking-[0.08em]'
  }
  return 'uppercase leading-[1.25] tracking-[0.04em]'
})

const stageStyle = computed(() => {
  const baseVw = props.lyricStyle === 'retro' ? 6.0 : props.lyricStyle === 'mix' ? 3.5 : 4.2
  const fontSize = `${(baseVw * props.scale).toFixed(2)}vw`
  const useFilter = props.usedEffect && props.lyricStyle !== 'clean' && !blurEntranceActive.value
  const isRetro = props.lyricStyle === 'retro'
  return {
    fontSize,
    fontFamily: resolvedMainFontFamily.value,
    fontStyle: isRetro ? (props.accentItalic ? 'italic' : 'normal') : props.mainItalic ? 'italic' : 'normal',
    fontWeight: String(isRetro ? props.accentWeight : props.mainWeight),
    color: props.lyricStyle === 'clean' ? '#ffffff' : '#f4eee1',
    filter: useFilter ? 'url(#lumina-retro-used)' : 'none',
    textShadow:
      props.lyricStyle === 'clean'
        ? '0 0 18px rgba(255,255,255,0.45), 0 4px 16px rgba(0,0,0,0.85)'
        : '-1.5px 0 1px rgba(255,90,90,0.28), 1.5px 0 1px rgba(90,190,255,0.25), 0 0 22px rgba(255,232,185,0.5), 0 6px 20px rgba(0,0,0,0.85)'
  }
})

function applyAccentStyles() {
  for (const wordEl of accentWordEls) {
    wordEl.style.fontFamily = resolvedAccentFontFamily.value
    wordEl.style.fontStyle = props.accentItalic ? 'italic' : 'normal'
    wordEl.style.fontWeight = String(props.accentWeight)
  }
}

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
  clearTimeout(blurFilterTimer)
  blurEntranceActive.value = false
  allCharSpans = []
  accentWordEls = []

  const stage = stageRef.value
  if (!stage || !props.visible || !props.text || !props.text.trim()) return

  stage.innerHTML = ''
  const animName = ALLOWED_ANIMS.has(props.animation) ? props.animation : 'choppy'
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
        wordEl.style.fontFamily = resolvedAccentFontFamily.value
        wordEl.style.fontStyle = props.accentItalic ? 'italic' : 'normal'
        wordEl.style.fontWeight = String(props.accentWeight)
        wordEl.style.fontSize = '1.85em'
        wordEl.style.textTransform = 'none'
        wordEl.style.letterSpacing = '0.01em'
        wordEl.style.verticalAlign = '-0.06em'
        wordEl.style.margin = '0 0.1em'
        accentWordEls.push(wordEl)
      }

      for (const ch of cleanWord) {
        const charEl = document.createElement('span')
        charEl.className =
          props.revealMode === 'static'
            ? 'lyric-char is-static'
            : `lyric-char anim-${animName}`
        charEl.textContent = ch
        wordEl.appendChild(charEl)
        allCharSpans.push(charEl)
      }

      lineEl.appendChild(wordEl)
    })

    stage.appendChild(lineEl)
  })

  if (props.revealMode !== 'static') {
    const speed = Math.max(0.15, Math.min(3.0, Number(props.animSpeed) || 1.0))
    const baseDurMs = BASE_ANIM_DUR_MS[animName] || 150
    const charDurMs = Math.max(30, Math.round(baseDurMs / speed))
    const baseMaxRevealMs =
      animName === 'blur' ? 300 : animName === 'fade' ? 280 : animName === 'typewriter' ? 240 : 160
    const maxRevealMs = baseMaxRevealMs / speed
    const baseStepCap =
      animName === 'typewriter' ? 18 : animName === 'blur' || animName === 'fade' ? 16 : 10
    const total = allCharSpans.length || 1
    const stepDelay = Math.min(baseStepCap / speed, maxRevealMs / total)

    // Nonaktifkan SVG filter induk sementara selama entrance blur agar blur GPU tetap halus & jelas
    if (animName === 'blur') {
      blurEntranceActive.value = true
      const totalBlurMs = charDurMs + Math.round((total - 1) * stepDelay) + 60
      blurFilterTimer = setTimeout(() => {
        blurEntranceActive.value = false
      }, totalBlurMs)
    }

    const order = allCharSpans.map((_, i) => i)
    if (props.revealMode === 'random') {
      for (let i = order.length - 1; i > 0; i--) {
        const j = Math.floor(Math.random() * (i + 1))
        ;[order[i], order[j]] = [order[j], order[i]]
      }
    }

    order.forEach((charIndex, seqPos) => {
      const el = allCharSpans[charIndex]
      el.style.setProperty('--anim-dur', `${charDurMs}ms`)
      el.style.setProperty('--delay', `${Math.round(seqPos * stepDelay)}ms`)
      el.addEventListener('animationend', () => el.classList.add('is-idle'), { once: true })
    })
  }

  startJitterLoop()
}

watch(
  () => [
    props.text,
    props.visible,
    props.lyricStyle,
    props.revealMode,
    props.animation,
    props.triggerId,
    props.slideUuid
  ],
  () => rebuildLyrics(),
  { immediate: true, flush: 'post' }
)

watch(
  () => [props.accentFont, props.mainFont, props.accentItalic, props.accentWeight],
  () => applyAccentStyles()
)

watch(
  () => [props.jitterMode, props.jitterFps, props.targetBpm, props.usedEffect],
  () => startJitterLoop()
)

onUnmounted(() => {
  clearInterval(jitterTimer)
  clearTimeout(blurFilterTimer)
})
</script>
