import { onBeforeUnmount, ref, shallowRef } from 'vue'

export interface Person { id: number; name: string; face: number; score: number; gain: number; online: boolean; done: boolean; out: boolean; text?: string; stake: number; right: boolean; correct: number; wrong: number; fast: number }
export interface Option { text: string; own: boolean; by: number; right: boolean; votes: number[] }
export type Phase = 'lobby' | 'board' | 'buzz' | 'answer' | 'said' | 'reveal' | 'cat' | 'choice' | 'invent' | 'vote' | 'votes' | 'stake' | 'final' | 'finalEnd' | 'end'
export interface View {
  phase: Phase; left: number; paused: boolean; round: number; rounds: number; players: Person[]; me: number; chooser: number; turn: number
  board: { name: string; cells: number[] }[]; at?: [number, number]; theme?: string; value?: number; text?: string; flag?: string; answer?: string; typed?: string
  good: boolean; judged: boolean; options?: Option[]; most?: number; mine: number; out: boolean
}

export const post = <T>(url: string, body: BodyInit, headers: Record<string, string> = {}) => ask<T>(url, { method: 'POST', body, headers })
export const get = <T>(url: string, headers: Record<string, string>) => ask<T>(url, { headers })

async function ask<T>(url: string, how: RequestInit): Promise<T> {
  let answer: Response
  try {
    answer = await fetch(url, how)
  } catch {
    throw new Error('Немає зв’язку з ноутбуком. Перевірте Wi-Fi')
  }
  const data = await answer.json().catch(() => ({}))
  if (!answer.ok) throw new Error(data.error ?? 'Щось пішло не так')
  return data
}

/** Keeps the connection to a room: after a lost Wi-Fi it comes back by itself. */
export function useRoom(code: string, who: { token?: string; key?: string }, gone: () => void, moved: (code: string, key: string) => void) {
  const view = shallowRef<View>()
  const online = ref(false)
  /** When the clock of the current phase runs out, by performance.now(). */
  const until = ref(0)
  let socket: WebSocket | undefined
  let timer = 0
  let closed = false
  let pause = 300

  function open() {
    socket = new WebSocket(`${location.protocol === 'https:' ? 'wss' : 'ws'}://${location.host}/api/rooms/${code}/ws`)
    let heard = false
    socket.onopen = () => socket?.send(JSON.stringify(who))
    socket.onmessage = (e) => {
      heard = online.value = true
      pause = 300
      const next: View & { move?: { code: string; key?: string } } = JSON.parse(e.data)
      if (next.move) return moved(next.move.code, next.move.key ?? '')
      until.value = next.left < 0 ? 0 : performance.now() + next.left
      view.value = next
    }
    socket.onclose = async (e) => {
      online.value = false
      if (closed) return
      if (e.code === 4001) return gone()
      if (!heard && pause > 2000) {
        const there = await fetch(`/api/rooms/${code}/ws`).then((r) => r.status !== 404, () => true)
        if (!there) return gone()
      }
      timer = window.setTimeout(open, pause)
      pause = Math.min(pause * 2, 4000)
    }
  }
  /** A phone that wakes up should not wait for the next try. */
  function wake() {
    if (document.visibilityState !== 'visible' || closed || socket?.readyState === WebSocket.OPEN || socket?.readyState === WebSocket.CONNECTING) return
    clearTimeout(timer)
    open()
  }
  document.addEventListener('visibilitychange', wake)
  open()
  onBeforeUnmount(() => {
    closed = true
    clearTimeout(timer)
    document.removeEventListener('visibilitychange', wake)
    socket?.close()
  })
  const send = (Do: string, a = 0, b = 0, text = '') => {
    if (socket?.readyState === WebSocket.OPEN) socket.send(JSON.stringify({ Do, a, b, text }))
  }
  return { view, online, until, send }
}
