<script setup lang="ts">
import { nextTick, onMounted, ref } from 'vue'
import Block from './Block.vue'
import { keep, last } from './keep'
import { get, post } from './link'
import { settle } from './remote'
import { unlock } from './sound'

defineProps<{ theme: string }>()
defineEmits<{ theme: [] }>()
const code = ref('')
const error = ref('')
const busy = ref(false)

/** The game that is still going: it is easy to leave it by accident. */
const going = ref('')
onMounted(async () => {
  const { code, key } = last()
  if (key) await get(`/api/rooms/${code}/screens`, { 'X-Key': key }).then(() => (going.value = code), () => {})
  await nextTick()
  settle(true)
})

async function create() {
  unlock()
  busy.value = true
  error.value = ''
  try {
    const room = await post<{ code: string; key: string }>('/api/rooms', JSON.stringify(last())) // the television and the phones move along
    keep(room.code, room.key)
    location.hash = `#/screen/${room.code}`
  } catch (e) {
    error.value = (e as Error).message
  }
  busy.value = false
}
function enter() {
  if (/^\d{4}$/.test(code.value)) location.hash = `#/${code.value}`
  else error.value = 'Код кімнати: чотири цифри з великого екрана'
}
</script>

<template>
  <main class="home">
    <button class="plain corner" @click="$emit('theme')">{{ theme === 'light' ? 'Темна тема' : 'Світла тема' }}</button>
    <div class="wall" aria-hidden="true"><Block v-for="f in 5" :key="f" :face="f + 1" :style="{ '--i': f }" /></div>
    <h1>Хто перший</h1>
    <p class="about">Вікторина для дому. Табло на ноутбуці, кнопка в кожного на телефоні, а слова на кшталт «шлакоблокунь» вигадує маленька нейромережа.</p>
    <div class="row starts"><a v-if="going" class="main" data-first :href="`#/screen/${going}`">Повернутися до гри</a><button :class="going ? 'plain' : 'main'" :data-first="going ? undefined : ''" :disabled="busy" @click="create">Нова гра на цьому екрані</button><a class="plain" href="#/tv">Це телевізор</a></div>
    <form @submit.prevent="enter">
      <label for="code">Або зайдіть з телефона за кодом</label>
      <div class="row"><input id="code" v-model.trim="code" class="field" inputmode="numeric" maxlength="4" autocomplete="off" placeholder="1234" /><button class="plain">Увійти</button></div>
    </form>
    <p v-if="error" class="error" role="alert">{{ error }}</p>
    <a class="api" href="/docs/">API для своїх екранів і кнопок</a>
  </main>
</template>

<style scoped>
.home { min-height: 100dvh; display: grid; align-content: center; justify-items: center; gap: 20px; padding: 70px 20px 32px; text-align: center; }
.api { color: inherit; padding: 8px; font-size: 16px; }
.corner { position: absolute; top: 16px; right: 16px; }
.wall { display: flex; gap: 6px; width: min(460px, 88vw); }
.wall > * { flex: 1 1 0; min-width: 0; animation: fall .7s cubic-bezier(.3, 1.5, .5, 1) backwards; animation-delay: calc(var(--i) * 90ms); }
h1 { font-size: clamp(38px, 9vw, 92px); font-weight: 900; }
.about { max-width: 34em; font-size: 19px; color: var(--soft); }
form { display: grid; gap: 8px; margin-top: 12px; }
.row { display: flex; gap: 10px; }
.starts { flex-wrap: wrap; justify-content: center; align-items: center; gap: 14px; }
a { color: inherit; text-decoration: none; }
a.main { color: var(--on-gold); }
.field { width: 150px; letter-spacing: .2em; text-align: center; }
@keyframes fall { from { transform: translateY(-60vh) rotate(-20deg); opacity: 0; } }
</style>
