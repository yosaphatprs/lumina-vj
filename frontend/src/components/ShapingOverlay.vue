<template>
  <canvas
    ref="canvasRef"
    class="pointer-events-none absolute inset-0 h-full w-full"
    width="1920"
    height="1080"
  />
</template>

<script setup>
import { ref, onMounted, onUnmounted } from 'vue'

const props = defineProps({
  maskStyle: { type: String, default: 'vertical-panels' },
  maskOpacity: { type: Number, default: 0.72 },
  targetBpm: { type: Number, default: 100 }
})

const canvasRef = ref(null)
const activeHits = []
let rafId = null

function triggerHit(effect = 'flash', intensity = 1.0) {
  const durationMap = {
    flash: 850,
    sweep: 1050,
    burst: 1100,
    flare: 1100,
    cross: 1300
  }
  activeHits.push({
    effect,
    intensity,
    startTime: performance.now(),
    duration: durationMap[effect] || 900
  })
}

defineExpose({ triggerHit })

function drawMask(ctx, w, h, now) {
  if (props.maskStyle === 'none' || props.maskOpacity <= 0.01) return

  const beatSec = 60 / Math.max(30, props.targetBpm)
  const beatPhase = ((now / 1000) % beatSec) / beatSec
  const beatPulse = Math.pow(1 - beatPhase, 3)

  ctx.save()
  ctx.globalAlpha = props.maskOpacity

  if (props.maskStyle === 'vertical-panels') {
    // Panel vertikal berdimensi ala Cornelius Visual
    const count = 9
    const colW = w / count
    for (let i = 0; i < count; i++) {
      const x = i * colW
      const g = ctx.createLinearGradient(x, 0, x + colW, 0)
      g.addColorStop(0, 'rgba(0,0,0,0.68)')
      g.addColorStop(0.18, 'rgba(0,0,0,0.08)')
      g.addColorStop(0.82, 'rgba(0,0,0,0.05)')
      g.addColorStop(1, 'rgba(0,0,0,0.55)')
      ctx.fillStyle = g
      ctx.fillRect(x, 0, colW, h)

      // Garis highlight tipis di tepi panel
      ctx.fillStyle = `rgba(255,255,255,${0.04 + beatPulse * 0.06})`
      ctx.fillRect(x, 0, 1.5, h)
    }
  } else if (props.maskStyle === 'arch') {
    // Frame lengkung (Arch) simetris di tengah
    ctx.fillStyle = 'rgba(0,0,0,0.72)'
    ctx.beginPath()
    ctx.rect(0, 0, w, h)
    const archW = w * 0.56
    const archH = h * 0.84
    const left = (w - archW) / 2
    const top = h - archH
    const r = archW / 2
    ctx.moveTo(left, h)
    ctx.lineTo(left, top + r)
    ctx.arc(w / 2, top + r, r, Math.PI, 0, false)
    ctx.lineTo(left + archW, h)
    ctx.closePath()
    ctx.fill('evenodd')

    ctx.strokeStyle = `rgba(255, 240, 210, ${0.22 + beatPulse * 0.35})`
    ctx.lineWidth = 3
    ctx.beginPath()
    ctx.arc(w / 2, top + r, r, Math.PI, 0, false)
    ctx.stroke()
  } else if (props.maskStyle === 'bars') {
    // Cinema letterbox + accent horizontal bar mengikuti beat
    const barH = h * 0.11
    ctx.fillStyle = 'rgba(0,0,0,0.85)'
    ctx.fillRect(0, 0, w, barH)
    ctx.fillRect(0, h - barH, w, barH)

    ctx.fillStyle = `rgba(255, 232, 185, ${0.18 + beatPulse * 0.45})`
    ctx.fillRect(0, barH, w, 2)
    ctx.fillRect(0, h - barH - 2, w, 2)
  } else if (props.maskStyle === 'focus') {
    // Fokus lirik: pita horizontal lembut lebih gelap di tengah agar teks putih kontras
    const grad = ctx.createLinearGradient(0, h * 0.12, 0, h * 0.88)
    grad.addColorStop(0, 'rgba(0,0,0,0)')
    grad.addColorStop(0.36, 'rgba(0,0,0,0.78)')
    grad.addColorStop(0.64, 'rgba(0,0,0,0.78)')
    grad.addColorStop(1, 'rgba(0,0,0,0)')
    ctx.fillStyle = grad
    ctx.fillRect(0, 0, w, h)
  } else if (props.maskStyle === 'circular') {
    // Vignette melingkar + cincin tipis berdenyut
    const radius = Math.min(w, h) * (0.42 + beatPulse * 0.015)
    const grad = ctx.createRadialGradient(w / 2, h / 2, radius * 0.72, w / 2, h / 2, w * 0.65)
    grad.addColorStop(0, 'rgba(0,0,0,0)')
    grad.addColorStop(0.65, 'rgba(0,0,0,0.35)')
    grad.addColorStop(1, 'rgba(0,0,0,0.88)')
    ctx.fillStyle = grad
    ctx.fillRect(0, 0, w, h)

    ctx.strokeStyle = `rgba(255, 245, 225, ${0.16 + beatPulse * 0.25})`
    ctx.lineWidth = 2
    ctx.beginPath()
    ctx.arc(w / 2, h / 2, radius, 0, Math.PI * 2)
    ctx.stroke()
  }

  ctx.restore()
}

function easeOutCubic(t) {
  return 1 - Math.pow(1 - t, 3)
}

function easeInOutSine(t) {
  return -(Math.cos(Math.PI * t) - 1) / 2
}

// Smooth attack -> silky tail envelope so FX never pops harshly on frame 0
function smoothEnvelope(p, attack = 0.12, tailPower = 2.4) {
  if (p <= 0 || p >= 1) return 0
  if (p < attack) {
    return easeOutCubic(p / attack)
  }
  const rest = (p - attack) / (1 - attack)
  return Math.pow(1 - rest, tailPower)
}

function drawFxHits(ctx, w, h, now) {
  ctx.save()
  ctx.globalCompositeOperation = 'screen'

  for (let i = activeHits.length - 1; i >= 0; i--) {
    const hit = activeHits[i]
    const p = (now - hit.startTime) / hit.duration
    if (p >= 1) {
      activeHits.splice(i, 1)
      continue
    }

    if (hit.effect === 'flash') {
      const env = smoothEnvelope(p, 0.1, 2.8) * hit.intensity
      const spread = 0.55 + easeOutCubic(p) * 0.45
      const grad = ctx.createRadialGradient(w / 2, h / 2, 10, w / 2, h / 2, w * spread)
      grad.addColorStop(0, `rgba(255, 246, 228, ${(0.72 * env).toFixed(4)})`)
      grad.addColorStop(0.38, `rgba(255, 236, 200, ${(0.42 * env).toFixed(4)})`)
      grad.addColorStop(1, 'rgba(255, 230, 185, 0)')
      ctx.fillStyle = grad
      ctx.fillRect(0, 0, w, h)
    } else if (hit.effect === 'sweep') {
      const eased = easeInOutSine(p)
      const env = Math.sin(p * Math.PI) * hit.intensity
      const x = -w * 0.35 + eased * (w * 1.7)
      ctx.save()
      ctx.translate(x, h * 0.5)
      ctx.rotate(-0.22)
      const beamW = w * 0.48
      const grad = ctx.createLinearGradient(-beamW / 2, 0, beamW / 2, 0)
      grad.addColorStop(0, 'rgba(255, 242, 212, 0)')
      grad.addColorStop(0.28, `rgba(255, 238, 202, ${(0.22 * env).toFixed(4)})`)
      grad.addColorStop(0.5, `rgba(255, 248, 232, ${(0.58 * env).toFixed(4)})`)
      grad.addColorStop(0.72, `rgba(255, 238, 202, ${(0.22 * env).toFixed(4)})`)
      grad.addColorStop(1, 'rgba(255, 242, 212, 0)')
      ctx.fillStyle = grad
      ctx.fillRect(-beamW / 2, -h, beamW, h * 2)
      ctx.restore()
    } else if (hit.effect === 'burst' || hit.effect === 'flare') {
      const env = smoothEnvelope(p, 0.16, 2.3) * hit.intensity
      const r = w * (0.08 + easeOutCubic(p) * 0.62)

      // Soft warm bloom core
      const bloom = ctx.createRadialGradient(w / 2, h / 2, 0, w / 2, h / 2, r)
      bloom.addColorStop(0, `rgba(255, 244, 216, ${(0.82 * env).toFixed(4)})`)
      bloom.addColorStop(0.22, `rgba(255, 206, 132, ${(0.45 * env).toFixed(4)})`)
      bloom.addColorStop(0.55, `rgba(255, 170, 88, ${(0.14 * env).toFixed(4)})`)
      bloom.addColorStop(1, 'rgba(255, 160, 60, 0)')
      ctx.fillStyle = bloom
      ctx.fillRect(0, 0, w, h)

      // Feathered horizontal anamorphic lens flare
      const flareH = 26 + easeOutCubic(p) * 44
      const vFade = ctx.createLinearGradient(0, h / 2 - flareH, 0, h / 2 + flareH)
      vFade.addColorStop(0, 'rgba(220, 238, 255, 0)')
      vFade.addColorStop(0.5, `rgba(240, 246, 255, ${(0.55 * env).toFixed(4)})`)
      vFade.addColorStop(1, 'rgba(220, 238, 255, 0)')
      ctx.save()
      ctx.globalAlpha = 0.85
      ctx.fillStyle = vFade
      ctx.fillRect(w * 0.08, h / 2 - flareH, w * 0.84, flareH * 2)
      ctx.restore()
    } else if (hit.effect === 'cross') {
      const env = smoothEnvelope(p, 0.2, 2.2) * hit.intensity
      const scale = 0.9 + easeOutCubic(p) * 0.16
      const cx = w / 2
      const cy = h * 0.44

      ctx.save()
      ctx.translate(cx, cy)
      ctx.scale(scale, scale)

      // Ambient halo at intersection
      const halo = ctx.createRadialGradient(0, -60, 0, 0, -60, 420)
      halo.addColorStop(0, `rgba(255, 242, 212, ${(0.46 * env).toFixed(4)})`)
      halo.addColorStop(0.45, `rgba(255, 224, 170, ${(0.18 * env).toFixed(4)})`)
      halo.addColorStop(1, 'rgba(255, 210, 140, 0)')
      ctx.fillStyle = halo
      ctx.fillRect(-420, -480, 840, 840)

      // Soft volumetric vertical beam
      const vSpan = 420
      const vGrad = ctx.createLinearGradient(0, -vSpan * 0.82, 0, vSpan * 1.05)
      vGrad.addColorStop(0, 'rgba(255, 240, 205, 0)')
      vGrad.addColorStop(0.32, `rgba(255, 242, 214, ${(0.55 * env).toFixed(4)})`)
      vGrad.addColorStop(0.5, `rgba(255, 250, 238, ${(0.72 * env).toFixed(4)})`)
      vGrad.addColorStop(0.7, `rgba(255, 240, 205, ${(0.4 * env).toFixed(4)})`)
      vGrad.addColorStop(1, 'rgba(255, 240, 205, 0)')
      const vBeamW = 64
      const vCross = ctx.createLinearGradient(-vBeamW, 0, vBeamW, 0)
      vCross.addColorStop(0, 'rgba(255,244,218,0)')
      vCross.addColorStop(0.5, `rgba(255,244,218,${(0.75 * env).toFixed(4)})`)
      vCross.addColorStop(1, 'rgba(255,244,218,0)')
      ctx.fillStyle = vCross
      ctx.fillRect(-vBeamW, -vSpan * 0.82, vBeamW * 2, vSpan * 1.87)
      ctx.globalAlpha = 0.65
      ctx.fillStyle = vGrad
      ctx.fillRect(-10, -vSpan * 0.82, 20, vSpan * 1.87)
      ctx.globalAlpha = 1

      // Soft volumetric horizontal beam
      const hSpan = 320
      const hCross = ctx.createLinearGradient(0, -60 - 52, 0, -60 + 52)
      hCross.addColorStop(0, 'rgba(255,244,218,0)')
      hCross.addColorStop(0.5, `rgba(255,244,218,${(0.7 * env).toFixed(4)})`)
      hCross.addColorStop(1, 'rgba(255,244,218,0)')
      ctx.fillStyle = hCross
      ctx.fillRect(-hSpan, -112, hSpan * 2, 104)

      const hGrad = ctx.createLinearGradient(-hSpan, 0, hSpan, 0)
      hGrad.addColorStop(0, 'rgba(255, 240, 205, 0)')
      hGrad.addColorStop(0.5, `rgba(255, 250, 238, ${(0.72 * env).toFixed(4)})`)
      hGrad.addColorStop(1, 'rgba(255, 240, 205, 0)')
      ctx.fillStyle = hGrad
      ctx.fillRect(-hSpan, -69, hSpan * 2, 18)

      ctx.restore()
    }
  }

  ctx.restore()
}

function render(now) {
  const canvas = canvasRef.value
  if (canvas) {
    const ctx = canvas.getContext('2d')
    ctx.clearRect(0, 0, canvas.width, canvas.height)
    drawMask(ctx, canvas.width, canvas.height, now)
    drawFxHits(ctx, canvas.width, canvas.height, now)
  }
  rafId = requestAnimationFrame(render)
}

onMounted(() => {
  rafId = requestAnimationFrame(render)
})

onUnmounted(() => {
  if (rafId) cancelAnimationFrame(rafId)
})
</script>
