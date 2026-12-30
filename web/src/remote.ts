import { ref, watchEffect } from 'vue'
import { load, save } from './keep'

/** A television: large letters, a remote control, nobody touches the screen. */
export const tv = ref(load('tv') === 'yes' || (load('tv') !== 'no' && /Android/.test(navigator.userAgent) && !navigator.maxTouchPoints))
export function television(yes: boolean) {
  tv.value = yes
  save('tv', yes ? 'yes' : 'no')
}
watchEffect(() => document.documentElement.toggleAttribute('data-tv', tv.value))

const scope = () => document.querySelector('dialog[open]') ?? document
const buttons = (inside: ParentNode = scope()) =>
  [...inside.querySelectorAll<HTMLElement>('button:not(:disabled), a[href], input:not(.hidden), textarea, select')].filter((e) => e.checkVisibility())

/** Where the first press of OK should land: every screen of the game marks its main button. */
export function settle(force = false) {
  if (!tv.value) return
  const now = document.activeElement as HTMLElement | null
  if (!force && now && now !== document.body && buttons().includes(now)) return
  const all = buttons()
  const main = all.find((e) => e.dataset.first !== undefined) ?? all.find((e) => e.closest('section')) ?? all[0]
  main?.focus()
}

/** Where a button belongs, even while it is still flying there. */
function place(e: HTMLElement) {
  let [left, top] = [0, 0]
  for (let at: HTMLElement | null = e; at; at = at.offsetParent as HTMLElement | null) {
    left += at.offsetLeft
    top += at.offsetTop
  }
  return { left, top, right: left + e.offsetWidth, bottom: top + e.offsetHeight }
}

/** The nearest button in that direction; those that stand aside count as farther. */
function step(x: number, y: number) {
  const now = document.activeElement as HTMLElement
  const all = buttons()
  if (!all.includes(now)) return settle(true)
  const from = place(now)
  let best: HTMLElement | undefined
  let least = Infinity
  for (const e of all) {
    if (e === now) continue
    const to = place(e)
    const ahead = x ? (x > 0 ? to.left - from.right : from.left - to.right) : y > 0 ? to.top - from.bottom : from.top - to.bottom
    if (ahead < -4) continue
    const aside = x ? Math.max(0, to.top - from.bottom, from.top - to.bottom) : Math.max(0, to.left - from.right, from.left - to.right)
    const skew = x ? Math.abs(to.top + to.bottom - from.top - from.bottom) : Math.abs(to.left + to.right - from.left - from.right)
    const far = Math.max(ahead, 0) + aside * 4 + skew * 0.1
    if (far < least) [best, least] = [e, far]
  }
  best?.focus()
}

const ways: Record<string, [number, number]> = { ArrowLeft: [-1, 0], ArrowRight: [1, 0], ArrowUp: [0, -1], ArrowDown: [0, 1] }
addEventListener('keydown', (e) => {
  const way = ways[e.key]
  if (!tv.value || !way) return
  const field = (e.target as HTMLElement).closest<HTMLInputElement>('input, textarea')
  if (field?.value && way[0]) return // the arrows walk inside of the text
  e.preventDefault()
  step(...way)
})
// The address bar takes a tenth of a television. A browser gives it away only after a press.
addEventListener('click', () => {
  if (tv.value && !document.fullscreenElement) void document.documentElement.requestFullscreen?.().catch(() => {})
})
