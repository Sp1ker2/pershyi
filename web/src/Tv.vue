<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from 'vue'
import Block from './Block.vue'
import { keep, last } from './keep'
import { get, post } from './link'
import { television } from './remote'

/** A television shows a number, and the laptop lets it in. */
const number = ref(0)
const error = ref('')
let secret = ''
let timer = 0
let closed = false

async function ask() {
  try {
    if (!secret) {
      const mine = await post<{ screen: string; number: number }>('/api/screens', '')
      secret = mine.screen
      number.value = mine.number
    }
    const room = await get<{ code?: string; key?: string }>('/api/screens', { 'X-Screen': secret })
    error.value = ''
    if (room.code && room.key && !closed) return enter(room.code, room.key)
  } catch (e) {
    error.value = (e as Error).message
    secret = ''
    number.value = 0
  }
  if (!closed) timer = window.setTimeout(ask, error.value ? 4000 : 1200)
}
function enter(code: string, key: string) {
  keep(code, key)
  location.hash = `#/screen/${code}`
}
onMounted(async () => {
  television(true)
  // Switched off and on again: the game goes on where it was.
  const { code, key } = last()
  if (code && (await get(`/api/rooms/${code}/screens`, { 'X-Key': key }).then(() => true, () => false))) return enter(code, key)
  if (!closed) void ask()
})
onBeforeUnmount(() => {
  closed = true
  clearTimeout(timer)
})
function leave() {
  television(false)
  location.hash = '#/'
}
</script>

<template>
  <main class="tv">
    <div class="wall" aria-hidden="true"><Block v-for="f in 5" :key="f" :face="f + 1" mood="glad" /></div>
    <h1>Телевізор готовий</h1>
    <p v-if="number" class="number" role="status" :aria-label="`Число ${number}`">{{ number }}</p>
    <p class="about">На ноутбуці відкрийте гру й натисніть це число. Далі грою можна керувати звідусіль: і мишкою, і пультом.</p>
    <p v-if="error" class="error" role="alert">{{ error }}</p>
    <div class="row"><a class="plain" href="#/">Почати нову гру тут</a><button class="plain" @click="leave">Це не телевізор</button></div>
  </main>
</template>

<style scoped>
.tv { min-height: 100dvh; display: grid; align-content: center; justify-items: center; gap: clamp(10px, 2.6vh, 28px); padding: 4vh 5vw; text-align: center; }
.wall { display: flex; gap: 6px; width: min(300px, 40vw, 44vh); }
.wall > * { flex: 1 1 0; min-width: 0; }
h1 { font-size: clamp(28px, 5vw, 64px); }
.number { font: 900 clamp(80px, 26vh, 260px)/1 var(--show); color: var(--gold); letter-spacing: .06em; font-variant-numeric: tabular-nums; }
:root[data-theme='light'] .number { color: var(--ink); }
.about { max-width: 34em; font-size: clamp(18px, 2.2vw, 30px); color: var(--soft); text-wrap: balance; }
.row { display: flex; flex-wrap: wrap; justify-content: center; gap: 14px; }
a { color: inherit; text-decoration: none; }
</style>
