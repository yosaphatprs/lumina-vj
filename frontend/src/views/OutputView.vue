<template>
  <div class="relative h-screen w-screen overflow-hidden bg-black cursor-none">
    <!-- 3-Layer Resolume-Style Video Compositor (L1 Base, L2 Overlay, L3 FX Once) -->
    <DualDeckPlayer
      :active-video="state.activeVideo"
      :layer1-opacity="state.layer1Opacity"
      :layer2-video="state.layer2Video"
      :layer2-opacity="state.layer2Opacity"
      :layer2-blend="state.layer2Blend"
      :layer3-video="state.layer3Video"
      :layer3-opacity="state.layer3Opacity"
      :layer3-blend="state.layer3Blend"
      :layer3-trigger-id="state.layer3TriggerId"
      :base-bpm="state.baseBpm"
      :target-bpm="state.targetBpm"
      :crossfade-ms="state.crossfadeMs"
      :dimmer="state.dimmer"
    />

    <!-- Shaping Mask & FX Hits -->
    <ShapingOverlay
      ref="overlayRef"
      :mask-style="state.maskStyle"
      :mask-opacity="state.maskOpacity"
      :target-bpm="state.targetBpm"
    />

    <!-- Retro Kinetic Lyrics -->
    <KineticLyrics
      :text="state.lyricText"
      :visible="state.lyricVisible"
      :lyric-style="state.lyricStyle"
      :reveal-mode="state.lyricReveal"
      :reveal-unit="state.lyricRevealUnit"
      :animation="state.lyricAnimation"
      :anim-speed="state.lyricAnimSpeed"
      :exit-transition="state.lyricExitTransition"
      :drift-mode="state.lyricDriftMode"
      :drift-amount="state.lyricDriftAmount"
      :trigger-id="state.lyricTriggerId"
      :slide-uuid="state.proPresenterSlideUuid"
      :used-effect="state.lyricUsedEffect"
      :jitter-mode="state.lyricJitterMode"
      :jitter-fps="state.lyricJitterFps"
      :jitter-amp="state.lyricJitterAmp"
      :shake-speed="state.lyricShakeSpeed"
      :target-bpm="state.targetBpm"
      :scale="state.lyricScale"
      :main-font="state.lyricMainFont"
      :accent-font="state.lyricAccentFont"
      :main-italic="state.lyricMainItalic"
      :main-weight="state.lyricMainWeight"
      :accent-italic="state.lyricAccentItalic"
      :accent-weight="state.lyricAccentWeight"
      :uppercase="state.lyricUppercase"
      :bg-mode="state.lyricBgMode"
      :bg-opacity="state.lyricBgOpacity"
      :bg-blur="state.lyricBgBlur"
      :bg-radius="state.lyricBgRadius"
    />

    <!-- Master Blackout Curtain -->
    <div
      class="pointer-events-none absolute inset-0 bg-black transition-opacity duration-500"
      :style="{ opacity: state.blackout ? 1 : 0 }"
    />
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useVjSocket } from '../composables/useVjSocket'
import { useLocalFonts } from '../composables/useLocalFonts'
import DualDeckPlayer from '../components/DualDeckPlayer.vue'
import ShapingOverlay from '../components/ShapingOverlay.vue'
import KineticLyrics from '../components/KineticLyrics.vue'

const overlayRef = ref(null)
const { loadLocalFonts } = useLocalFonts()

const { state } = useVjSocket((fx) => {
  overlayRef.value?.triggerHit(fx.effect, fx.intensity ?? 1.0)
})

onMounted(() => {
  loadLocalFonts()
})
</script>
