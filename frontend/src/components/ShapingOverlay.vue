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
  activeHits.push({
    effect,
    intensity,
    startTime: performance.now(),
    duration: effect === 'sweep' ? 650 : effect === 'cross' ? 900 : 520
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

    const fade = Math.pow(1 - p, 2) * hit.intensity

    if (hit.effect === 'flash') {
      const grad = ctx.createRadialGradient(w / 2, h / 2, 20, w / 2, h / 2, w * 0.7)
      grad.addColorStop(0, `rgba(255, 246, 225, ${0.75 * fade})`)
      grad.addColorStop(1, 'rgba(255, 246, 225, 0)')
      ctx.fillStyle = grad
      ctx.fillRect(0, 0, w, h)
    } else if (hit.effect === 'sweep') {
      const x = -w * 0.3 + p * (w * 1.6)
      const grad = ctx.createLinearGradient(x - 240, 0, x + 240, h * 0.35)
      grad.addColorStop(0, 'rgba(255,255,255,0)')
      grad.addColorStop(0.5, `rgba(255, 238, 200, ${0.65 * fade})`)
      grad.addColorStop(1, 'rgba(255,255,255,0)')
      ctx.fillStyle = grad
      ctx.fillRect(0, 0, w, h)
    } else if (hit.effect === 'burst') {
      const r = 80 + p * (w * 0.65)
      ctx.strokeStyle = `rgba(255, 236, 195, ${0.8 * fade})`
      ctx.lineWidth = 12 * (1 - p)
      ctx.beginPath()
      ctx.arc(w / 2, h / 2, r, 0, Math.PI * 2)
      ctx.stroke()

      // Horizontal anamorphic lens flare
      const flare = ctx.createLinearGradient(0, h / 2, w, h / 2)
      flare.addColorStop(0, 'rgba(255,255,255,0)')
      flare.addColorStop(0.5, `rgba(215, 235, 255, ${0.7 * fade})`)
      flare.addColorStop(1, 'rgba(255,255,255,0)')
      ctx.fillStyle = flare
      ctx.fillRect(0, h / 2 - 4, w, 8)
    } else if (hit.effect === 'cross') {
      // Siluet cahaya salib lembut untuk puncak pujian/penyembahan
      const cx = w / 2
      const cy = h * 0.44
      const vGrad = ctx.createLinearGradient(cx, cy - 340, cx, cy + 440)
      vGrad.addColorStop(0, 'rgba(255,240,205,0)')
      vGrad.addColorStop(0.4, `rgba(255, 240, 205, ${0.7 * fade})`)
      vGrad.addColorStop(1, 'rgba(255,240,205,0)')
      ctx.fillStyle = vGrad
      ctx.fillRect(cx - 10, cy - 340, 20, 780)

      const hGrad = ctx.createLinearGradient(cx - 260, cy - 70, cx + 260, cy - 70)
      hGrad.addColorStop(0, 'rgba(255,240,205,0)')
      hGrad.addColorStop(0.5, `rgba(255, 240, 205, ${0.7 * fade})`)
      hGrad.addColorStop(1, 'rgba(255,240,205,0)')
      ctx.fillStyle = hGrad
      ctx.fillRect(cx - 260, cy - 80, 520, 20)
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
