<script setup lang="ts">
import { ref } from 'vue'
import Block from './Block.vue'
import Play from './Play.vue'
import { load, save } from './keep'
import { post } from './link'
import { unlock } from './sound'

const props = defineProps<{ code: string }>()
const slot = `me-${props.code}`
const token = ref(load(slot))
const name = ref(load('name'))
const face = ref(Number(load('face')) || Math.floor(Math.random() * 12))
const error = ref('')
const busy = ref(false)

async function join() {
  busy.value = true
  error.value = ''
  try {
    const got = await post<{ token: string }>(`/api/rooms/${props.code}/players`, JSON.stringify({ name: name.value, face: face.value }))
    save(slot, got.token)
    save('name', name.value)
    save('face', String(face.value))
    token.value = got.token
  } catch (e) {
    error.value = (e as Error).message
  }
  busy.value = false
}
function gone(own: boolean) {
  save(slot, '')
  token.value = ''
  error.value = own ? '' : 'Вас немає в цій кімнаті. Увійдіть ще раз'
}
// A phone that has played before is known: the QR code is enough.
if (!token.value && name.value) void join()
</script>

<template>
  <Play v-if="token" :code="code" :token="token" @gone="gone" />
  <main v-else class="join">
    <h1>Кімната {{ code }}</h1>
    <Block class="big" :face="face" mood="glad" :key="face" />
    <form @submit.prevent="unlock(), join()">
      <label for="name">Як вас звати?</label>
      <input id="name" v-model="name" class="field" maxlength="14" autocomplete="off" placeholder="Ім’я" required />
      <fieldset>
        <legend>Хто ви сьогодні?</legend>
        <button v-for="f in 12" :key="f" type="button" :class="{ on: face === f - 1 }" :aria-pressed="face === f - 1" :aria-label="`Герой ${f}`" @click="face = f - 1"><Block :face="f - 1" /></button>
      </fieldset>
      <p v-if="error" class="error" role="alert">{{ error }}</p>
      <button class="main" :disabled="busy">Граю!</button>
    </form>
  </main>
</template>

<style scoped>
.join { max-width: 460px; margin: auto; padding: 24px 18px 32px; display: grid; gap: 14px; justify-items: center; }
h1 { font-size: 24px; }
.big { width: 120px; }
form { width: 100%; display: grid; gap: 12px; }
fieldset { border: 0; margin: 0; padding: 0; display: grid; grid-template-columns: repeat(6, 1fr); gap: 8px; }
legend { padding: 0 0 8px; }
fieldset button { padding: 5px; border-radius: 12px; border: 3px solid transparent; }
.on { background: var(--card); border-color: var(--gold); }
</style>
