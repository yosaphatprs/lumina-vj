<template>
  <div class="relative h-screen w-screen overflow-hidden bg-black cursor-none">
    <!-- Layer 1: Dual-Deck Video / Procedural Ambient -->
    <DualDeckPlayer
      :active-video="state.activeVideo"
      :base-bpm="state.baseBpm"
      :target-bpm="state.targetBpm"
      :crossfade-ms="state.crossfadeMs"
      :dimmer="state.dimmer"
    />

    <!-- Layer 2: Shaping Mask & FX Hits -->
    <ShapingOverlay
      ref="overlayRef"
      :mask-style="state.maskStyle"
      :mask-opacity="state.maskOpacity"
      :target-bpm="state.targetBpm"
    />

    <!-- Layer 3: Retro Kinetic Lyrics -->
    <KineticLyrics
      :text="state.lyricText"
      :visible="state.lyricVisible"
      :lyric-style="state.lyricStyle"
      :reveal-mode="state.lyricReveal"
      :used-effect="state.lyricUsedEffect"
      :jitter-mode="state.lyricJitterMode"
      :jitter-fps="state.lyricJitterFps"
      :target-bpm="state.targetBpm"
      :scale="state.lyricScale"
    />

    <!-- Master Blackout Curtain -->
    <div
      class="pointer-events-none absolute inset-0 bg-black transition-opacity duration-500"
      :style="{ opacity: state.blackout ? 1 : 0 }"
    />
  </div>
</template>

<script setup>
import { ref } from 'vue'
import { useVjSocket } from '../composables/useVjSocket'
import DualDeckPlayer from '../components/DualDeckPlayer.vue'
import ShapingOverlay from '../components/ShapingOverlay.vue'
import KineticLyrics from '../components/KineticLyrics.vue'

const overlayRef = ref(null)

const { state } = useVjSocket((fx) => {
  overlayRef.value?.triggerHit(fx.effect, fx.intensity ?? 1.0)
})
</script>
