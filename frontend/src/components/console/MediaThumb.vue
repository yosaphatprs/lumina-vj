<template>
  <img
    v-if="!procedural && src && !errored"
    :src="src"
    :alt="alt"
    draggable="false"
    loading="lazy"
    decoding="async"
    class="h-full w-full object-cover"
    :class="imgClass"
    @error="errored = true"
  />
  <video
    v-else-if="!procedural && videoSrc && !videoErrored"
    :src="videoSrc"
    muted
    playsinline
    preload="metadata"
    class="pointer-events-none h-full w-full object-cover"
    :class="imgClass"
    @error="videoErrored = true"
  />
  <div v-else class="starlight h-full w-full" :class="imgClass" />
</template>

<script setup>
import { ref, watch } from 'vue'

const props = defineProps({
  src: { type: String, default: '' },
  videoSrc: { type: String, default: '' },
  alt: { type: String, default: '' },
  procedural: { type: Boolean, default: false },
  imgClass: { type: String, default: '' }
})

const errored = ref(false)
const videoErrored = ref(false)

watch(() => props.src, () => {
  errored.value = false
})

watch(() => props.videoSrc, () => {
  videoErrored.value = false
})
</script>
