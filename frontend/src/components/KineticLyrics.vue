<template>
  <div class="pointer-events-none absolute inset-0 flex items-center justify-center p-[6%] [container-type:inline-size]">
    <!-- SVG Filter Retro / Used (Roughen Edges + Grit) -->
    <svg width="0" height="0" class="absolute" aria-hidden="true">
      <defs>
        <filter :id="filterId" x="-12%" y="-12%" width="124%" height="124%">
          <feTurbulence
            ref="edgeNoiseRef"
            type="fractalNoise"
            baseFrequency="0.065"
            numOctaves="3"
            seed="2"
            result="noise"
          />
          <feDisplacementMap
            in="SourceGraphic"
            in2="noise"
            scale="3.2"
            xChannelSelector="R"
            yChannelSelector="G"
            result="roughened"
          />
          <feTurbulence
            type="fractalNoise"
            baseFrequency="0.38"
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
                    5.2 0 0 0 -2.9"
            result="gritMask"
          />
          <feComposite in="roughened" in2="gritMask" operator="out" result="wornText" />
          <feComponentTransfer in="roughened" result="baseSoft">
            <feFuncA type="linear" slope="0.72" />
          </feComponentTransfer>
          <feMerge>
            <feMergeNode in="baseSoft" />
            <feMergeNode in="wornText" />
          </feMerge>
        </filter>
      </defs>
    </svg>

    <!-- Outgoing Ghost Layer (Slide Exit Transition) -->
    <div
      v-if="outgoingGhost"
      :key="outgoingGhost.id"
      class="pointer-events-none absolute inset-0 flex items-center justify-center p-[6%]"
      :class="outgoingGhost.exitClass"
      aria-hidden="true"
    >
      <div
        class="flex w-full items-center justify-center"
        :style="outgoingGhost.driftTransform ? { transform: outgoingGhost.driftTransform } : undefined"
      >
        <div
          :class="outgoingGhost.bgCardClass"
          :style="outgoingGhost.bgCardStyle"
        >
          <div
            class="w-full text-center select-none"
            :class="outgoingGhost.stageClass"
            :style="outgoingGhost.stageStyle"
            v-html="outgoingGhost.html"
          />
        </div>
      </div>
    </div>

    <div
      v-if="visible && text && text.trim()"
      ref="enterRef"
      class="flex w-full items-center justify-center"
    >
      <div
        ref="driftRef"
        class="flex w-full items-center justify-center"
        :style="driftStyle"
      >
        <div
          ref="bgCardRef"
          :class="bgCardClass"
          :style="bgCardStyle"
        >
          <div
            ref="stageRef"
            class="w-full text-center select-none will-change-transform"
            :class="stageClass"
            :style="stageStyle"
          />
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, watch, onUnmounted } from 'vue'

let nextFilterInstance = 1
const filterId = `lumina-retro-used-${nextFilterInstance++}`

const props = defineProps({
  text: { type: String, default: '' },
  visible: { type: Boolean, default: true },
  lyricStyle: { type: String, default: 'retro' }, // retro | mix | clean
  revealMode: { type: String, default: 'sequential' }, // sequential | random | static
  revealUnit: { type: String, default: 'letter' }, // letter | word | line
  animation: { type: String, default: 'choppy' }, // choppy | fade | slide-up | zoom | blur | typewriter
  animSpeed: { type: Number, default: 1.0 }, // 0.15 - 3.0 (higher = faster)
  exitTransition: { type: String, default: 'cut' }, // cut | push-up | recede | crossfade
  driftMode: { type: String, default: 'off' }, // off | zoom-out | zoom-in
  driftAmount: { type: Number, default: 0.10 }, // 0.02 - 0.25
  triggerId: { type: Number, default: 0 },
  slideUuid: { type: String, default: '' },
  usedEffect: { type: Boolean, default: true },
  jitterMode: { type: String, default: 'fps' }, // fps | bpm | shake | off
  jitterFps: { type: Number, default: 7 },
  jitterAmp: { type: Number, default: 3.0 }, // 0.5 - 16.0 px displacement amplitude
  shakeSpeed: { type: Number, default: 1.0 }, // 0.2 - 3.0x camera shake speed
  targetBpm: { type: Number, default: 100 },
  scale: { type: Number, default: 1.0 },
  mainFont: { type: String, default: '' },
  accentFont: { type: String, default: '' },
  mainItalic: { type: Boolean, default: false },
  mainWeight: { type: Number, default: 600 },
  accentItalic: { type: Boolean, default: true },
  accentWeight: { type: Number, default: 400 },
  uppercase: { type: Boolean, default: false },
  bgMode: { type: String, default: 'none' }, // none | solid | glass
  bgOpacity: { type: Number, default: 0.38 }, // 0.05 - 0.90
  bgBlur: { type: Number, default: 16 }, // 0 - 36 px
  bgRadius: { type: Number, default: 20 } // 0 - 40 px
})

const enterRef = ref(null)
const driftRef = ref(null)
const bgCardRef = ref(null)
const stageRef = ref(null)
const edgeNoiseRef = ref(null)
const blurEntranceActive = ref(false)
const outgoingGhost = ref(null)

let jitterTimer = null
let shakeRafId = null
let blurFilterTimer = null
let outgoingTimer = null
let ghostSeq = 0
let lastSlideKey = null
let lastRenderedStyle = null
let allCharSpans = []
let accentWordEls = []
let seedTick = 1
let boilTick = 0
let lastBoilTime = 0
let shakePhase = 0
let lastShakeTime = 0

const ALLOWED_ANIMS = new Set(['choppy', 'fade', 'slide-up', 'zoom', 'blur', 'typewriter'])
const BASE_ANIM_DUR_MS = {
  choppy: 150,
  fade: 420,
  'slide-up': 280,
  zoom: 260,
  blur: 280,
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

const driftStyle = computed(() => {
  const raw = Number(props.driftAmount)
  const amp = Math.max(0.02, Math.min(0.25, Number.isFinite(raw) ? raw : 0.10))
  return { '--drift-amp': String(amp) }
})

const bgCardClass = computed(() =>
  props.bgMode === 'none' ? 'w-full max-w-[88cqw] will-change-transform' : 'will-change-transform'
)

const bgCardStyle = computed(() => {
  if (props.bgMode !== 'solid' && props.bgMode !== 'glass') return {}
  const rawOpacity = Number(props.bgOpacity)
  const opacity = Number.isFinite(rawOpacity) && rawOpacity > 0 ? Math.max(0.05, Math.min(0.9, rawOpacity)) : 0.38
  const rawBlur = Number(props.bgBlur)
  const blur = Number.isFinite(rawBlur) ? Math.max(0, Math.min(36, Math.round(rawBlur))) : 16
  const rawRadius = Number(props.bgRadius)
  const radius = Number.isFinite(rawRadius) ? Math.max(0, Math.min(40, Math.round(rawRadius))) : 20

  const base = {
    width: 'fit-content',
    maxWidth: '88cqw',
    marginInline: 'auto',
    padding: '2.2cqw 3.8cqw',
    borderRadius: `${radius}px`
  }

  if (props.bgMode === 'solid') {
    return {
      ...base,
      backgroundColor: `rgba(8, 10, 16, ${opacity})`,
      boxShadow: '0 12px 40px rgba(0, 0, 0, 0.38)'
    }
  }

  return {
    ...base,
    backgroundColor: `rgba(14, 18, 28, ${opacity})`,
    backdropFilter: `blur(${blur}px) saturate(140%)`,
    WebkitBackdropFilter: `blur(${blur}px) saturate(140%)`,
    border: `1px solid rgba(255, 255, 255, ${Math.min(0.32, 0.1 + opacity * 0.22).toFixed(2)})`,
    boxShadow: '0 16px 48px rgba(0, 0, 0, 0.35), inset 0 1px 0 rgba(255, 255, 255, 0.16)'
  }
})

const stageClass = computed(() => {
  const up = props.uppercase ? ' uppercase' : ''
  if (props.lyricStyle === 'retro') {
    return `leading-[1.15] tracking-[0.015em]${up}`
  }
  if (props.lyricStyle === 'mix') {
    return `leading-[1.35] tracking-[0.08em]${up}`
  }
  return `leading-[1.25] tracking-[0.04em]${up}`
})

const stageStyle = computed(() => {
  const baseVw = props.lyricStyle === 'retro' ? 6.0 : props.lyricStyle === 'mix' ? 3.5 : 4.2
  const fontSize = `${(baseVw * props.scale).toFixed(2)}cqw`
  // Honor explicit "Tepi huruf usang" toggle across all styles (clean, mix, retro)
  const useFilter = props.usedEffect && !blurEntranceActive.value
  const isRetro = props.lyricStyle === 'retro'
  return {
    fontSize,
    fontFamily: resolvedMainFontFamily.value,
    fontStyle: isRetro ? (props.accentItalic ? 'italic' : 'normal') : props.mainItalic ? 'italic' : 'normal',
    fontWeight: String(isRetro ? props.accentWeight : props.mainWeight),
    color: props.lyricStyle === 'clean' ? '#ffffff' : '#f4eee1',
    filter: useFilter ? `url(#${filterId})` : 'none',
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

function stopMotionLoops() {
  clearInterval(jitterTimer)
  jitterTimer = null
  if (shakeRafId !== null) {
    cancelAnimationFrame(shakeRafId)
    shakeRafId = null
  }
}

function getAmp() {
  const v = Number(props.jitterAmp)
  return Math.max(0.5, Math.min(16, Number.isFinite(v) ? v : 3.0))
}

function getShakeSpeed() {
  const v = Number(props.shakeSpeed)
  return Math.max(0.2, Math.min(3.0, Number.isFinite(v) ? v : 1.0))
}

function startJitterLoop() {
  stopMotionLoops()

  // Reset residual transforms first
  if (bgCardRef.value) {
    bgCardRef.value.style.transform = ''
  }
  if (stageRef.value) {
    stageRef.value.style.transform = ''
  }
  for (const el of allCharSpans) {
    el.style.transform = ''
  }

  if (props.jitterMode === 'off') {
    return
  }

  // Smooth organic handheld camera shake (phase-accumulated so live speed changes never jump)
  if (props.jitterMode === 'shake') {
    lastShakeTime = performance.now()
    const animateShake = (now) => {
      const dt = Math.min(0.1, Math.max(0, (now - lastShakeTime) * 0.001))
      lastShakeTime = now
      shakePhase += dt * getShakeSpeed()
      const amp = getAmp()
      const t = shakePhase
      // Combine multiple low-frequency irrational harmonics so motion feels organic, never robotic
      const dx =
        (Math.sin(t * 1.13) * 0.52 + Math.sin(t * 2.41 + 1.1) * 0.31 + Math.cos(t * 3.87) * 0.17) *
        amp *
        1.9
      const dy =
        (Math.cos(t * 0.94 + 0.4) * 0.5 + Math.sin(t * 1.97 + 2.3) * 0.32 + Math.sin(t * 3.43) * 0.18) *
        amp *
        1.5
      const rot = (Math.sin(t * 0.71 + 0.8) * 0.65 + Math.cos(t * 1.67) * 0.35) * (amp * 0.18)
      const scale = 1 + Math.sin(t * 0.58) * (amp * 0.0022)

      const target = bgCardRef.value || stageRef.value
      if (target) {
        target.style.transform = `translate3d(${dx.toFixed(2)}px, ${dy.toFixed(2)}px, 0) rotate(${rot.toFixed(2)}deg) scale(${scale.toFixed(4)})`
      }

      if (props.usedEffect && edgeNoiseRef.value && now - lastBoilTime > 260) {
        lastBoilTime = now
        seedTick = (seedTick % 12) + 1
        edgeNoiseRef.value.setAttribute('seed', String(seedTick))
      }

      shakeRafId = requestAnimationFrame(animateShake)
    }
    shakeRafId = requestAnimationFrame(animateShake)
    return
  }

  let intervalMs = Math.round(1000 / Math.max(2, props.jitterFps))
  if (props.jitterMode === 'bpm') {
    // Lompat patah-patah tiap setengah ketukan BPM (eighth note)
    intervalMs = Math.max(80, Math.round((60000 / Math.max(30, props.targetBpm)) / 2))
  }

  jitterTimer = setInterval(() => {
    const amp = getAmp()
    const rotAmp = amp * 0.55
    boilTick = (boilTick + 1) % 2
    if (props.usedEffect && edgeNoiseRef.value && boilTick === 0) {
      seedTick = (seedTick % 12) + 1
      edgeNoiseRef.value.setAttribute('seed', String(seedTick))
    }

    for (const el of allCharSpans) {
      if (!el.classList.contains('is-idle') && !el.classList.contains('is-static')) continue
      const dx = (Math.random() - 0.5) * amp * 2.0
      const dy = (Math.random() - 0.5) * amp * 2.0
      const rot = (Math.random() - 0.5) * rotAmp
      el.style.transform = `translate(${dx.toFixed(1)}px, ${dy.toFixed(1)}px) rotate(${rot.toFixed(1)}deg)`
    }
  }, intervalMs)
}

const EXIT_CLASS_MAP = {
  'push-up': 'lyric-exit-push-up',
  recede: 'lyric-exit-recede',
  crossfade: 'lyric-exit-crossfade'
}

function clearOutgoingGhost() {
  clearTimeout(outgoingTimer)
  outgoingTimer = null
  outgoingGhost.value = null
}

function applyEnterClass(restart = false) {
  const el = enterRef.value
  if (!el) return
  el.classList.remove('lyric-enter-push-up')
  if (props.revealMode === 'static' || props.exitTransition !== 'push-up') return
  if (restart) void el.offsetWidth
  el.classList.add('lyric-enter-push-up')
}

function applyDriftClass(restart = false) {
  const el = driftRef.value
  if (!el) return
  el.classList.remove('lyric-drift-zoom-out', 'lyric-drift-zoom-in')
  if (props.revealMode === 'static' || props.driftMode === 'off') return
  const cls =
    props.driftMode === 'zoom-out'
      ? 'lyric-drift-zoom-out'
      : props.driftMode === 'zoom-in'
        ? 'lyric-drift-zoom-in'
        : ''
  if (!cls) return
  if (restart) void el.offsetWidth
  el.classList.add(cls)
}

function rebuildLyrics() {
  stopMotionLoops()
  clearTimeout(blurFilterTimer)
  blurEntranceActive.value = false
  allCharSpans = []
  accentWordEls = []

  const stage = stageRef.value
  if (!stage || !props.visible || !props.text || !props.text.trim()) {
    clearOutgoingGhost()
    lastSlideKey = null
    lastRenderedStyle = null
    return
  }

  const slideChanged =
    lastSlideKey !== null &&
    (props.text !== lastSlideKey.text ||
      props.triggerId !== lastSlideKey.triggerId ||
      props.slideUuid !== lastSlideKey.slideUuid)

  const exitClass = EXIT_CLASS_MAP[props.exitTransition]
  if (
    exitClass &&
    props.exitTransition !== 'cut' &&
    props.revealMode !== 'static' &&
    slideChanged &&
    stage.innerHTML.trim().length > 0
  ) {
    const clone = stage.cloneNode(true)
    clone.querySelectorAll('.lyric-char').forEach((el) => {
      el.className = 'lyric-char is-static'
      el.style.removeProperty('--delay')
      el.style.removeProperty('--anim-dur')
    })
    const computedDrift = driftRef.value ? getComputedStyle(driftRef.value).transform : ''
    const cardTransform = bgCardRef.value ? bgCardRef.value.style.transform : ''
    const baseBgCardStyle = lastRenderedStyle ? lastRenderedStyle.bgCardStyle : bgCardStyle.value
    clearTimeout(outgoingTimer)
    outgoingGhost.value = {
      id: ++ghostSeq,
      exitClass,
      driftTransform: computedDrift && computedDrift !== 'none' ? computedDrift : '',
      bgCardClass: lastRenderedStyle ? lastRenderedStyle.bgCardClass : bgCardClass.value,
      bgCardStyle: cardTransform ? { ...baseBgCardStyle, transform: cardTransform } : { ...baseBgCardStyle },
      stageClass: lastRenderedStyle ? lastRenderedStyle.stageClass : stageClass.value,
      stageStyle: lastRenderedStyle
        ? { ...lastRenderedStyle.stageStyle, transform: stage.style.transform || '' }
        : { ...stageStyle.value, transform: stage.style.transform || '' },
      html: clone.innerHTML
    }
    outgoingTimer = setTimeout(() => {
      outgoingGhost.value = null
      outgoingTimer = null
    }, 430)
  } else if (props.exitTransition === 'cut' || props.revealMode === 'static') {
    clearOutgoingGhost()
  }

  applyEnterClass(true)
  applyDriftClass(true)

  stage.innerHTML = ''
  const animName = ALLOWED_ANIMS.has(props.animation) ? props.animation : 'choppy'
  const lines = props.text.split('\n')

  lines.forEach((line, lineIdx) => {
    const lineEl = document.createElement('div')
    lineEl.style.margin = '0.08em 0'

    const tokens = line.trim().split(/\s+/).filter(Boolean)
    tokens.forEach((token, wordIdx) => {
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
        charEl.dataset.lineIdx = String(lineIdx)
        charEl.dataset.wordIdx = String(wordIdx)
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
      animName === 'blur' ? 520 : animName === 'fade' ? 280 : animName === 'typewriter' ? 240 : 160
    const maxRevealMs = baseMaxRevealMs / speed
    const baseStepCap =
      animName === 'blur' ? 42 : animName === 'typewriter' ? 18 : animName === 'fade' ? 16 : 10

    // Kelompokkan karakter sesuai revealUnit (letter | word | line)
    const unit = props.revealUnit === 'word' || props.revealUnit === 'line' ? props.revealUnit : 'letter'
    const groups = []
    if (unit === 'letter') {
      allCharSpans.forEach((el) => groups.push([el]))
    } else if (unit === 'word') {
      let lastKey = ''
      allCharSpans.forEach((el) => {
        const key = `${el.dataset.lineIdx}:${el.dataset.wordIdx}`
        if (key !== lastKey) {
          groups.push([el])
          lastKey = key
        } else {
          groups[groups.length - 1].push(el)
        }
      })
    } else {
      let lastKey = ''
      allCharSpans.forEach((el) => {
        const key = el.dataset.lineIdx
        if (key !== lastKey) {
          groups.push([el])
          lastKey = key
        } else {
          groups[groups.length - 1].push(el)
        }
      })
    }

    const totalGroups = groups.length || 1
    const stepCap =
      unit === 'line' ? 140 : unit === 'word' ? 75 : baseStepCap
    const stepDelay =
      animName === 'blur' && unit === 'letter'
        ? Math.max(14 / speed, Math.min(stepCap / speed, maxRevealMs / totalGroups))
        : Math.min(stepCap / speed, maxRevealMs / totalGroups)

    // Nonaktifkan SVG filter induk sementara selama entrance blur agar blur GPU tetap halus & jelas
    if (animName === 'blur') {
      blurEntranceActive.value = true
      const totalBlurMs = charDurMs + Math.round((totalGroups - 1) * stepDelay) + 60
      blurFilterTimer = setTimeout(() => {
        blurEntranceActive.value = false
      }, totalBlurMs)
    }

    const order = groups.map((_, i) => i)
    if (props.revealMode === 'random') {
      for (let i = order.length - 1; i > 0; i--) {
        const j = Math.floor(Math.random() * (i + 1))
        ;[order[i], order[j]] = [order[j], order[i]]
      }
    }

    order.forEach((groupIdx, seqPos) => {
      const delayMs = Math.round(seqPos * stepDelay)
      for (const el of groups[groupIdx]) {
        el.style.setProperty('--anim-dur', `${charDurMs}ms`)
        el.style.setProperty('--delay', `${delayMs}ms`)
        el.addEventListener('animationend', () => el.classList.add('is-idle'), { once: true })
      }
    })
  }

  lastSlideKey = {
    text: props.text,
    triggerId: props.triggerId,
    slideUuid: props.slideUuid
  }
  lastRenderedStyle = {
    bgCardClass: bgCardClass.value,
    bgCardStyle: { ...bgCardStyle.value },
    stageClass: stageClass.value,
    stageStyle: {
      ...stageStyle.value,
      filter: props.usedEffect ? `url(#${filterId})` : 'none'
    }
  }

  startJitterLoop()
}

watch(
  () => [
    props.text,
    props.visible,
    props.lyricStyle,
    props.revealMode,
    props.revealUnit,
    props.animation,
    props.triggerId,
    props.slideUuid
  ],
  () => rebuildLyrics(),
  { immediate: true, flush: 'post' }
)

watch(
  () => [props.uppercase, props.bgMode, props.bgOpacity, props.bgBlur, props.bgRadius],
  () => {
    if (lastRenderedStyle) {
      lastRenderedStyle = {
        ...lastRenderedStyle,
        bgCardClass: bgCardClass.value,
        bgCardStyle: { ...bgCardStyle.value },
        stageClass: stageClass.value
      }
    }
  }
)

watch(
  () => [props.accentFont, props.mainFont, props.accentItalic, props.accentWeight],
  () => applyAccentStyles()
)

watch(
  () => [props.visible, props.revealMode, props.exitTransition],
  () => {
    if (!props.visible || props.revealMode === 'static' || props.exitTransition === 'cut') {
      clearOutgoingGhost()
    }
    applyEnterClass(false)
  }
)

watch(
  () => [props.driftMode, props.revealMode],
  () => applyDriftClass(true),
  { flush: 'post' }
)

watch(
  () => [props.jitterMode, props.jitterFps, props.jitterAmp, props.targetBpm, props.usedEffect],
  () => startJitterLoop()
)

onUnmounted(() => {
  stopMotionLoops()
  clearTimeout(blurFilterTimer)
  clearOutgoingGhost()
})
</script>
