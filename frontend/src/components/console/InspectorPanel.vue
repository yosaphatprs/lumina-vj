<template>
  <aside class="inspector flex min-h-0 flex-col">
    <!-- Lightweight Preview Monitor -->
    <section class="preview shrink-0">
      <button
        type="button"
        class="section-head w-full"
        :aria-pressed="monitor"
        @click="onToggleMonitor"
      >
        <h3>
          <Monitor />
          {{ testingAnim ? 'Uji animasi' : 'Pratinjau' }}
        </h3>
        <span class="flex items-center gap-2 text-[12px] text-[#8e8c86]">
          {{ monitor ? 'Monitor aktif' : 'Aktifkan monitor' }}
          <span class="console-switch" />
        </span>
      </button>

      <div
        ref="previewFrameRef"
        class="preview-frame relative aspect-video w-full bg-black [container-type:inline-size]"
        :class="!monitor && !testingAnim ? 'poster' : ''"
      >
        <!-- Live 3-Layer Video Compositor when Monitor is ON -->
        <DualDeckPlayer
          v-if="monitor"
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

        <!-- Dimmed Layer Stack Poster Preview (uses thumbnail with paused video fallback when Monitor is OFF) -->
        <div v-else class="absolute inset-0" :style="{ filter: `brightness(${state.dimmer})` }">
          <div
            class="absolute inset-0 transition-opacity"
            :style="{
              opacity: state.layer1Opacity,
              transitionDuration: `${state.crossfadeMs}ms`
            }"
          >
            <MediaThumb
              :src="thumbForUrl(state.activeVideo)"
              :video-src="state.activeVideo"
              :procedural="!state.activeVideo"
            />
            <div
              v-if="demoKey > 0"
              :key="demoKey"
              class="transition-demo absolute inset-0"
              :style="{
                background: 'radial-gradient(circle at 30% 40%, #ff923e66, #1a2448 60%, #05070d)',
                animation: `ly-fade ${state.crossfadeMs}ms ease-in-out 200ms reverse both`
              }"
              @animationend="demoKey = 0"
            />
          </div>

          <div
            v-if="state.layer2Video"
            class="pointer-events-none absolute inset-0"
            :style="{
              opacity: state.layer2Opacity,
              mixBlendMode: state.layer2Blend || 'screen'
            }"
          >
            <MediaThumb :src="thumbForUrl(state.layer2Video)" :video-src="state.layer2Video" />
          </div>
        </div>

        <ScreenMaskPreview :mask-style="state.maskStyle" :opacity="state.maskOpacity" />

        <!-- Scaled Lyric Preview -->
        <div
          v-if="previewVisible"
          class="pointer-events-none absolute inset-0 overflow-hidden"
        >
          <div
            class="absolute left-1/2 top-1/2 w-[1000px] h-[562.5px] -translate-x-1/2 -translate-y-1/2"
            :style="{ transform: `translate(-50%, -50%) scale(${previewScale})` }"
          >
            <KineticLyrics
              :text="previewText"
              :visible="true"
              :lyric-style="state.lyricStyle"
              :reveal-mode="monitor || testingAnim ? state.lyricReveal : 'static'"
              :reveal-unit="state.lyricRevealUnit"
              :animation="state.lyricAnimation"
              :anim-speed="state.lyricAnimSpeed"
              :exit-transition="monitor || testingAnim ? state.lyricExitTransition : 'cut'"
              :drift-mode="monitor || testingAnim ? state.lyricDriftMode : 'off'"
              :drift-amount="state.lyricDriftAmount"
              :trigger-id="state.lyricTriggerId + localReplayKey"
              :slide-uuid="state.proPresenterSlideUuid"
              :used-effect="state.lyricUsedEffect"
              :jitter-mode="monitor || testingAnim ? state.lyricJitterMode : 'off'"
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
          </div>
        </div>

        <!-- One-shot FX Preview (silky smooth attack/decay matching ShapingOverlay) -->
        <div
          v-if="previewFx"
          :key="previewFx.key"
          class="pointer-events-none absolute inset-0 overflow-hidden mix-blend-screen"
        >
          <div
            v-if="previewFx.type === 'flash'"
            class="absolute inset-0"
            style="background: radial-gradient(circle at 50% 50%, rgba(255,246,228,0.85), rgba(255,234,196,0.4) 45%, transparent 80%); animation: fx-flash 0.85s cubic-bezier(0.22, 1, 0.36, 1) both"
          />
          <div
            v-else-if="previewFx.type === 'sweep'"
            class="absolute inset-y-[-20%] w-[48%]"
            style="background: linear-gradient(90deg, transparent, rgba(255,238,202,0.22) 28%, rgba(255,248,232,0.68) 50%, rgba(255,238,202,0.22) 72%, transparent); animation: fx-sweep 1.05s cubic-bezier(0.37, 0, 0.63, 1) both"
          />
          <div
            v-else-if="previewFx.type === 'burst' || previewFx.type === 'flare'"
            class="absolute inset-0"
            style="background: radial-gradient(circle at 50% 50%, rgba(255,244,216,0.9), rgba(255,206,132,0.45) 26%, rgba(255,160,60,0.12) 55%, transparent 72%); animation: fx-flare 1.1s cubic-bezier(0.22, 1, 0.36, 1) both"
          />
          <div
            v-else-if="previewFx.type === 'cross'"
            class="absolute inset-0"
            style="animation: fx-cross 1.3s cubic-bezier(0.22, 1, 0.36, 1) both"
          >
            <div
              class="absolute inset-0"
              style="background: radial-gradient(circle at 50% 40%, rgba(255,242,212,0.45), transparent 46%)"
            />
            <div class="absolute left-1/2 top-[6%] h-[84%] w-[4%] -translate-x-1/2 rounded-full bg-[#fff4da]/70 blur-[6px]" />
            <div class="absolute left-[18%] top-[36%] h-[5%] w-[64%] rounded-full bg-[#fff4da]/70 blur-[6px]" />
          </div>
        </div>

        <div
          class="pointer-events-none absolute inset-0 bg-black transition-opacity duration-300"
          :style="{ opacity: state.blackout ? 1 : 0 }"
        />
      </div>
    </section>

    <!-- Inspector Tabs -->
    <section class="flex min-h-0 flex-1 flex-col overflow-hidden border-t border-[#262624]">
      <div class="c-tabs" role="tablist">
        <button
          v-for="t in tabs"
          :key="t.id"
          role="tab"
          type="button"
          :aria-selected="tab === t.id"
          @click="selectTab(t.id)"
        >
          {{ t.label }}
        </button>
      </div>

      <div id="inspector-content" class="scroll-thin min-h-0 flex-1 overflow-y-auto overscroll-contain">
        <!-- LIRIK TAB -->
        <template v-if="tab === 'lyrics'">
          <div class="inspector-group">
            <div class="mb-3 flex items-baseline justify-between gap-2">
              <h4 class="text-[#f2ede4]">{{ songTitle ? `Slide · ${songTitle}` : 'Slide contoh' }}</h4>
              <small>{{ activeSlides.length }} slide</small>
            </div>
            <div class="slides grid grid-cols-2 gap-2">
              <button
                v-for="(s, i) in activeSlides"
                :key="i"
                type="button"
                :aria-pressed="s === state.lyricText"
                :title="s.replace(/\*/g, '')"
                @click="$emit('send-lyric', s)"
              >
                <small>
                  <span>{{ String(i + 1).padStart(2, '0') }}</span>
                  <span v-if="s === state.lyricText">● Tayang</span>
                </small>
                <span class="line-clamp-2 whitespace-pre-line text-[12px]">
                  {{ s.replace(/\*/g, '') }}
                </span>
              </button>
            </div>
          </div>

          <div class="inspector-group">
            <div class="mb-3">
              <h4 class="text-[#f2ede4]">Lirik manual</h4>
              <p class="mt-0.5 text-[11px] text-[#8e8c86]">
                Gunakan <code class="font-mono text-[#e5e0d8]">*kata*</code> untuk menandai aksen.
              </p>
            </div>
            <textarea
              v-model="draft"
              rows="3"
              placeholder="Ketik lirik di sini..."
              class="w-full resize-none rounded-[4px] border border-[#262624] bg-[#191918] px-3 py-2 text-[13px] leading-relaxed text-[#f2ede4] outline-none placeholder:text-[#66645e]"
              @keydown.ctrl.enter.prevent="sendDraft"
              @keydown.meta.enter.prevent="sendDraft"
            />
            <div class="mt-2.5 flex gap-1.5">
              <button
                type="button"
                :disabled="!draft.trim()"
                class="flex h-9 flex-1 items-center justify-center gap-1.5 rounded-[4px] bg-[#f2ede4] text-[12px] font-semibold text-[#0a0a0a] hover:bg-[#e5e0d8] disabled:opacity-40"
                @click="sendDraft"
              >
                <Send :size="13" /> Tayangkan
                <span class="ml-1 font-mono text-[10px] opacity-60">Ctrl+Enter</span>
              </button>
              <button
                type="button"
                class="flex h-9 items-center gap-1.5 rounded-[4px] bg-[#1c1c1a] px-3 text-[12px] text-[#c4c1b9] hover:bg-[#222220]"
                @click="$emit('clear-lyric')"
              >
                <Eraser :size="13" /> Hapus
              </button>
            </div>
          </div>
        </template>

        <!-- ANIMASI TAB -->
        <div v-else-if="tab === 'anim'" class="motion-controls">
          <p v-if="animBlockedMsg" role="status" class="mb-3 rounded-[4px] bg-[#191918] px-2.5 py-2 text-[11px] text-[#e5e0d8]">
            {{ animBlockedMsg }}
          </p>

          <div class="flex items-center justify-between gap-3">
            <h4 class="text-[11px] font-semibold uppercase tracking-[0.08em] text-[#f2ede4]">Efek masuk</h4>
            <button
              type="button"
              class="motion-replay"
              :disabled="state.lyricReveal === 'static'"
              @click="replayAnim"
            >
              <RotateCcw :size="13" />
              Putar ulang
            </button>
          </div>

          <div class="effect-grid" role="group" aria-label="Efek masuk">
            <button
              v-for="ef in EFFECT_OPTIONS"
              :key="ef.value"
              type="button"
              :title="ef.hint"
              :aria-pressed="state.lyricReveal !== 'static' && state.lyricAnimation === ef.value"
              @click="pickEffect(ef.value)"
            >
              <span aria-hidden="true" class="effect-demo" :class="`demo-${ef.value}`">
                <span>A</span><span>a</span>
              </span>
              {{ ef.label }}
              <Check
                v-if="state.lyricReveal !== 'static' && state.lyricAnimation === ef.value"
                :size="13"
                class="effect-check"
              />
            </button>
          </div>

          <p class="motion-hint">
            {{
              state.lyricReveal === 'static'
                ? 'Mode statis aktif. Pilih efek untuk menyalakan animasi kembali.'
                : EFFECT_OPTIONS.find((e) => e.value === state.lyricAnimation)?.hint
            }}
            <span v-if="usingSample && !animBlockedMsg"> Menggunakan lirik contoh.</span>
          </p>

          <template v-if="state.lyricReveal !== 'static'">
            <div class="motion-choice" role="group" aria-label="Muncul per">
              <span>Muncul per</span>
              <div>
                <button
                  v-for="[u, label] in revealUnits"
                  :key="u"
                  type="button"
                  :aria-pressed="state.lyricRevealUnit === u"
                  @click="updateAndReplay({ lyricRevealUnit: u })"
                >
                  {{ label }}
                </button>
              </div>
            </div>

            <div class="motion-speed">
              <ConsoleSlider
                label="Kecepatan"
                :min="0.15"
                :max="2.5"
                :step="0.05"
                :model-value="Number(state.lyricAnimSpeed)"
                :format="(v) => `≈ ${estAnimSeconds(state.lyricAnimation, v)} detik`"
                @update:model-value="(v) => $emit('patch', { lyricAnimSpeed: v })"
                @change="scheduleLocalReplay"
              />
            </div>

            <div class="speed-stops">
              <button
                v-for="[sp, label] in speedStops"
                :key="sp"
                type="button"
                :aria-pressed="Math.abs(state.lyricAnimSpeed - sp) < 0.03"
                @click="updateAndReplay({ lyricAnimSpeed: sp })"
              >
                {{ label }}
              </button>
            </div>
          </template>

          <details class="motion-extra">
            <summary>
              Pengaturan lanjutan
              <ChevronDown :size="15" />
            </summary>

            <div class="motion-choice" role="group" aria-label="Urutan">
              <span>Urutan</span>
              <div>
                <button
                  v-for="[m, label] in revealModes"
                  :key="m"
                  type="button"
                  :aria-pressed="state.lyricReveal === m"
                  @click="updateAndReplay({ lyricReveal: m })"
                >
                  {{ label }}
                </button>
              </div>
            </div>

            <div class="motion-choice" role="group" aria-label="Gaya huruf">
              <span>Gaya huruf</span>
              <div>
                <button
                  v-for="[m, label] in styleModes"
                  :key="m"
                  type="button"
                  :aria-pressed="state.lyricStyle === m"
                  @click="updateAndReplay({ lyricStyle: m })"
                >
                  {{ label }}
                </button>
              </div>
            </div>
            <p v-if="state.lyricStyle === 'mix'" class="motion-hint -mt-1">
              Gunakan <code class="font-mono text-[#e5e0d8]">*kata*</code> untuk menampilkan font aksen.
            </p>

            <div class="motion-choice" role="group" aria-label="Pindah slide">
              <span>Pindah slide</span>
              <div class="choice-grid">
                <button
                  v-for="[m, label] in exitTransitionModes"
                  :key="m"
                  type="button"
                  :aria-pressed="(state.lyricExitTransition || 'cut') === m"
                  @click="updateAndReplay({ lyricExitTransition: m })"
                >
                  {{ label }}
                </button>
              </div>
            </div>

            <div class="motion-choice" role="group" aria-label="Gerak tahan">
              <span>Gerak tahan</span>
              <div>
                <button
                  v-for="[m, label] in driftModes"
                  :key="m"
                  type="button"
                  :aria-pressed="(state.lyricDriftMode || 'off') === m"
                  @click="updateAndReplay({ lyricDriftMode: m })"
                >
                  {{ label }}
                </button>
              </div>
            </div>

            <div v-if="state.lyricDriftMode && state.lyricDriftMode !== 'off'" class="motion-speed">
              <ConsoleSlider
                label="Kekuatan drift"
                :min="2"
                :max="25"
                :step="1"
                :model-value="Math.round((state.lyricDriftAmount ?? 0.1) * 100)"
                :format="(v) => `${v}%`"
                @update:model-value="(v) => $emit('patch', { lyricDriftAmount: v / 100 })"
              />
            </div>

            <div class="motion-choice" role="group" aria-label="Gerak teks">
              <span>Gerak teks</span>
              <div class="choice-grid">
                <button
                  v-for="[m, label] in jitterModes"
                  :key="m"
                  type="button"
                  :aria-pressed="state.lyricJitterMode === m"
                  @click="$emit('patch', { lyricJitterMode: m })"
                >
                  {{ label }}
                </button>
              </div>
            </div>

            <div v-if="state.lyricJitterMode !== 'off'" class="motion-speed">
              <ConsoleSlider
                label="Amplitudo pindah"
                :min="0.5"
                :max="16"
                :step="0.5"
                :model-value="Number(state.lyricJitterAmp ?? 3)"
                :format="(v) => `${v.toFixed(1)} px`"
                @update:model-value="(v) => $emit('patch', { lyricJitterAmp: v })"
              />
            </div>

            <div v-if="state.lyricJitterMode === 'shake'" class="motion-speed">
              <ConsoleSlider
                label="Kecepatan goyang"
                :min="0.2"
                :max="3.0"
                :step="0.1"
                :model-value="Number(state.lyricShakeSpeed ?? 1.0)"
                :format="(v) => `${v.toFixed(1)}x`"
                @update:model-value="(v) => $emit('patch', { lyricShakeSpeed: v })"
              />
            </div>

            <div v-if="state.lyricJitterMode === 'fps'" class="motion-speed">
              <ConsoleSlider
                label="Laju getaran"
                :min="3"
                :max="12"
                :step="1"
                :model-value="Number(state.lyricJitterFps)"
                :format="(v) => `${v} fps`"
                @update:model-value="(v) => $emit('patch', { lyricJitterFps: v })"
              />
            </div>
          </details>
        </div>

        <!-- FONT TAB -->
        <template v-else-if="tab === 'font'">
          <div class="inspector-group space-y-3">
            <div class="flex items-start justify-between gap-2">
              <div>
                <h4 class="text-[#f2ede4]">Font lokal</h4>
                <p class="mt-0.5 text-[11px] text-[#8e8c86]">
                  Diambil dari folder <code class="font-mono">./fonts</code> (100% offline).
                </p>
              </div>
              <button
                type="button"
                class="flex h-7 items-center gap-1 rounded-[4px] bg-[#1c1c1a] px-2 text-[11px] text-[#c4c1b9] hover:bg-[#222220]"
                @click="$emit('reload-fonts')"
              >
                <RefreshCw :size="12" /> Muat ulang
              </button>
            </div>

            <div
              v-for="row in fontRows"
              :key="row.field"
              class="rounded-[6px] border border-[#262624] bg-[#191918] p-3"
            >
              <div class="mb-2 flex items-baseline justify-between gap-2">
                <span class="text-[12px] text-[#c4c1b9]">{{ row.label }}</span>
                <span
                  class="truncate pl-3 text-[18px] leading-none text-[#f2ede4]"
                  :style="{
                    fontFamily: state[row.field] ? `'${state[row.field]}', sans-serif` : 'inherit',
                    fontWeight: state[row.weightField],
                    fontStyle: state[row.italicField] ? 'italic' : 'normal'
                  }"
                >
                  Haleluya
                </span>
              </div>
              <div class="flex gap-1.5">
                <select
                  class="c-select min-w-0 flex-1"
                  :value="state[row.field]"
                  @change="(e) => $emit('patch', { [row.field]: e.target.value })"
                >
                  <option value="">System Default</option>
                  <option v-for="f in fontFamilies" :key="f.family" :value="f.family">
                    {{ f.family }}
                  </option>
                </select>
                <select
                  class="c-select w-[68px]"
                  :value="String(state[row.weightField])"
                  @change="(e) => $emit('patch', { [row.weightField]: Number(e.target.value) })"
                >
                  <option v-for="w in FONT_WEIGHTS" :key="w" :value="String(w)">
                    {{ w }}
                  </option>
                </select>
                <button
                  type="button"
                  :aria-pressed="Boolean(state[row.italicField])"
                  title="Miring (italic)"
                  class="h-8 w-8 shrink-0 rounded-[4px] font-serif text-[14px] italic"
                  :class="
                    state[row.italicField]
                      ? 'bg-[var(--choice)] text-[#0a0a0a]'
                      : 'border border-[#262624] bg-[#222220] text-[#c4c1b9]'
                  "
                  @click="$emit('patch', { [row.italicField]: !state[row.italicField] })"
                >
                  I
                </button>
              </div>
            </div>

            <ConsoleSlider
              label="Ukuran teks"
              :min="60"
              :max="150"
              :step="5"
              :model-value="Math.round(state.lyricScale * 100)"
              :format="(v) => `${v}%`"
              @update:model-value="(v) => $emit('patch', { lyricScale: v / 100 })"
            />
          </div>

          <div class="inspector-group space-y-3">
            <h4 class="text-[#f2ede4]">Tekstur &amp; Gaya</h4>
            <ConsoleToggle
              :model-value="Boolean(state.lyricUppercase)"
              label="Huruf kapital semua"
              hint="Ubah teks menjadi HURUF BESAR. Mati = ikuti huruf asli."
              @update:model-value="(v) => $emit('patch', { lyricUppercase: v })"
            />
            <ConsoleToggle
              :model-value="Boolean(state.lyricUsedEffect)"
              label="Tepi huruf usang"
              hint="Efek roughen/grit seperti cetakan film lama."
              @update:model-value="(v) => $emit('patch', { lyricUsedEffect: v })"
            />
          </div>

          <div class="inspector-group space-y-3">
            <h4 class="text-[#f2ede4]">Latar lirik</h4>
            <div class="motion-choice !my-0" role="group" aria-label="Latar lirik">
              <span>Mode</span>
              <div>
                <button
                  v-for="[m, label] in bgModes"
                  :key="m"
                  type="button"
                  :aria-pressed="(state.lyricBgMode || 'none') === m"
                  @click="$emit('patch', { lyricBgMode: m })"
                >
                  {{ label }}
                </button>
              </div>
            </div>

            <template v-if="state.lyricBgMode && state.lyricBgMode !== 'none'">
              <ConsoleSlider
                label="Opasitas latar"
                :min="5"
                :max="90"
                :step="5"
                :model-value="Math.round((state.lyricBgOpacity ?? 0.38) * 100)"
                :format="(v) => `${v}%`"
                @update:model-value="(v) => $emit('patch', { lyricBgOpacity: v / 100 })"
              />
              <ConsoleSlider
                v-if="state.lyricBgMode === 'glass'"
                label="Blur kaca"
                :min="0"
                :max="36"
                :step="2"
                :model-value="Number(state.lyricBgBlur ?? 16)"
                :format="(v) => `${v} px`"
                @update:model-value="(v) => $emit('patch', { lyricBgBlur: v })"
              />
              <ConsoleSlider
                label="Sudut kartu"
                :min="0"
                :max="40"
                :step="2"
                :model-value="Number(state.lyricBgRadius ?? 20)"
                :format="(v) => `${v} px`"
                @update:model-value="(v) => $emit('patch', { lyricBgRadius: v })"
              />
            </template>
          </div>
        </template>

        <!-- LAYAR TAB -->
        <div v-else-if="tab === 'screen'" class="motion-controls screen-controls">
          <p v-if="screenNotice" role="status" class="mb-3 rounded-[4px] bg-[#191918] px-2.5 py-2 text-[11px] text-[#e5e0d8]">
            {{ screenNotice }}
          </p>

          <div class="flex items-center justify-between gap-2">
            <h4 class="text-[11px] font-semibold uppercase tracking-[0.08em] text-[#f2ede4]">Bingkai layar</h4>
            <button
              v-if="presetLook"
              type="button"
              class="motion-replay"
              :disabled="!screenChangedFromPreset"
              title="Kembalikan pengaturan layar ke preset aktif"
              @click="resetScreenToPreset"
            >
              <RotateCcw :size="13" />
              Ikuti preset
            </button>
          </div>

          <div class="effect-grid frame-grid" role="group" aria-label="Bingkai layar">
            <button
              v-for="fr in FRAME_OPTIONS"
              :key="fr.value"
              type="button"
              :aria-pressed="state.maskStyle === fr.value"
              :title="fr.hint"
              @click="pickFrame(fr.value)"
            >
              <span class="frame-sample" aria-hidden="true">
                <MediaThumb :src="thumbForUrl(state.activeVideo)" :procedural="!state.activeVideo" />
                <ScreenMaskPreview :mask-style="fr.value" :opacity="0.85" />
              </span>
              {{ fr.label }}
              <Check v-if="state.maskStyle === fr.value" :size="15" class="effect-check" />
            </button>
          </div>

          <p class="motion-hint">
            {{ FRAME_OPTIONS.find((f) => f.value === state.maskStyle)?.hint }}
          </p>

          <div v-if="state.maskStyle !== 'none'" class="motion-speed">
            <ConsoleSlider
              label="Kegelapan bingkai"
              :min="0"
              :max="100"
              :step="5"
              :model-value="Math.round(state.maskOpacity * 100)"
              :format="(v) => `${v}%`"
              @update:model-value="(v) => $emit('patch', { maskOpacity: v / 100 })"
            />
          </div>

          <div class="motion-speed">
            <ConsoleSlider
              label="Kecerahan latar"
              :min="10"
              :max="100"
              :step="5"
              :model-value="Math.round(state.dimmer * 100)"
              :format="(v) => `${v}%`"
              @update:model-value="(v) => $emit('patch', { dimmer: v / 100 })"
            />
          </div>

          <div class="speed-stops">
            <button
              v-for="[d, label] in dimmerStops"
              :key="d"
              type="button"
              :aria-pressed="Math.abs(state.dimmer * 100 - d) < 3"
              @click="$emit('patch', { dimmer: d / 100 })"
            >
              {{ label }}
            </button>
          </div>

          <details class="motion-extra">
            <summary>
              Transisi latar
              <span class="flex items-center gap-2 font-normal text-[#8e8c86]">
                {{ (state.crossfadeMs / 1000).toLocaleString('id-ID') }} detik
                <ChevronDown :size="15" />
              </span>
            </summary>
            <p class="motion-hint mt-2">
              Atur lama perpindahan saat klip dasar (L1) berganti. Lirik tidak ikut memudar.
            </p>
            <div class="motion-speed">
              <ConsoleSlider
                label="Durasi"
                :min="100"
                :max="2000"
                :step="50"
                :model-value="Number(state.crossfadeMs)"
                :format="(v) => `${v} ms`"
                @update:model-value="(v) => $emit('patch', { crossfadeMs: v })"
              />
            </div>
            <div class="speed-stops">
              <button
                v-for="[ms, label] in crossfadeStops"
                :key="ms"
                type="button"
                :aria-pressed="Number(state.crossfadeMs) === ms"
                @click="$emit('patch', { crossfadeMs: ms })"
              >
                {{ label }}
              </button>
            </div>
            <button
              type="button"
              :disabled="Boolean(screenNotice)"
              class="motion-replay mt-3"
              @click="demoKey++"
            >
              <Play :size="12" /> Uji transisi di pratinjau
            </button>
          </details>
        </div>

        <!-- RITME & FX TAB -->
        <template v-else-if="tab === 'rhythm'">
          <div class="inspector-group space-y-3.5">
            <div>
              <h4 class="text-[#f2ede4]">Tempo (BPM)</h4>
              <p class="mt-0.5 text-[11px] text-[#8e8c86]">Kecepatan putar video menyesuaikan tempo lagu.</p>
            </div>

            <div class="grid grid-cols-2 gap-2">
              <label class="rounded-[6px] border border-[#262624] bg-[#191918] px-3 py-2">
                <span class="block text-[11px] text-[#8e8c86]">BPM klip</span>
                <input
                  type="number"
                  min="40"
                  max="240"
                  :value="state.baseBpm"
                  class="w-full bg-transparent font-mono text-[22px] font-medium tabular-nums text-[#f2ede4] outline-none"
                  @change="(e) => $emit('patch', { baseBpm: clampBpm(e.target.value) })"
                />
              </label>
              <label class="rounded-[6px] border border-[#262624] bg-[#191918] px-3 py-2">
                <span class="block text-[11px] text-[#8e8c86]">BPM lagu</span>
                <input
                  type="number"
                  min="40"
                  max="240"
                  :value="state.targetBpm"
                  class="w-full bg-transparent font-mono text-[22px] font-medium tabular-nums text-[#ff923e] outline-none"
                  @change="(e) => $emit('patch', { targetBpm: clampBpm(e.target.value) })"
                />
              </label>
            </div>

            <div class="flex items-center gap-1.5">
              <button
                v-for="d in [-5, -1, 1, 5]"
                :key="d"
                type="button"
                class="h-8 flex-1 rounded-[4px] bg-[#1c1c1a] font-mono text-[12px] text-[#c4c1b9] hover:bg-[#222220]"
                @click="$emit('nudge-bpm', d)"
              >
                {{ d > 0 ? `+${d}` : d }}
              </button>
              <span
                class="ml-1 rounded-[4px] bg-[#222220] px-2 py-1.5 font-mono text-[11px] tabular-nums text-[#e5e0d8]"
                title="Rasio kecepatan video"
              >
                {{ playbackRate }}x
              </span>
            </div>

            <button
              :key="tapPulse"
              type="button"
              class="flex h-14 w-full flex-col items-center justify-center rounded-[6px] border border-[#454540] bg-[#222220] text-[#f2ede4] hover:bg-[#2a2a27]"
              :style="tapPulse ? { animation: 'tap-pulse 0.35s ease-out' } : undefined"
              @click="$emit('tap')"
            >
              <span class="text-[13px] font-semibold tracking-wide">TAP TEMPO</span>
              <span class="mt-0.5 flex items-center gap-1 text-[10px] text-[#a6a39c]">
                Ketuk mengikuti tempo lagu, atau tekan
                <kbd class="inline-flex h-[16px] items-center rounded border border-[#262624] bg-[#1c1c1a] px-1 font-mono text-[9px]">SPACE</kbd>
              </span>
            </button>
          </div>

          <div class="inspector-group space-y-3">
            <div>
              <h4 class="text-[#f2ede4]">Efek kilat</h4>
              <p class="mt-0.5 text-[11px] text-[#8e8c86]">Efek sekali tekan di atas layar output.</p>
            </div>
            <div class="grid grid-cols-4 gap-1.5">
              <button
                v-for="pad in fxPads"
                :key="pad.id"
                type="button"
                class="flex aspect-square flex-col items-center justify-center gap-1.5 rounded-[6px] border transition-colors"
                :class="
                  activeFx === pad.id
                    ? 'border-[#965328] bg-[#2c1e14] text-[#ff923e]'
                    : 'border-[#262624] bg-[#191918] text-[#c4c1b9] hover:bg-[#222220]'
                "
                @click="fireFx(pad.id)"
              >
                <component :is="pad.icon" :size="16" />
                <span class="text-[11px] font-medium">{{ pad.label }}</span>
                <kbd class="inline-flex h-[16px] min-w-[16px] items-center justify-center rounded border border-[#262624] bg-[#1c1c1a] px-1 font-mono text-[9px] text-[#8e8c86]">
                  {{ pad.key }}
                </kbd>
              </button>
            </div>
          </div>
        </template>
      </div>
    </section>
  </aside>
</template>

<script setup>
import { computed, onMounted, onUnmounted, ref } from 'vue'
import {
  Check,
  ChevronDown,
  Eraser,
  Monitor,
  Play,
  Plus,
  RefreshCw,
  RotateCcw,
  Send,
  SunMedium,
  Wind,
  Zap
} from 'lucide-vue-next'
import {
  EFFECT_OPTIONS,
  FONT_WEIGHTS,
  FRAME_OPTIONS,
  estAnimSeconds
} from '../../lib/consolePresets'
import DualDeckPlayer from '../DualDeckPlayer.vue'
import KineticLyrics from '../KineticLyrics.vue'
import ConsoleSlider from './ConsoleSlider.vue'
import ConsoleToggle from './ConsoleToggle.vue'
import MediaThumb from './MediaThumb.vue'
import ScreenMaskPreview from './ScreenMaskPreview.vue'

const props = defineProps({
  state: { type: Object, required: true },
  presetLook: { type: Object, default: null },
  mediaList: { type: Array, default: () => [] },
  fontFamilies: { type: Array, default: () => [] },
  slides: { type: Array, default: () => [] },
  songTitle: { type: String, default: '' },
  monitor: { type: Boolean, default: false },
  tapPulse: { type: Number, default: 0 },
  activeFx: { type: String, default: '' },
  previewFx: { type: Object, default: null }
})

const emit = defineEmits([
  'patch',
  'toggle-monitor',
  'send-lyric',
  'clear-lyric',
  'replay-lyric',
  'reload-fonts',
  'tap',
  'nudge-bpm',
  'fx'
])

const tab = ref('anim')
const draft = ref('Kau layak *dipuji*\nKau layak *disembah*')
const demoKey = ref(0)
const localReplayKey = ref(0)
const previewFrameRef = ref(null)
const previewScale = ref(0.34)
let previewObserver = null

const tabs = [
  { id: 'lyrics', label: 'Lirik' },
  { id: 'anim', label: 'Animasi' },
  { id: 'font', label: 'Font' },
  { id: 'screen', label: 'Layar' },
  { id: 'rhythm', label: 'Ritme & FX' }
]

const revealUnits = [
  ['letter', 'Huruf'],
  ['word', 'Kata'],
  ['line', 'Baris']
]
const speedStops = [
  [0.25, 'Pelan'],
  [1, 'Normal'],
  [2, 'Cepat']
]
const revealModes = [
  ['sequential', 'Berurutan'],
  ['random', 'Acak'],
  ['static', 'Langsung']
]
const styleModes = [
  ['clean', 'Simpel'],
  ['mix', 'Aksen'],
  ['retro', 'Retro']
]
const exitTransitionModes = [
  ['cut', 'Potong'],
  ['push-up', 'Dorong naik'],
  ['recede', 'Mundur kabur'],
  ['crossfade', 'Pudar silang']
]
const driftModes = [
  ['off', 'Mati'],
  ['zoom-out', 'Zoom Out'],
  ['zoom-in', 'Zoom In']
]
const bgModes = [
  ['none', 'Mati'],
  ['solid', 'Gelap'],
  ['glass', 'Kaca']
]
const jitterModes = [
  ['off', 'Diam'],
  ['shake', 'Kamera halus'],
  ['fps', 'Getar'],
  ['bpm', 'Ikuti tempo']
]
const dimmerStops = [
  [35, 'Redup'],
  [65, 'Sedang'],
  [100, 'Terang']
]
const crossfadeStops = [
  [250, 'Cepat'],
  [800, 'Normal'],
  [1600, 'Lambat']
]
const fontRows = [
  { label: 'Font utama', field: 'lyricMainFont', weightField: 'lyricMainWeight', italicField: 'lyricMainItalic' },
  { label: 'Font aksen', field: 'lyricAccentFont', weightField: 'lyricAccentWeight', italicField: 'lyricAccentItalic' }
]
const fxPads = [
  { id: 'flash', label: 'Flash', key: 'Q', icon: Zap },
  { id: 'sweep', label: 'Sweep', key: 'W', icon: Wind },
  { id: 'burst', label: 'Flare', key: 'E', icon: SunMedium },
  { id: 'cross', label: 'Cross', key: 'R', icon: Plus }
]

const fallbackSlides = [
  'Malam *Kudus* sunyi senyap\nDunia terlelap',
  'A thousand generations\nfalling down in *Worship*',
  'You will always be\n*Holy* Forever',
  'Damai dan sejahtera\nTurun dalam *Dunia*'
]

const activeSlides = computed(() => (props.slides.length ? props.slides : fallbackSlides))
const testingAnim = computed(() => tab.value === 'anim' && !props.monitor)
const usingSample = computed(() => testingAnim.value && !String(props.state.lyricText || '').trim())
const previewText = computed(() =>
  usingSample.value ? 'Malam kudus,\n*sunyi senyap*' : props.state.lyricText || ''
)
const previewVisible = computed(() => {
  if (props.state.blackout || !props.state.lyricVisible) return false
  return Boolean(previewText.value.trim())
})

const playbackRate = computed(() => {
  const base = Math.max(1, Number(props.state.baseBpm) || 100)
  return (Number(props.state.targetBpm || 100) / base).toFixed(2)
})

const animBlockedMsg = computed(() => {
  if (props.state.blackout) return 'Blackout aktif. Matikan Blackout untuk melihat pratinjau.'
  if (!props.state.lyricVisible) return 'Lirik disembunyikan. Klik Tampilkan lirik untuk melihat efek.'
  if (props.state.lyricReveal === 'static') return 'Lirik statis aktif. Tekan P untuk mengaktifkan animasi kembali.'
  return ''
})

const screenNotice = computed(() => {
  if (props.state.blackout) return 'Blackout aktif. Pratinjau tetap hitam hingga Blackout dimatikan.'
  if (props.state.layer1Opacity <= 0.01) return 'Opasitas L1 sedang 0%. Naikkan opasitas L1 untuk melihat latar.'
  return ''
})

const screenChangedFromPreset = computed(() => {
  if (!props.presetLook) return false
  return (
    props.state.maskStyle !== props.presetLook.maskStyle ||
    Math.abs(props.state.maskOpacity - props.presetLook.maskOpacity) > 0.01 ||
    Math.abs(props.state.dimmer - props.presetLook.dimmer) > 0.01 ||
    Number(props.state.crossfadeMs) !== Number(props.presetLook.crossfadeMs)
  )
})

function thumbForUrl(url) {
  if (!url) return ''
  return props.mediaList.find((m) => m.url === url)?.thumbUrl || ''
}

function selectTab(next) {
  demoKey.value = 0
  tab.value = next
}

function onToggleMonitor() {
  demoKey.value = 0
  emit('toggle-monitor')
}

function sendDraft() {
  if (!draft.value.trim()) return
  emit('send-lyric', draft.value)
}

function replayAnim() {
  localReplayKey.value++
  emit('replay-lyric')
}

function scheduleLocalReplay() {
  localReplayKey.value++
}

function pickEffect(anim) {
  const patch = { lyricAnimation: anim }
  if (props.state.lyricReveal === 'static') {
    patch.lyricReveal = 'sequential'
  }
  if (anim === 'blur' && props.state.lyricRevealUnit !== 'letter') {
    patch.lyricRevealUnit = 'letter'
  }
  emit('patch', patch)
  replayAnim()
}

function updateAndReplay(patch) {
  emit('patch', patch)
  replayAnim()
}

function pickFrame(maskStyle) {
  demoKey.value = 0
  const patch = { maskStyle }
  if (maskStyle !== 'none' && props.state.maskOpacity <= 0.01) {
    patch.maskOpacity = 0.6
  }
  emit('patch', patch)
}

function resetScreenToPreset() {
  if (!props.presetLook) return
  emit('patch', {
    maskStyle: props.presetLook.maskStyle,
    maskOpacity: props.presetLook.maskOpacity,
    dimmer: props.presetLook.dimmer,
    crossfadeMs: props.presetLook.crossfadeMs
  })
}

function clampBpm(raw) {
  const n = Number(raw) || 100
  return Math.max(40, Math.min(240, Math.round(n)))
}

function fireFx(effect) {
  emit('fx', effect)
}

function updatePreviewScale() {
  const el = previewFrameRef.value
  if (!el) return
  const w = el.clientWidth || 340
  previewScale.value = Math.max(0.18, Math.min(1, w / 1000))
}

onMounted(() => {
  updatePreviewScale()
  if (typeof ResizeObserver !== 'undefined' && previewFrameRef.value) {
    previewObserver = new ResizeObserver(updatePreviewScale)
    previewObserver.observe(previewFrameRef.value)
  }
})

onUnmounted(() => {
  previewObserver?.disconnect()
})
</script>
