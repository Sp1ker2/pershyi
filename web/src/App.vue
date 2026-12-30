<script setup lang="ts">
import { computed, onBeforeUnmount, ref } from 'vue'
import Home from './Home.vue'
import Phone from './Phone.vue'
import Screen from './Screen.vue'
import { load, save } from './keep'
import Tv from './Tv.vue'

const path = ref(location.hash)
const moved = () => (path.value = location.hash)
addEventListener('hashchange', moved)
onBeforeUnmount(() => removeEventListener('hashchange', moved))
const place = computed(() => {
  const found = /^#\/(screen\/)?(\d{4})$/.exec(path.value)
  return { code: found?.[2] ?? '', screen: Boolean(found?.[1]) }
})
const theme = ref(load('theme') === 'light' ? 'light' : 'dark')
document.documentElement.dataset.theme = theme.value
function turn() {
  theme.value = theme.value === 'light' ? 'dark' : 'light'
  document.documentElement.dataset.theme = theme.value
  save('theme', theme.value)
}
</script>

<template>
  <Screen v-if="place.code && place.screen" :key="`s${place.code}`" :code="place.code" :theme="theme" @theme="turn" />
  <Phone v-else-if="place.code" :key="place.code" :code="place.code" />
  <Tv v-else-if="path === '#/tv'" />
  <Home v-else :theme="theme" @theme="turn" />
</template>
