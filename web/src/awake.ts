import { onBeforeUnmount } from 'vue'

/**
 * The screen must not fall asleep in the middle of a question. Browsers lock it only for https,
 * and at home the address is plain http: there a silent moving picture under the page does the same.
 */
export function useAwake() {
  let lock: WakeLockSentinel | undefined
  let film: HTMLVideoElement | undefined
  let timer = 0

  async function awake() {
    if (document.visibilityState !== 'visible') return
    if (navigator.wakeLock) lock = await navigator.wakeLock.request('screen').catch(() => undefined)
    else if (film) void film.play().catch(() => {})
    else show()
  }
  function show() {
    const canvas = document.createElement('canvas')
    const brush = canvas.getContext('2d')
    if (!brush || !canvas.captureStream) return
    canvas.width = canvas.height = 16
    let n = 0
    const draw = () => {
      brush.fillStyle = n++ % 2 ? '#1d1a3d' : '#1d1a3e'
      brush.fillRect(0, 0, 16, 16)
    }
    draw()
    timer = window.setInterval(draw, 1000)
    film = Object.assign(document.createElement('video'), { muted: true, playsInline: true, srcObject: canvas.captureStream(), className: 'film' })
    film.setAttribute('aria-hidden', 'true')
    document.body.prepend(film)
    void film.play().catch(() => {})
  }
  void awake()
  document.addEventListener('visibilitychange', awake)
  onBeforeUnmount(() => {
    document.removeEventListener('visibilitychange', awake)
    clearInterval(timer)
    film?.remove()
    void lock?.release()
  })
}
