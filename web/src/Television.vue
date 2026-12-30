<script setup lang="ts">
import { onBeforeUnmount, ref } from 'vue'
import { get, post } from './link'

/** Lets a television in: it shows a number, here the same number is pressed. */
const props = defineProps<{ code: string; pass: string; host: string }>()
const numbers = ref<number[]>([])
const done = ref('')
const error = ref('')
let closed = false
let timer = 0
const url = `/api/rooms/${props.code}/screens`

async function look() {
  if (document.visibilityState === 'visible') numbers.value = await get<{ numbers: number[] }>(url, { 'X-Key': props.pass }).then((r) => r.numbers, () => [])
  if (!closed) timer = window.setTimeout(look, 1500)
}
void look()
onBeforeUnmount(() => {
  closed = true
  clearTimeout(timer)
})
async function join(number: number) {
  error.value = done.value = ''
  try {
    await post(url, JSON.stringify({ number }), { 'X-Key': props.pass })
    numbers.value = numbers.value.filter((n) => n !== number)
    done.value = 'Телевізор під’єднано. Керуйте звідти або звідси'
  } catch (e) {
    error.value = (e as Error).message
  }
}
</script>

<template>
  <div class="television">
    <p v-if="!numbers.length" class="soft">Телевізор: відкрийте в його браузері <b>{{ host }}/tv</b></p>
    <template v-else>
      <p>Яке число на телевізорі?</p>
      <p class="chips"><button v-for="n in numbers" :key="n" type="button" class="main" @click="join(n)">{{ n }}</button></p>
    </template>
    <p v-if="done" class="good" role="status">{{ done }}</p>
    <p v-if="error" class="error" role="alert">{{ error }}</p>
  </div>
</template>

<style scoped>
.television { display: grid; gap: 10px; }
b { color: var(--ink); overflow-wrap: anywhere; }
.chips { display: flex; flex-wrap: wrap; gap: 12px; }
</style>
