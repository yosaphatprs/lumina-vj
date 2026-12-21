<template>
  <span
    v-if="bgStyle"
    aria-hidden="true"
    class="pointer-events-none absolute inset-0"
    :style="{ background: bgStyle }"
  />
</template>

<script setup>
import { computed } from 'vue'

const props = defineProps({
  maskStyle: { type: String, default: 'none' },
  opacity: { type: Number, default: 0.6 } // 0..1
})

const bgStyle = computed(() => {
  if (!props.maskStyle || props.maskStyle === 'none') return ''
  const o = Math.max(0, Math.min(1, props.opacity))
  const c = `rgba(0,0,0,${o.toFixed(2)})`
  if (props.maskStyle === 'vertical-panels' || props.maskStyle === 'panels') {
    return `linear-gradient(to right, ${c} 0 14%, transparent 22% 78%, ${c} 86% 100%)`
  }
  if (props.maskStyle === 'arch') {
    return `radial-gradient(70% 95% at 50% 100%, transparent 62%, ${c} 63%)`
  }
  if (props.maskStyle === 'bars') {
    return `linear-gradient(to bottom, ${c} 0 12%, transparent 12% 88%, ${c} 88% 100%)`
  }
  if (props.maskStyle === 'focus') {
    return `linear-gradient(transparent 12%, ${c} 42% 58%, transparent 88%)`
  }
  if (props.maskStyle === 'circular') {
    return `radial-gradient(closest-side, transparent 55%, ${c} 100%)`
  }
  return ''
})
</script>
