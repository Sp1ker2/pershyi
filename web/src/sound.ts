import { ref } from 'vue'
import { load, save } from './keep'

export const loud = ref(load('sound') !== 'off')
export const reading = ref(load('reading') !== 'off')
let context: AudioContext | undefined

function tone(from: number, to: number, start: number, long: number, type: OscillatorType = 'triangle', volume = 0.14) {
  if (!context) return
  const at = context.currentTime + start
  const wave = context.createOscillator()
  const gain = context.createGain()
  wave.type = type
  wave.frequency.setValueAtTime(from, at)
  wave.frequency.exponentialRampToValueAtTime(to, at + long)
  gain.gain.setValueAtTime(0, at)
  gain.gain.linearRampToValueAtTime(volume, at + 0.015)
  gain.gain.exponentialRampToValueAtTime(0.0001, at + long)
  wave.connect(gain).connect(context.destination)
  wave.start(at)
  wave.stop(at + long)
}

const effects = {
  open: () => [0, 0.07, 0.14].forEach((t, i) => tone(330 * 1.25 ** i, 330 * 1.25 ** i, t, 0.18)),
  go: () => tone(880, 880, 0, 0.16, 'square', 0.05),
  press: () => (tone(180, 520, 0, 0.16, 'sawtooth', 0.1), tone(520, 520, 0.12, 0.25, 'square', 0.06)),
  good: () => [523, 659, 784, 1047].forEach((f, i) => tone(f, f, i * 0.08, 0.3)),
  bad: () => (tone(220, 140, 0, 0.35, 'sawtooth', 0.09), tone(160, 90, 0.18, 0.45, 'sawtooth', 0.09)),
  cat: () => (tone(500, 950, 0, 0.22), tone(950, 420, 0.22, 0.45)),
  tick: () => tone(1200, 1100, 0, 0.05, 'square', 0.03),
  end: () => [392, 523, 659, 784, 1047, 1319].forEach((f, i) => tone(f, f, i * 0.13, 0.55)),
}

/** Browsers allow sound only after a touch. */
export function unlock() {
  context ??= new AudioContext()
  void context.resume()
}
export function play(name: keyof typeof effects) {
  if (loud.value && context) effects[name]()
}
export function say(text: string) {
  if (typeof speechSynthesis === 'undefined') return
  speechSynthesis.cancel()
  const voice = speechSynthesis.getVoices().find((v) => v.lang.startsWith('uk'))
  if (!reading.value || !text || !voice) return
  const words = new SpeechSynthesisUtterance(text)
  words.voice = voice
  words.lang = 'uk-UA'
  words.rate = 1.05
  speechSynthesis.speak(words)
}
export function hush() {
  if (typeof speechSynthesis !== 'undefined') speechSynthesis.cancel()
}
export function toggle(what: 'sound' | 'reading') {
  const it = what === 'sound' ? loud : reading
  it.value = !it.value
  save(what, it.value ? '' : 'off')
  if (what === 'reading' && !it.value) hush()
}
