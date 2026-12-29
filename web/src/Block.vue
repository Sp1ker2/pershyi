<script setup lang="ts">
import { computed } from 'vue'

/** A hero of the game: a building block, whose two holes are the eyes. */
const props = defineProps<{ face: number; mood?: 'calm' | 'glad' | 'sad' | 'away' }>()
const colors = ['#ffc531', '#ff7a59', '#5ad1a4', '#6fb7ff', '#f58ad0', '#b79bff', '#c7dd4b', '#ff9d3c', '#58d0d8', '#e7a77c', '#a9b7c9', '#ff6d85']
const color = computed(() => colors[props.face % 12])
const look = computed(() => ({ glad: [0, -2.5], sad: [0, 4], away: [0, 0], calm: [((props.face * 7) % 5) - 2, 1] })[props.mood ?? 'calm'])
</script>

<template>
  <svg class="block" :class="mood" viewBox="0 0 100 100" aria-hidden="true">
    <g v-if="face % 12 === 0"><path d="M30 34 L26 12 L40 23 L50 8 L60 23 L74 12 L70 34Z" fill="#fff3c4" stroke="#1d1a3d" stroke-width="3" stroke-linejoin="round" /></g>
    <g v-else-if="face % 12 === 1"><path d="M50 32 V14" stroke="#1d1a3d" stroke-width="4" /><circle cx="50" cy="12" r="7" fill="#ffe27a" stroke="#1d1a3d" stroke-width="3" /></g>
    <g v-else-if="face % 12 === 2"><path d="M50 32 C50 14 66 8 80 12 C78 26 66 32 50 32 C48 20 36 14 24 18 C28 30 38 33 50 32Z" fill="#c9f27c" stroke="#1d1a3d" stroke-width="3" stroke-linejoin="round" /></g>
    <g v-else-if="face % 12 === 3"><path d="M22 34 C22 6 78 6 78 34Z" fill="#fff" stroke="#1d1a3d" stroke-width="3" /><circle cx="50" cy="10" r="6" fill="#ff6d85" stroke="#1d1a3d" stroke-width="3" /></g>
    <g v-else-if="face % 12 === 4" stroke="#1d1a3d" stroke-width="2.5"><circle v-for="(c, i) in ['#ff5b6e', '#ffd84d', '#fff', '#ffd84d', '#ff5b6e']" :key="i" :cx="22 + i * 14" :cy="28 - (2 - Math.abs(i - 2)) * 4" r="9" :fill="c" /></g>
    <g v-else-if="face % 12 === 5"><path d="M20 36 L28 10 L44 32Z M80 36 L72 10 L56 32Z" :fill="color" stroke="#1d1a3d" stroke-width="3" stroke-linejoin="round" /></g>
    <g v-else-if="face % 12 === 6"><path d="M14 33 H86 M30 33 V14 H70 V33Z" fill="#7a5b3a" stroke="#1d1a3d" stroke-width="4" stroke-linejoin="round" /></g>
    <g v-else-if="face % 12 === 7"><path d="M34 34 C24 18 40 20 38 6 C54 12 50 20 58 18 C60 12 66 12 64 6 C78 18 72 26 68 34Z" fill="#ff5a36" stroke="#1d1a3d" stroke-width="3" stroke-linejoin="round" /></g>
    <g v-else-if="face % 12 === 8" fill="none" stroke="#1d1a3d" stroke-width="4"><path d="M36 32 C36 18 26 16 24 10 M64 32 C64 18 74 16 76 10" /><circle cx="24" cy="10" r="5" fill="#fff" /><circle cx="76" cy="10" r="5" fill="#fff" /></g>
    <g v-else-if="face % 12 === 9"><path d="M28 34 C26 14 46 6 62 10 C54 14 60 18 72 16 C66 22 72 28 74 34Z" fill="#5b3a29" stroke="#1d1a3d" stroke-width="3" stroke-linejoin="round" /></g>
    <g v-else-if="face % 12 === 10"><path d="M50 8 L60 34 H40Z M30 16 L42 34 H26Z M70 16 L74 34 H58Z" fill="#7fe0d0" stroke="#1d1a3d" stroke-width="3" stroke-linejoin="round" /></g>
    <g v-else><path d="M50 22 L24 8 V34Z M50 22 L76 8 V34Z" fill="#fff" stroke="#1d1a3d" stroke-width="3" stroke-linejoin="round" /><circle cx="50" cy="22" r="6" fill="#ffd84d" stroke="#1d1a3d" stroke-width="3" /></g>
    <rect x="9" y="32" width="82" height="60" rx="12" :fill="color" stroke="#1d1a3d" stroke-width="4" />
    <path d="M12 80 H88 V82 A9 9 0 0 1 79 90 H21 A9 9 0 0 1 12 82Z" fill="#1d1a3d" opacity=".13" />
    <g fill="#1d1a3d"><rect x="21" y="43" width="25" height="27" rx="8" /><rect x="54" y="43" width="25" height="27" rx="8" /></g>
    <g v-if="mood !== 'away'" class="eyes" fill="#fff"><circle :cx="33.5 + look[0]!" :cy="55 + look[1]!" r="7" /><circle :cx="66.5 + look[0]!" :cy="55 + look[1]!" r="7" /></g>
    <g v-else stroke="#fff" stroke-width="3.5" stroke-linecap="round"><path d="M28 58 H39 M61 58 H72" /></g>
    <path :d="mood === 'glad' ? 'M39 77 Q50 89 61 77Z' : mood === 'sad' ? 'M41 84 Q50 75 59 84' : 'M43 80 Q50 84 57 80'" :fill="mood === 'glad' ? '#1d1a3d' : 'none'" stroke="#1d1a3d" stroke-width="3.5" stroke-linecap="round" stroke-linejoin="round" />
  </svg>
</template>

<style scoped>
:where(.block) { display: block; width: 100%; flex: none; overflow: visible; }
.eyes { animation: blink 5s infinite; transform-origin: 50px 56px; }
.glad { animation: jump .5s cubic-bezier(.3, 0, .3, 1) 3; }
.sad { animation: shake .4s 2; }
@keyframes blink { 0%, 94%, 100% { transform: scaleY(1); } 97% { transform: scaleY(.1); } }
@keyframes jump { 50% { transform: translateY(-16%) rotate(4deg); } }
@keyframes shake { 25% { transform: translateX(-5%); } 75% { transform: translateX(5%); } }
@media (prefers-reduced-motion: reduce) { .eyes, .glad, .sad { animation: none; } }
</style>
