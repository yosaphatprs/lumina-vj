<template>
  <label class="block">
    <div v-if="label || formatted" class="mb-1.5 flex items-baseline justify-between gap-2">
      <span class="slider-label text-[12px] text-[#c4c1b9]">
        {{ label }}
        <span v-if="hint" class="ml-1.5 text-[#8e8c86]">{{ hint }}</span>
      </span>
      <span v-if="formatted !== ''" class="font-mono text-[11px] tabular-nums text-[#e5e0d8]">
        {{ formatted }}
      </span>
    </div>
    <span class="meter">
      <span aria-hidden="true" :style="{ width: `${percent}%` }" />
      <input
        type="range"
        class="c-range"
        :aria-label="label || 'Slider'"
        :min="min"
        :max="max"
        :step="step"
        :value="modelValue"
        @input="onInput"
      />
    </span>
  </label>
</template>

<script setup>
import { computed } from 'vue'

const props = defineProps({
  modelValue: { type: Number, required: true },
  min: { type: Number, default: 0 },
  max: { type: Number, default: 100 },
  step: { type: Number, default: 1 },
  label: { type: String, default: '' },
  hint: { type: String, default: '' },
  format: { type: Function, default: null }
})

const emit = defineEmits(['update:modelValue', 'change'])

const percent = computed(() => {
  const span = props.max - props.min
  if (span <= 0) return 0
  return Math.max(0, Math.min(100, ((props.modelValue - props.min) / span) * 100))
})

const formatted = computed(() => {
  if (!props.label && !props.format) return ''
  return props.format ? props.format(props.modelValue) : String(props.modelValue)
})

function onInput(e) {
  const v = Number(e.target.value)
  emit('update:modelValue', v)
  emit('change', v)
}
</script>
