import { reactive, ref, onMounted, onUnmounted } from 'vue'

export function useVjSocket(onFxHit = null) {
  const connected = ref(false)
  const state = reactive({
    activeVideo: '',
    layer1Opacity: 1.0,
    layer2Video: '',
    layer2Opacity: 0.75,
    layer2Blend: 'screen',
    layer3Video: '',
    layer3Opacity: 1.0,
    layer3Blend: 'screen',
    layer3TriggerId: 0,
    baseBpm: 100,
    targetBpm: 100,
    crossfadeMs: 800,
    dimmer: 0.85,
    blackout: false,
    maskStyle: 'vertical-panels',
    maskOpacity: 0.72,
    lyricText: '',
    lyricVisible: true,
    lyricStyle: 'retro',
    lyricReveal: 'sequential',
    lyricRevealUnit: 'letter',
    lyricAnimation: 'choppy',
    lyricAnimSpeed: 1.0,
    lyricExitTransition: 'cut',
    lyricDriftMode: 'off',
    lyricDriftAmount: 0.10,
    lyricTriggerId: 0,
    lyricUsedEffect: true,
    lyricJitterMode: 'fps',
    lyricJitterFps: 7,
    lyricJitterAmp: 3.0,
    lyricShakeSpeed: 1.0,
    lyricScale: 1.0,
    lyricMainFont: '',
    lyricAccentFont: '',
    lyricMainItalic: false,
    lyricMainWeight: 600,
    lyricAccentItalic: true,
    lyricAccentWeight: 400,
    lyricUppercase: false,
    lyricBgMode: 'none',
    lyricBgOpacity: 0.38,
    lyricBgBlur: 16,
    lyricBgRadius: 20,
    proPresenterConnected: false,
    proPresenterError: '',
    proPresenterSlideUuid: '',
    proPresenterNextText: '',
    useSlideNotesOverride: true
  })

  let ws = null
  let reconnectTimer = null
  let disposed = false

  function connect() {
    if (disposed) return
    const proto = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
    const url = `${proto}//${window.location.host}/ws`

    ws = new WebSocket(url)

    ws.onopen = () => {
      connected.value = true
    }

    ws.onmessage = (event) => {
      try {
        const msg = JSON.parse(event.data)
        if (msg.type === 'state_sync' && msg.payload) {
          Object.assign(state, msg.payload)
        } else if (msg.type === 'fx_hit' && onFxHit) {
          onFxHit(msg.payload)
        }
      } catch (err) {
        console.error('[ws] parse error', err)
      }
    }

    ws.onclose = () => {
      connected.value = false
      if (!disposed) {
        reconnectTimer = setTimeout(connect, 1500)
      }
    }

    ws.onerror = () => {
      ws?.close()
    }
  }

  function patchState(partial) {
    // Optimistic update lokal agar slider terasa instan
    Object.assign(state, partial)
    if (ws && ws.readyState === WebSocket.OPEN) {
      ws.send(JSON.stringify({ type: 'update_state', payload: partial }))
    }
  }

  function triggerFx(effect, intensity = 1.0) {
    if (ws && ws.readyState === WebSocket.OPEN) {
      ws.send(JSON.stringify({ type: 'fx_hit', payload: { effect, intensity } }))
    }
  }

  onMounted(connect)

  onUnmounted(() => {
    disposed = true
    clearTimeout(reconnectTimer)
    ws?.close()
  })

  return {
    connected,
    state,
    patchState,
    triggerFx
  }
}
