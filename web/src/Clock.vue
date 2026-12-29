<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'

/** What is left of the time, as a bar that melts. Only transform changes, so it costs nothing. */
const props = defineProps<{ until: number; paused: boolean; left: number }>()
const emit = defineEmits<{ second: [left: number] }>()
const bar = ref<HTMLElement>()
let motion: Animation | undefined
let timer = 0
let said = -1
let whole = 1

function run() {
  motion?.cancel()
  whole = Math.max(whole, props.left)
  motion = bar.value?.animate?.([{ transform: `scaleX(${props.left / whole})` }, { transform: 'scaleX(0)' }], { duration: Math.max(props.left, 1), fill: 'forwards' })
  if (props.paused) motion?.pause()
}
onMounted(() => {
  run()
  timer = window.setInterval(() => {
    const left = Math.ceil((props.until - performance.now()) / 1000)
    if (!props.paused && left !== said && left > 0 && left <= 5) emit('second', left)
    said = left
  }, 100)
})
watch(() => props.until, run)
onBeforeUnmount(() => clearInterval(timer))
</script>

<template><div class="clock" role="presentation"><i ref="bar" /></div></template>

<style scoped>
.clock { height: 10px; border-radius: 9px; background: var(--dim); overflow: hidden; }
i { display: block; height: 100%; border-radius: 9px; background: var(--gold); transform-origin: left; }
</style>
