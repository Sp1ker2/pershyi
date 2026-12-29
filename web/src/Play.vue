<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, ref, watch } from 'vue'
import Block from './Block.vue'
import Clock from './Clock.vue'
import { useRoom, type View } from './link'
import { play, unlock } from './sound'
import { flag, many, number } from './words'

const props = defineProps<{ code: string; token: string }>()
const emit = defineEmits<{ gone: [own: boolean] }>()
let own = false // the player has left, nobody else did it
const { view, online, until, send } = useRoom(props.code, { token: props.token }, () => emit('gone', own))
const me = computed(() => view.value?.players.find((p) => p.id === view.value?.me))
const chooser = computed(() => view.value?.players.find((p) => p.id === view.value?.chooser))
const turn = computed(() => view.value?.players.find((p) => p.id === view.value?.turn))
const place = computed(() => 1 + (view.value?.players.filter((p) => p.score > (me.value?.score ?? 0)).length ?? 0))
const mine = computed(() => view.value?.chooser === view.value?.me)
const typed = ref('')
const stake = ref(0)
const field = ref<HTMLInputElement>()
const early = ref(false)
let calm = 0

const typing = (v?: View) => Boolean(v) && ((v!.phase === 'answer' && v!.turn === v!.me) || ((v!.phase === 'invent' || v!.phase === 'final') && !v!.players.find((p) => p.id === v!.me)?.done))
watch(view, async (now, was) => {
  if (!now) return
  if (typing(now) && now.phase !== was?.phase) {
    typed.value = ''
    await nextTick()
    field.value?.focus()
  }
  if (now.phase === 'stake' && was?.phase !== 'stake') stake.value = Math.min(now.most ?? 0, Math.max(100, Math.round((now.most ?? 0) / 200) * 100))
  if (now.phase === 'buzz' && was?.phase !== 'buzz') navigator.vibrate?.(40)
  if (now.phase === 'reveal' && was?.phase !== 'reveal' && me.value?.gain) play(me.value.gain > 0 ? 'good' : 'bad')
  if (now.phase === 'answer' && now.turn === now.me && was?.phase === 'buzz') navigator.vibrate?.([60, 40, 60])
  early.value = now.phase === 'reading' && now.wait > 0 || now.phase === 'buzz' && now.wait > 0
  clearTimeout(calm)
  if (now.phase === 'buzz' && early.value) calm = window.setTimeout(() => (early.value = false), now.wait)
})

function press() {
  unlock()
  if (view.value?.phase === 'buzz' && !early.value) play('press')
  send('press')
}
function answer() {
  if (typed.value.trim()) send('type', 0, 0, typed.value)
}

// The phone must not fall asleep in the middle of a question.
let lock: WakeLockSentinel | undefined
async function awake() {
  if (document.visibilityState === 'visible') lock = await navigator.wakeLock?.request('screen').catch(() => undefined)
}
void awake()
document.addEventListener('visibilitychange', awake)
onBeforeUnmount(() => {
  clearTimeout(calm)
  document.removeEventListener('visibilitychange', awake)
  void lock?.release()
})
function leave() {
  if (view.value?.phase !== 'lobby' && !confirm('Вийти з гри? Ваші бали зникнуть.')) return
  own = true
  send('leave')
}
</script>

<template>
  <main v-if="view && me" class="phone" @pointerdown.once="unlock">
    <header>
      <Block class="face" :face="me.face" :mood="view.phase === 'reveal' && me.gain ? (me.gain > 0 ? 'glad' : 'sad') : 'calm'" />
      <div><b>{{ me.name }}</b><span class="soft">{{ place }} місце</span></div>
      <output :class="{ bad: me.score < 0 }">{{ number(me.score) }}</output>
    </header>
    <Clock v-if="view.left >= 0" :key="view.phase" :until="until" :left="view.left" :paused="view.paused" />
    <p v-if="!online" class="error" role="status">Зв’язок зник, підключаюся…</p>
    <p v-if="view.paused" class="note" role="status">Пауза</p>

    <section class="body" :key="view.phase === 'reading' ? 'buzz' : view.phase">
      <template v-if="view.phase === 'lobby'">
        <Block class="hero" :face="me.face" mood="glad" />
        <h1>Ви в грі!</h1>
        <p class="soft">Чекаємо на всіх. Гру почне велика кнопка на ноутбуці.</p>
        <ul class="people"><li v-for="p in view.players" :key="p.id"><Block :face="p.face" />{{ p.name }}</li></ul>
        <button class="plain" @click="leave">Це не я / інший герой</button>
      </template>

      <template v-else-if="view.phase === 'board'">
        <template v-if="mine">
          <h1>Обирайте питання</h1>
          <div class="themes">
            <div v-for="(row, i) in view.board" :key="row.name">
              <h2>{{ row.name }}</h2>
              <div class="prices"><button v-for="(c, j) in row.cells" :key="j" :disabled="!c" :aria-label="c ? `${row.name}, ${c}` : 'Вже грали'" @click="send('choose', i, j)">{{ c || '' }}</button></div>
            </div>
          </div>
        </template>
        <template v-else><Block class="hero" :face="chooser?.face ?? 0" /><h1>Обирає {{ chooser?.name }}</h1></template>
      </template>

      <template v-else-if="view.phase === 'reading' || view.phase === 'buzz'">
        <p class="ask"><span v-if="view.flag" class="flag">{{ flag(view.flag) }}</span>{{ view.text }}</p>
        <button class="buzzer" :class="{ go: view.phase === 'buzz' && !early && !view.out }" :disabled="view.out" @pointerdown.prevent="press" @keydown.enter.prevent="press" @keydown.space.prevent="press">
          {{ view.out ? 'Ви вже відповідали' : early ? 'Зарано!' : view.phase === 'buzz' ? 'Я знаю!' : 'Читайте…' }}
        </button>
      </template>

      <template v-else-if="view.phase === 'answer'">
        <p class="ask"><span v-if="view.flag" class="flag">{{ flag(view.flag) }}</span>{{ view.text }}</p>
        <form v-if="view.turn === view.me" @submit.prevent="answer">
          <label for="answer">Ваша відповідь</label>
          <input id="answer" ref="field" v-model="typed" class="field" maxlength="60" autocomplete="off" autocapitalize="off" enterkeyhint="send" />
          <button class="main">Відповісти</button>
          <button v-if="view.players.length > 1" type="button" class="plain" @click="send('say')">Я скажу вголос</button>
        </form>
        <template v-else><Block class="hero" :face="turn?.face ?? 0" /><h1>Відповідає {{ turn?.name }}</h1></template>
      </template>

      <template v-else-if="view.phase === 'said'">
        <p class="soft">Правильна відповідь</p>
        <h1 class="right">{{ view.answer }}</h1>
        <template v-if="view.turn !== view.me">
          <p>{{ turn?.name }} відповідає вголос. Це правильно?</p>
          <div class="two"><button class="main" @click="send('verdict', 1)">Так</button><button class="main no" @click="send('verdict', 0)">Ні</button></div>
        </template>
        <p v-else>Рішення за іншими.</p>
      </template>

      <template v-else-if="view.phase === 'cat'">
        <h1>Кіт у мішку</h1>
        <template v-if="mine">
          <p>Це питання на {{ view.value }} треба віддати. Кому?</p>
          <div class="list"><button v-for="p in view.players.filter((p) => p.id !== view!.me)" :key="p.id" class="plain who" @click="send('give', p.id)"><Block :face="p.face" />{{ p.name }}</button></div>
        </template>
        <p v-else class="soft">{{ chooser?.name }} вирішує, кому його віддати.</p>
      </template>

      <template v-else-if="view.phase === 'choice' || view.phase === 'vote'">
        <p class="ask">{{ view.text }}</p>
        <p class="soft">{{ view.phase === 'choice' ? 'Яке слово мала на увазі нейромережа?' : 'Яке з цих слів справді вигадала нейромережа?' }}</p>
        <p v-if="me.done" class="note">Прийнято. Чекаємо на інших.</p>
        <div v-else class="list"><button v-for="(o, i) in view.options" :key="i" class="plain word" :disabled="o.own" @click="send('pick', i)">{{ o.text }}<small v-if="o.own">ваше слово</small></button></div>
      </template>

      <template v-else-if="view.phase === 'invent'">
        <p class="soft">Нейромережа вигадала річ. Придумайте їй назву, щоб усі повірили:</p>
        <p class="ask">{{ view.text }}</p>
        <p v-if="me.done" class="note">Ваше слово: {{ me.text }}</p>
        <form v-else @submit.prevent="answer">
          <label for="word">Ваше слово</label>
          <input id="word" ref="field" v-model="typed" class="field" maxlength="24" autocomplete="off" autocapitalize="off" autocorrect="off" spellcheck="false" enterkeyhint="send" />
          <button class="main">Готово</button>
        </form>
      </template>

      <template v-else-if="view.phase === 'reveal' || view.phase === 'votes'">
        <p class="soft">{{ view.phase === 'votes' ? 'Слово нейромережі' : 'Відповідь' }}</p>
        <h1 class="right">{{ view.phase === 'votes' ? view.options?.find((o) => o.right)?.text : view.answer }}</h1>
        <p v-if="me.gain" class="gain" :class="me.gain > 0 ? 'good' : 'bad'">{{ me.gain > 0 ? '+' : '' }}{{ number(me.gain) }}</p>
      </template>

      <template v-else-if="view.phase === 'stake'">
        <p class="soft">Фінал. Тема:</p>
        <h1>{{ view.theme }}</h1>
        <p v-if="me.done" class="note">Ставка: {{ number(me.stake) }}</p>
        <form v-else @submit.prevent="send('stake', stake)">
          <label for="stake">Скільки балів ставите?</label>
          <output class="stake">{{ number(stake) }}</output>
          <input id="stake" v-model.number="stake" type="range" min="0" :max="view.most" :step="(view.most ?? 0) % 100 ? 1 : 100" />
          <button class="main">Поставити</button>
        </form>
      </template>

      <template v-else-if="view.phase === 'final'">
        <p class="ask">{{ view.text }}</p>
        <p v-if="me.done" class="note">Ваша відповідь: {{ me.text }}</p>
        <form v-else @submit.prevent="answer">
          <label for="final">Відповідь. На кону {{ number(me.stake) }}</label>
          <input id="final" ref="field" v-model="typed" class="field" maxlength="60" autocomplete="off" autocapitalize="off" enterkeyhint="send" />
          <button class="main">Відповісти</button>
        </form>
      </template>

      <template v-else-if="view.phase === 'finalEnd'">
        <p class="soft">Відповідь</p>
        <h1 class="right">{{ view.answer }}</h1>
        <p class="gain" :class="me.right ? 'good' : 'bad'">{{ me.right ? '+' : '−' }}{{ number(me.stake) }}</p>
      </template>

      <template v-else>
        <Block class="hero" :face="me.face" :mood="place === 1 ? 'glad' : 'calm'" />
        <h1>{{ place === 1 ? 'Перемога!' : `${place} місце` }}</h1>
        <p>{{ me.correct }} {{ many(me.correct, 'правильна відповідь', 'правильні відповіді', 'правильних відповідей') }}<template v-if="me.fast">, найшвидше натискання {{ (me.fast / 1000).toFixed(2).replace('.', ',') }} с</template></p>
        <button class="plain" @click="leave">Вийти</button>
      </template>
    </section>

    <footer v-if="view.phase !== 'lobby'" aria-label="Рахунок">
      <span v-for="p in [...view.players].sort((a, b) => b.score - a.score)" :key="p.id" :class="{ me: p.id === view.me, off: !p.online }"><Block :face="p.face" :mood="p.online ? 'calm' : 'away'" />{{ p.name }} <b>{{ number(p.score) }}</b></span>
    </footer>
  </main>
  <main v-else class="phone wait"><p role="status">Підключаюся до кімнати {{ code }}…</p></main>
</template>

<style scoped>
.phone { min-height: 100dvh; max-width: 620px; margin: auto; display: flex; flex-direction: column; gap: 12px; padding: max(12px, env(safe-area-inset-top)) 16px max(10px, env(safe-area-inset-bottom)); }
.wait { place-content: center; text-align: center; }
header { display: flex; align-items: center; gap: 12px; }
header > div { display: grid; flex: 1; min-width: 0; line-height: 1.25; }
header b { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; font-size: 19px; }
output { font: 800 28px/1 var(--show); font-variant-numeric: tabular-nums; }
.face { width: 50px; }
.body { flex: 1; display: flex; flex-direction: column; justify-content: center; align-items: center; gap: 14px; text-align: center; animation: in .25s ease-out; }
.body h1 { font-size: clamp(24px, 7.5vw, 38px); max-width: 100%; overflow-wrap: anywhere; }
.body form { width: 100%; display: grid; gap: 12px; }
.hero { width: 130px; }
.ask { font-size: 20px; font-weight: 600; text-wrap: balance; }
.flag { display: block; font-size: 90px; line-height: 1.1; }
.note { padding: 12px 18px; border-radius: 14px; background: var(--card); font-weight: 600; align-self: center; }
.people { display: flex; flex-wrap: wrap; justify-content: center; gap: 12px; }
.people li { width: 76px; font-size: 14px; overflow-wrap: anywhere; }
.themes { width: 100%; display: grid; gap: 12px; }
.themes h2 { font-size: 15px; margin-bottom: 6px; text-align: left; }
.prices { display: grid; grid-template-columns: repeat(6, 1fr); gap: 6px; }
.prices button { min-height: 46px; border-radius: 10px; background: var(--card); border: 2px solid var(--line); font: 700 clamp(12px, 3.6vw, 16px)/1 var(--show); }
.prices button:disabled { background: none; border-style: dashed; }
.buzzer { width: min(74vw, 44dvh); aspect-ratio: 1; border-radius: 50%; background: var(--card); border: 6px solid var(--line); color: var(--soft); font: 800 clamp(20px, 6.5vw, 32px)/1.15 var(--show); padding: 12px; user-select: none; -webkit-user-select: none; transition: transform .08s; }
.buzzer.go { background: #ff5a4d; border-color: #ff9d8f; color: #1d1a3d; box-shadow: 0 12px 0 #b52f25; animation: call .8s infinite alternate ease-in-out; }
.buzzer:active { transform: translateY(8px); }
.right { color: var(--good); }
.gain { font: 800 44px/1 var(--show); animation: pop .4s cubic-bezier(.3, 1.7, .5, 1); }
.two { display: grid; grid-template-columns: 1fr 1fr; gap: 14px; width: 100%; }
.no { background: #ff8f9c; box-shadow: 0 5px 0 #a83a49; }
.list { width: 100%; display: grid; gap: 10px; }
.who { display: flex; align-items: center; gap: 14px; font-size: 19px; }
.who svg { width: 46px; }
.word { font-size: 20px; padding: 15px; }
.word small { display: block; font-weight: 400; }
.stake { font-size: 46px; }
input[type='range'] { width: 100%; height: 44px; accent-color: var(--gold); }
footer { display: flex; flex-wrap: wrap; justify-content: center; gap: 6px; }
footer span { display: flex; align-items: center; gap: 6px; padding: 5px 10px 5px 6px; border-radius: 12px; background: var(--card); border: 2px solid transparent; white-space: nowrap; font-size: 14px; }
footer svg { width: 26px; }
footer .me { border-color: var(--gold); }
@keyframes in { from { opacity: 0; transform: translateY(10px); } }
@keyframes pop { from { transform: scale(.3); } }
@keyframes call { to { transform: scale(1.04); } }
@media (max-height: 480px) and (orientation: landscape) { .body { gap: 8px; } .hero { width: 70px; } .buzzer { width: auto; aspect-ratio: auto; border-radius: 24px; min-height: 100px; padding: 12px 60px; } }
</style>
