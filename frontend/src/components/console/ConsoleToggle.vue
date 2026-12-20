<template>
  <button
    type="button"
    role="switch"
    :aria-checked="modelValue"
    class="flex w-full items-center justify-between gap-3 py-1 text-left"
    @click="$emit('update:modelValue', !modelValue)"
  >
    <span>
      <span class="block text-[12px] text-[#e5e0d8]">{{ label }}</span>
      <span v-if="hint" class="block text-[11px] leading-snug text-[#8e8c86]">{{ hint }}</span>
    </span>
    <span
      class="relative h-[18px] w-8 shrink-0 rounded-full transition-colors"
      :style="{ background: modelValue ? 'var(--choice-border)' : '#2a2a27' }"
    >
      <span
        class="absolute top-[2px] h-[14px] w-[14px] rounded-full bg-[#f2ede4] transition-all"
        :class="modelValue ? 'left-[16px]' : 'left-[2px]'"
      />
    </span>
  </button>
</template>

<script setup>
defineProps({
  modelValue: { type: Boolean, default: false },
  label: { type: String, required: true },
  hint: { type: String, default: '' }
})

defineEmits(['update:modelValue'])
</script>
