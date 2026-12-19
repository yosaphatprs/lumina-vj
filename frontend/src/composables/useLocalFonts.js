import { ref, computed } from 'vue'

const loadedFontUrls = new Set()
const fontsList = ref([])
const loadingFonts = ref(false)

async function loadFontItem(item) {
  if (!item?.url || loadedFontUrls.has(item.url)) return
  if (typeof FontFace === 'undefined' || !document?.fonts) return

  loadedFontUrls.add(item.url)
  try {
    const face = new FontFace(item.family, `url("${item.url}")`, {
      style: item.style || 'normal',
      weight: item.weight || '400'
    })
    const loaded = await face.load()
    document.fonts.add(loaded)
  } catch (err) {
    loadedFontUrls.delete(item.url)
    console.warn(`[fonts] failed to load ${item.filename}:`, err)
  }
}

export async function loadLocalFonts() {
  if (loadingFonts.value) return
  loadingFonts.value = true
  try {
    const res = await fetch('/api/fonts')
    if (!res.ok) return
    const items = await res.json()
    if (!Array.isArray(items)) return
    fontsList.value = items
    await Promise.all(items.map(loadFontItem))
  } catch (err) {
    console.warn('[fonts] failed to scan /api/fonts:', err)
  } finally {
    loadingFonts.value = false
  }
}

export function useLocalFonts() {
  const fontFamilies = computed(() => {
    const map = new Map()
    for (const item of fontsList.value) {
      if (!map.has(item.family)) {
        map.set(item.family, {
          family: item.family,
          variants: []
        })
      }
      map.get(item.family).variants.push(item)
    }
    return Array.from(map.values()).sort((a, b) =>
      a.family.toLowerCase().localeCompare(b.family.toLowerCase())
    )
  })

  return {
    fontsList,
    fontFamilies,
    loadingFonts,
    loadLocalFonts
  }
}
