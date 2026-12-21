export const LAYER_META = {
  1: { id: 1, key: 'L1', name: 'Dasar', hint: 'Latar utama, selalu tayang', shortcut: '1' },
  2: { id: 2, key: 'L2', name: 'Overlay', hint: 'Video berulang di atas latar', shortcut: '2' },
  3: { id: 3, key: 'L3', name: 'Efek Sekali', hint: 'Diputar sekali lalu hilang', shortcut: '3' }
}

export const BLENDS = [
  { value: 'screen', label: 'Screen' },
  { value: 'lighten', label: 'Lighten' },
  { value: 'plus-lighter', label: 'Add' },
  { value: 'overlay', label: 'Overlay' },
  { value: 'multiply', label: 'Multiply' },
  { value: 'color-dodge', label: 'Dodge' },
  { value: 'hard-light', label: 'Hard Lt' },
  { value: 'normal', label: 'Normal' }
]

export const EFFECT_OPTIONS = [
  { value: 'fade', label: 'Pudar', hint: 'Teks perlahan muncul dari transparan.' },
  { value: 'blur', label: 'Fokus', hint: 'Teks yang semula kabur menjadi tajam.' },
  { value: 'slide-up', label: 'Geser naik', hint: 'Teks naik perlahan dari bawah.' },
  { value: 'zoom', label: 'Zoom', hint: 'Teks besar mengecil ke ukuran aslinya.' },
  { value: 'typewriter', label: 'Ketik', hint: 'Teks muncul bertahap seperti sedang diketik.' },
  { value: 'choppy', label: 'Patah-patah', hint: 'Teks muncul dengan gerakan terputus seperti film lama.' }
]

export const FRAME_OPTIONS = [
  { value: 'none', label: 'Tanpa bingkai', hint: 'Seluruh latar terlihat tanpa tambahan bayangan.' },
  { value: 'focus', label: 'Fokus lirik', hint: 'Bagian tengah lebih gelap agar lirik putih mudah dibaca.' },
  { value: 'vertical-panels', label: 'Sisi gelap', hint: 'Sisi kiri dan kanan lebih gelap, bagian tengah tetap terang.' },
  { value: 'arch', label: 'Lengkung', hint: 'Bagian atas membentuk lengkungan seperti jendela.' },
  { value: 'bars', label: 'Sinema', hint: 'Pita gelap di atas dan bawah memberi kesan layar lebar.' },
  { value: 'circular', label: 'Vinyet', hint: 'Tepi layar menggelap perlahan ke arah sudut.' }
]

export const FONT_WEIGHTS = [300, 400, 500, 600, 700, 800, 900]

export const SECTION_LABELS = ['Intro', 'Verse', 'Chorus', 'Bridge', 'Ending', 'Outro']

export const ANIM_BASE_TIMING = {
  choppy: { char: 150, reveal: 160 },
  fade: { char: 420, reveal: 280 },
  'slide-up': { char: 280, reveal: 160 },
  zoom: { char: 260, reveal: 160 },
  blur: { char: 280, reveal: 520 },
  typewriter: { char: 50, reveal: 240 }
}

export function extractLook(state) {
  return {
    activeVideo: state.activeVideo || '',
    layer1Opacity: Number(state.layer1Opacity ?? 1),
    layer2Video: state.layer2Video || '',
    layer2Opacity: Number(state.layer2Opacity ?? 0.75),
    layer2Blend: state.layer2Blend || 'screen',
    layer3Blend: state.layer3Blend || 'screen',
    layer3Opacity: Number(state.layer3Opacity ?? 1),
    crossfadeMs: Number(state.crossfadeMs ?? 800),
    baseBpm: Number(state.baseBpm ?? 100),
    targetBpm: Number(state.targetBpm ?? 100),
    maskStyle: state.maskStyle || 'none',
    maskOpacity: Number(state.maskOpacity ?? 0.6),
    dimmer: Number(state.dimmer ?? 0.8),
    lyricStyle: state.lyricStyle || 'clean',
    lyricReveal: state.lyricReveal || 'sequential',
    lyricRevealUnit: state.lyricRevealUnit || 'letter',
    lyricAnimation: state.lyricAnimation || 'fade',
    lyricAnimSpeed: Number(state.lyricAnimSpeed ?? 1),
    lyricExitTransition: state.lyricExitTransition || 'cut',
    lyricDriftMode: state.lyricDriftMode || 'off',
    lyricDriftAmount: Number(state.lyricDriftAmount ?? 0.10),
    lyricMainFont: state.lyricMainFont || '',
    lyricMainWeight: Number(state.lyricMainWeight ?? 600),
    lyricMainItalic: Boolean(state.lyricMainItalic),
    lyricAccentFont: state.lyricAccentFont || '',
    lyricAccentWeight: Number(state.lyricAccentWeight ?? 400),
    lyricAccentItalic: Boolean(state.lyricAccentItalic),
    lyricUsedEffect: Boolean(state.lyricUsedEffect),
    lyricJitterMode: state.lyricJitterMode || 'off',
    lyricJitterFps: Number(state.lyricJitterFps ?? 6),
    lyricJitterAmp: Number(state.lyricJitterAmp ?? 3.0),
    lyricShakeSpeed: Number(state.lyricShakeSpeed ?? 1.0),
    lyricScale: Number(state.lyricScale ?? 1),
    lyricUppercase: Boolean(state.lyricUppercase),
    lyricBgMode: state.lyricBgMode || 'none',
    lyricBgOpacity: Number(state.lyricBgOpacity ?? 0.38),
    lyricBgBlur: Number(state.lyricBgBlur ?? 16),
    lyricBgRadius: Number(state.lyricBgRadius ?? 20)
  }
}

export function lookSignature(look) {
  return JSON.stringify(look)
}

export function cloneLook(look) {
  return JSON.parse(JSON.stringify(look))
}

export function uid() {
  return Math.random().toString(36).slice(2, 9)
}

export const DEFAULT_PRESETS = [
  {
    id: 'p1',
    name: 'Christmas Hymn',
    tag: 'Serif Blur 0.25x',
    look: {
      activeVideo: '',
      layer1Opacity: 1,
      layer2Video: '',
      layer2Opacity: 0.4,
      layer2Blend: 'screen',
      layer3Blend: 'screen',
      layer3Opacity: 1,
      crossfadeMs: 900,
      baseBpm: 100,
      targetBpm: 72,
      maskStyle: 'none',
      maskOpacity: 0.55,
      dimmer: 0.85,
      lyricStyle: 'mix',
      lyricReveal: 'sequential',
      lyricRevealUnit: 'letter',
      lyricAnimation: 'blur',
      lyricAnimSpeed: 0.35,
      lyricExitTransition: 'cut',
      lyricDriftMode: 'off',
      lyricDriftAmount: 0.10,
      lyricMainFont: 'Cormorant Garamond',
      lyricMainWeight: 600,
      lyricMainItalic: false,
      lyricAccentFont: 'Cormorant Garamond',
      lyricAccentWeight: 400,
      lyricAccentItalic: true,
      lyricUsedEffect: false,
      lyricJitterMode: 'off',
      lyricJitterFps: 6,
      lyricJitterAmp: 3.0,
      lyricShakeSpeed: 1.0,
      lyricScale: 1.25,
      lyricUppercase: false,
      lyricBgMode: 'none',
      lyricBgOpacity: 0.38,
      lyricBgBlur: 16,
      lyricBgRadius: 20
    }
  },
  {
    id: 'p2',
    name: 'Praise Upbeat',
    tag: 'Montserrat Choppy',
    look: {
      activeVideo: '',
      layer1Opacity: 1,
      layer2Video: '',
      layer2Opacity: 0.65,
      layer2Blend: 'screen',
      layer3Blend: 'screen',
      layer3Opacity: 1,
      crossfadeMs: 400,
      baseBpm: 120,
      targetBpm: 132,
      maskStyle: 'bars',
      maskOpacity: 0.7,
      dimmer: 0.85,
      lyricStyle: 'retro',
      lyricReveal: 'sequential',
      lyricRevealUnit: 'letter',
      lyricAnimation: 'choppy',
      lyricAnimSpeed: 1.5,
      lyricExitTransition: 'cut',
      lyricDriftMode: 'off',
      lyricDriftAmount: 0.10,
      lyricMainFont: 'Montserrat',
      lyricMainWeight: 800,
      lyricMainItalic: false,
      lyricAccentFont: 'Instrument Serif',
      lyricAccentWeight: 400,
      lyricAccentItalic: true,
      lyricUsedEffect: true,
      lyricJitterMode: 'bpm',
      lyricJitterFps: 7,
      lyricJitterAmp: 3.0,
      lyricShakeSpeed: 1.0,
      lyricScale: 1.0,
      lyricUppercase: false,
      lyricBgMode: 'none',
      lyricBgOpacity: 0.38,
      lyricBgBlur: 16,
      lyricBgRadius: 20
    }
  },
  {
    id: 'p3',
    name: 'Altar Call',
    tag: 'Cormorant Fade',
    look: {
      activeVideo: '',
      layer1Opacity: 1,
      layer2Video: '',
      layer2Opacity: 0.5,
      layer2Blend: 'screen',
      layer3Blend: 'screen',
      layer3Opacity: 1,
      crossfadeMs: 1200,
      baseBpm: 100,
      targetBpm: 68,
      maskStyle: 'circular',
      maskOpacity: 0.75,
      dimmer: 0.55,
      lyricStyle: 'mix',
      lyricReveal: 'sequential',
      lyricRevealUnit: 'word',
      lyricAnimation: 'fade',
      lyricAnimSpeed: 0.45,
      lyricExitTransition: 'cut',
      lyricDriftMode: 'off',
      lyricDriftAmount: 0.10,
      lyricMainFont: 'Poppins',
      lyricMainWeight: 400,
      lyricMainItalic: false,
      lyricAccentFont: 'Cormorant Garamond',
      lyricAccentWeight: 400,
      lyricAccentItalic: true,
      lyricUsedEffect: false,
      lyricJitterMode: 'off',
      lyricJitterFps: 6,
      lyricJitterAmp: 3.0,
      lyricShakeSpeed: 1.0,
      lyricScale: 1.0,
      lyricUppercase: false,
      lyricBgMode: 'none',
      lyricBgOpacity: 0.38,
      lyricBgBlur: 16,
      lyricBgRadius: 20
    }
  },
  {
    id: 'p4',
    name: 'Slow Worship',
    tag: 'Clean Slide 0.6x',
    look: {
      activeVideo: '',
      layer1Opacity: 1,
      layer2Video: '',
      layer2Opacity: 0.45,
      layer2Blend: 'lighten',
      layer3Blend: 'screen',
      layer3Opacity: 1,
      crossfadeMs: 800,
      baseBpm: 100,
      targetBpm: 76,
      maskStyle: 'vertical-panels',
      maskOpacity: 0.5,
      dimmer: 0.75,
      lyricStyle: 'clean',
      lyricReveal: 'sequential',
      lyricRevealUnit: 'letter',
      lyricAnimation: 'slide-up',
      lyricAnimSpeed: 0.6,
      lyricExitTransition: 'cut',
      lyricDriftMode: 'off',
      lyricDriftAmount: 0.10,
      lyricMainFont: 'Plus Jakarta Sans',
      lyricMainWeight: 600,
      lyricMainItalic: false,
      lyricAccentFont: 'Instrument Serif',
      lyricAccentWeight: 400,
      lyricAccentItalic: true,
      lyricUsedEffect: false,
      lyricJitterMode: 'off',
      lyricJitterFps: 6,
      lyricJitterAmp: 3.0,
      lyricShakeSpeed: 1.0,
      lyricScale: 1.0,
      lyricUppercase: false,
      lyricBgMode: 'none',
      lyricBgOpacity: 0.38,
      lyricBgBlur: 16,
      lyricBgRadius: 20
    }
  }
]

export const DEFAULT_SONGS = [
  {
    id: 's1',
    title: 'Malam Kudus',
    presetId: 'p1',
    cues: [],
    slides: [
      'Malam kudus,\n*sunyi senyap*',
      'Dunia terlelap\nhanya dua berjaga *terus*',
      'Ayah bunda *mulia*',
      'Damai dan sejahtera\nTurun dalam *Dunia*'
    ]
  },
  {
    id: 's2',
    title: 'Joy to the World',
    presetId: 'p2',
    cues: [],
    slides: [
      'Joy to the world\nthe Lord is *come*',
      'Let earth receive\nher *King*',
      'Let every heart\nprepare Him *room*',
      'And heaven and nature *sing*'
    ]
  },
  {
    id: 's3',
    title: 'Holy Forever',
    presetId: 'p4',
    cues: [],
    slides: [
      'A thousand generations\nfalling down in *Worship*',
      'Your name is the highest\nYour name is the *greatest*',
      'You will always be\n*Holy* Forever'
    ]
  },
  {
    id: 's4',
    title: 'Ku Berserah',
    presetId: 'p3',
    cues: [],
    slides: [
      'Ku berserah\nkepada *Allah*',
      'Yang mengatur\nhidupku *selalu*'
    ]
  }
]

export function estAnimSeconds(anim, speed) {
  const timing = ANIM_BASE_TIMING[anim] || ANIM_BASE_TIMING.choppy
  const safeSpeed = Math.max(0.15, Math.min(3.0, Number(speed) || 1))
  const totalSec = (timing.char + timing.reveal) / (safeSpeed * 1000)
  return totalSec.toLocaleString('id-ID', { maximumFractionDigits: 2 })
}

export function cleanClipName(item) {
  if (!item) return 'Starlight'
  return item.name || item.filename || 'Clip'
}
