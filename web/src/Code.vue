<script setup lang="ts">
import { computed } from 'vue'
import { encode } from 'uqr'

const props = defineProps<{ text: string }>()
/** The black squares as one path; always dark on white, or cameras do not read it. */
const code = computed(() => {
  const { data, size } = encode(props.text, { border: 2 })
  return { size, path: data.flatMap((row, y) => row.flatMap((on, x) => (on ? `M${x} ${y}h1v1h-1z` : []))).join('') }
})
</script>

<template>
  <svg :viewBox="`0 0 ${code.size} ${code.size}`" role="img" :aria-label="`QR-код: ${text}`" shape-rendering="crispEdges"><path d="M0 0h999v999H0z" fill="#fff" /><path :d="code.path" fill="#1d1a3d" /></svg>
</template>
