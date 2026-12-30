<script setup lang="ts">
import { computed, nextTick, onMounted, ref, watch } from 'vue'
import { useAwake } from './awake'
import Block from './Block.vue'
import Clock from './Clock.vue'
import Code from './Code.vue'
import { keep, load, save } from './keep'
import { post, useRoom, type Person } from './link'
import { settle, tv } from './remote'
import { loud, play, toggle, unlock } from './sound'
import Television from './Television.vue'
import { flag, many, number } from './words'

const props = defineProps<{ code: string; theme: string }>()
defineEmits<{ theme: [] }>()
const key = load(`key-${props.code}`)
const lost = ref(!key)
const { view, online, until, send } = useRoom(props.code, { key }, () => {
  save(`key-${props.code}`, '')
  lost.value = true
}, (code, key) => {
  keep(code, key)
  location.hash = `#/screen/${code}`
})
useAwake()
const menu = ref<HTMLDialogElement>()
const opening = ref(false)
function pult() {
  opening.value = true
  menu.value?.showModal()
}
const next = () => send('skip', 0, 0, view.value?.phase)
const pause = () => send('pause', view.value?.paused ? 0 : 1)
const press = () => {
  unlock()
  send('start')
}
const own = ref('')
const loaded = ref('')
const wrong = ref('')
const hosts = ref<string[]>([])
const host = ref('')

const home = ['localhost', '127.0.0.1', '[::1]'].includes(location.hostname)
/** Phones cannot open "localhost", so the code holds the address of this computer in the Wi-Fi. */
const address = computed(() => `${location.protocol}//${home && host.value ? `${host.value}${location.port ? `:${location.port}` : ''}` : location.host}/#/${props.code}`)
const door = computed(() => address.value.replace(/^https?:\/\/|\/#.*$/g, ''))
onMounted(async () => {
  if (!home) return
  const here = await fetch('/api/here').then((r) => r.json(), () => ({ addresses: [] }))
  hosts.value = here.addresses
  host.value = here.addresses[0] ?? ''
})

const v = computed(() => view.value)
const by = (id?: number) => v.value?.players.find((p) => p.id === id)
const sorted = computed(() => [...(v.value?.players ?? [])].sort((a, b) => b.score - a.score))
const opened = computed(() => v.value && ['buzz', 'answer', 'said', 'reveal', 'choice', 'cat'].includes(v.value.phase))
const mood = (p: Person) => (!p.online ? 'away' : ['reveal', 'votes', 'finalEnd', 'buzz'].includes(v.value!.phase) && p.gain ? (p.gain > 0 ? 'glad' : 'sad') : v.value!.phase === 'end' && p === sorted.value[0] ? 'glad' : 'calm')

watch(view, (now, was) => {
  if (!now || !was) return
  if (now.phase === 'buzz' && was.phase === 'answer') play('bad')
  if (now.phase === was.phase) return
  if ((now.phase === 'buzz' && was.phase !== 'answer') || now.phase === 'choice' || now.phase === 'invent') play('open')
  else if (now.phase === 'answer') play('press')
  else if (now.phase === 'cat') play('cat')
  else if (now.phase === 'reveal') play(now.players.some((p) => p.gain > 0) ? 'good' : 'bad')
  else if (now.phase === 'votes') play('good')
  else if (now.phase === 'end') play('end')
})

// A remote control has no pointer: after every change the main button is under it again.
watch(() => [view.value?.phase, view.value?.players.length, lost.value], async ([phase], [was]) => {
  await nextTick()
  settle(phase !== was)
})
/** Waiting is not for a hasty OK: while people think, it stops the clock instead of skipping. */
const seen = computed(() => ['reveal', 'votes', 'finalEnd'].includes(view.value?.phase ?? ''))

async function upload(body: string | File) {
  wrong.value = loaded.value = ''
  try {
    const got = await post<{ themes: number; finals: number }>(`/api/rooms/${props.code}/pack`, body, { 'X-Key': key })
    loaded.value = `Додано ${got.themes} ${many(got.themes, 'тему', 'теми', 'тем')}. Вони випадуть першими`
  } catch (e) {
    wrong.value = (e as Error).message
  }
}
function file(e: Event) {
  const input = e.target as HTMLInputElement
  if (input.files?.[0]) void upload(input.files[0])
  input.value = ''
}
function keys(e: KeyboardEvent) {
  if ((e.target as HTMLElement).closest('input, textarea, button, dialog')) return
  if (e.code === 'Space' || e.key === 'MediaPlayPause') pause()
  else if (!tv.value && (e.code === 'ArrowRight' || e.code === 'Enter')) next()
  else return
  e.preventDefault()
}
const example = '# Наша родина\nУ якому місті познайомилися мама й тато? = Львів / у Львові\n…ще п’ять питань, від легкого до важкого\n\n# Дача | фінал\nСкільки яблунь у саду? = 7 / сім'
</script>

<template>
  <main v-if="lost" class="lost"><h1>Цю гру веде інший екран</h1><p class="soft">Або кімнату вже закрито.</p><a class="main" href="#/">На початок</a></main>
  <main v-else-if="v" class="screen" tabindex="-1" @keydown="keys" @pointerdown.once="unlock">
    <header>
      <a href="#/" class="name">Хто перший</a>
      <span v-if="v.phase !== 'lobby'" class="room">Кімната <b>{{ code }}</b></span>
      <span v-if="v.round && v.phase !== 'end'" class="soft">Раунд {{ v.round }} з {{ v.rounds }}</span>
      <span class="tools">
        <button v-if="v.left >= 0" class="plain" :data-first="seen ? undefined : ''" @click="pause">{{ v.paused ? 'Грати' : 'Пауза' }}</button>
        <button v-if="v.left >= 0" class="plain" :data-first="seen ? '' : undefined" @click="next">{{ seen ? 'Далі' : 'Пропустити' }}</button>
        <button class="plain" @click="pult">Пульт</button>
      </span>
    </header>
    <p v-if="!online" class="error" role="status">Зв’язок із сервером зник, підключаюся…</p>
    <Clock v-if="v.left >= 0" :key="v.phase" :until="until" :left="v.left" :paused="v.paused" @second="play('tick')" />

    <section v-if="v.phase === 'lobby'" class="lobby">
      <div class="door">
        <Code :text="address" />
        <p class="digits" :aria-label="`Код кімнати ${code}`">{{ code }}</p>
        <p class="soft address">{{ address }}</p>
        <label v-if="hosts.length > 1">Не відкривається? Інша мережа: <select v-model="host"><option v-for="h in hosts" :key="h">{{ h }}</option></select></label>
      </div>
      <div class="come">
        <h1>{{ v.players.length ? 'Хто грає' : 'Наведіть камеру телефона на код' }}</h1>
        <p class="soft">Телефон має бути в тому самому Wi-Fi, що й ноутбук. Інтернет не потрібен.</p>
        <TransitionGroup name="fall" tag="ul" class="crowd"><li v-for="p in v.players" :key="p.id"><Block :face="p.face" :mood="p.online ? 'glad' : 'away'" /><b>{{ p.name }}</b></li></TransitionGroup>
        <fieldset><legend>Скільки раундів</legend><button v-for="n in 3" :key="n" type="button" class="plain" :class="{ on: v.rounds === n }" :aria-pressed="v.rounds === n" @click="send('rounds', n)">{{ n }}</button><span class="soft">{{ ['до пів години', 'близько години', 'на весь вечір'][v.rounds - 1] }}</span></fieldset>
        <div class="start"><button class="main" data-first :disabled="!v.players.length" @click="press">Почати гру</button><button class="plain" @click="pult">Свої питання{{ v.mine ? `: ${v.mine}` : '' }}</button></div>
        <Television v-if="!tv" :code="code" :pass="key" :host="door" />
      </div>
    </section>

    <section v-else-if="v.phase === 'board'" class="board">
      <p class="turn"><Block :face="by(v.chooser)?.face ?? 0" />Обирає {{ by(v.chooser)?.name }}</p>
      <div class="grid">
        <div v-for="(row, i) in v.board" :key="row.name" class="line" :style="{ '--n': i }">
          <h2>{{ row.name }}</h2>
          <button v-for="(c, j) in row.cells" :key="j" :disabled="!c" :style="{ '--d': i + j }" :aria-label="c ? `${row.name}, ${c}` : 'Вже грали'" @click="send('choose', i, j)">{{ c || '' }}</button>
        </div>
      </div>
    </section>

    <section v-else-if="opened" class="question" :style="{ '--x': `${((v.at?.[1] ?? 0) - 2.5) * 12}vw`, '--y': `${((v.at?.[0] ?? 0) - 2.5) * 10}vh` }">
      <p class="theme">{{ v.theme }} <b>{{ v.value }}</b></p>
      <template v-if="v.phase === 'cat'">
        <svg class="sack" viewBox="0 0 200 190" aria-hidden="true"><path d="M58 70 L48 20 L82 48 H118 L152 20 L142 70Z" fill="#ff9d3c" stroke="#1d1a3d" stroke-width="5" stroke-linejoin="round" /><path d="M52 66 C10 100 14 180 60 182 H140 C186 180 190 100 148 66 C130 84 70 84 52 66Z" fill="#b98652" stroke="#1d1a3d" stroke-width="5" /><circle cx="82" cy="60" r="7" fill="#1d1a3d" /><circle cx="118" cy="60" r="7" fill="#1d1a3d" /><path d="M94 68 H106 L100 74Z" fill="#1d1a3d" /></svg>
        <h1>Кіт у мішку!</h1><p class="big soft">{{ by(v.chooser)?.name }} віддає це питання комусь іншому</p>
      </template>
      <template v-else>
        <div v-if="v.flag" class="flag">{{ flag(v.flag) }}</div>
        <h1 :class="{ long: (v.text?.length ?? 0) > 90 }">{{ v.text }}</h1>
        <p v-if="v.phase === 'choice'" class="big soft">Яке слово мала на увазі нейромережа?</p>
        <ul v-if="v.options" class="options"><li v-for="(o, i) in v.options" :key="i" :class="{ yes: o.right, no: v.phase === 'reveal' && !o.right }">{{ o.text }}<span><Block v-for="id in o.votes" :key="id" :face="by(id)?.face ?? 0" /></span></li></ul>
        <p v-if="v.phase === 'buzz'" class="big call">{{ v.judged ? `${v.typed ? `«${v.typed}» — ні.` : 'Час вийшов.'} Хто ще знає?` : 'Хто перший?' }}</p>
        <div v-if="v.phase === 'answer'" class="speaks"><Block :face="by(v.turn)?.face ?? 0" /><p class="big">Відповідає {{ by(v.turn)?.name }}</p></div>
        <template v-if="(v.phase === 'reveal' && !v.options) || v.phase === 'said'">
          <p class="answer">{{ v.answer }}</p>
          <p v-if="v.phase === 'reveal' && v.typed && !v.good" class="big soft">{{ by(v.turn)?.name }}: «{{ v.typed }}»</p>
        </template>
        <div v-if="v.phase === 'said'" class="start"><p class="big">{{ by(v.turn)?.name }}: це правильно?</p><button class="main" data-first @click="send('verdict', 1)">Так</button><button class="plain" @click="send('verdict', 0)">Ні</button></div>
        <button v-if="v.judged && (v.phase === 'reveal' || v.phase === 'buzz')" class="plain" @click="send('overrule')">{{ v.good ? 'Не зараховувати' : `Зарахувати: ${by(v.turn)?.name ?? ''}` }}</button>
      </template>
    </section>

    <section v-else-if="v.phase === 'invent' || v.phase === 'vote' || v.phase === 'votes'" class="question">
      <p class="theme">Вигадай слово</p>
      <h1>{{ v.text }}</h1>
      <p v-if="v.phase === 'invent'" class="big soft">Нейромережа придумала річ і назву. Напишіть на телефоні свою, щоб інші повірили саме вам.</p>
      <p v-else-if="v.phase === 'vote'" class="big soft">Яке слово вигадала нейромережа?</p>
      <ul v-if="v.options" class="options"><li v-for="(o, i) in v.options" :key="i" :class="{ yes: o.right }">{{ o.text }}<small v-if="v.phase === 'votes'">{{ o.by ? by(o.by)?.name : 'нейромережа' }}</small><span><Block v-for="id in o.votes" :key="id" :face="by(id)?.face ?? 0" /></span></li></ul>
    </section>

    <section v-else-if="v.phase !== 'end'" class="question">
      <p class="theme">Фінал: {{ v.theme }}</p>
      <h1 v-if="v.phase === 'stake'">Скільки ви готові поставити?</h1>
      <h1 v-else>{{ v.text }}</h1>
      <p v-if="v.phase === 'stake'" class="big soft">Вгадали: бали додаються. Ні: віднімаються.</p>
      <template v-if="v.phase === 'finalEnd'">
        <p class="answer">{{ v.answer }}</p>
        <ul class="results"><li v-for="p in v.players" :key="p.id" :class="p.right ? 'good' : 'bad'"><Block :face="p.face" />{{ p.name }}: {{ p.text ? `«${p.text}»` : 'мовчить' }} <b>{{ p.right ? '+' : '−' }}{{ number(p.stake) }}</b><button class="plain" @click="send('overrule', p.id)">{{ p.right ? 'Не зараховувати' : 'Зарахувати' }}</button></li></ul>
      </template>
    </section>

    <section v-else class="podium">
      <div class="paper" aria-hidden="true"><i v-for="n in 40" :key="n" :style="{ left: `${(n * 37) % 100}%`, animationDelay: `${(n % 10) * 0.23}s`, background: ['#ffc531', '#ff7a59', '#5ad1a4', '#6fb7ff', '#f58ad0'][n % 5] }" /></div>
      <h1>{{ sorted[0]?.name }}: перемога!</h1>
      <ol><li v-for="(p, i) in sorted" :key="p.id" :style="{ '--h': Math.max(0, 3 - i), '--i': sorted.length - i }"><Block :face="p.face" :mood="i ? 'calm' : 'glad'" /><b>{{ p.name }}</b><span class="step">{{ number(p.score) }}<small>{{ p.correct }} {{ many(p.correct, 'правильна', 'правильні', 'правильних') }}</small></span></li></ol>
      <div class="start"><button class="main" data-first @click="press">Ще раз</button><a class="plain" href="#/">Нова кімната</a></div>
    </section>

    <footer v-if="v.phase !== 'lobby' && v.phase !== 'end'" aria-label="Рахунок">
      <div v-for="p in v.players" :key="p.id" :class="{ turn: opened && v.turn === p.id && v.phase !== 'reveal', ready: p.done, out: p.out }">
        <Block :face="p.face" :mood="mood(p)" /><p><b>{{ p.name }}</b><output :class="{ bad: p.score < 0 }">{{ number(p.score) }}</output></p>
        <Transition name="gain"><em v-if="p.gain && v.phase !== 'board'" :key="p.gain" :class="p.gain > 0 ? 'good' : 'bad'">{{ p.gain > 0 ? '+' : '' }}{{ number(p.gain) }}</em></Transition>
      </div>
    </footer>

    <dialog ref="menu" aria-label="Пульт" @close="opening = false, settle()" @click.self="menu?.close()">
      <div class="menu">
        <header><h2>Пульт</h2><button class="plain" @click="menu?.close()">Закрити</button></header>
        <p class="chips"><button class="plain" :aria-pressed="loud" @click="toggle()">Звуки: {{ loud ? 'так' : 'ні' }}</button><button class="plain" @click="$emit('theme')">{{ theme === 'light' ? 'Темна тема' : 'Світла тема' }}</button><button v-if="v.phase === 'board'" class="plain" @click="send('round'), menu?.close()">Закінчити раунд</button></p>
        <template v-if="v.players.length">
          <h3>Гравці</h3>
          <ul class="edit"><li v-for="p in v.players" :key="p.id"><b>{{ p.name }}</b><span>{{ number(p.score) }}</span><button class="plain" :aria-label="`${p.name}: мінус 100`" @click="send('fix', p.id, -100)">−100</button><button class="plain" :aria-label="`${p.name}: плюс 100`" @click="send('fix', p.id, 100)">+100</button><button class="plain" @click="send('kick', p.id)">Прибрати</button></li></ul>
        </template>
        <template v-if="opening && !tv && v.phase !== 'lobby'"><h3>Телевізор</h3><Television :code="code" :pass="key" :host="door" /></template>
        <h3>Свої питання</h3>
        <p class="soft">Напишіть теми: шість питань у кожній, від легкого до важкого. Або завантажте файл: такий самий текст чи пакет SIGame (.siq).</p>
        <textarea v-model="own" class="field" rows="8" :placeholder="example" aria-label="Текст питань"></textarea>
        <p v-if="wrong" class="error" role="alert">{{ wrong }}</p><p v-if="loaded" class="good" role="status">{{ loaded }}</p>
        <p class="chips"><button class="main" :disabled="!own.trim()" @click="upload(own)">Додати</button><label class="plain">Файл<input type="file" class="hidden" accept=".txt,.siq,text/plain" @change="file" /></label></p>
        <p v-if="!tv" class="soft">Пробіл: пауза. Стрілка праворуч: далі.</p>
      </div>
    </dialog>
  </main>
  <main v-else class="lost"><p role="status">Відкриваю кімнату {{ code }}…</p></main>
</template>

<style scoped>
.lost { min-height: 100dvh; display: grid; place-content: center; justify-items: center; gap: 18px; text-align: center; padding: 20px; }
a { color: inherit; text-decoration: none; }
a.main { color: var(--on-gold); }
.screen { min-height: 100dvh; display: flex; flex-direction: column; gap: clamp(10px, 1.6vh, 20px); padding: clamp(12px, 2vw, 28px); outline: none; overflow-x: clip; }
header { display: flex; flex-wrap: wrap; align-items: center; gap: 8px 22px; }
.name { font: 900 21px/1 var(--show); }
.room { font-size: 19px; }
.tools { display: flex; flex-wrap: wrap; gap: 8px; margin-left: auto; }
section { flex: 1; min-height: 0; }
.lobby { display: grid; grid-template-columns: minmax(260px, 36vw) 1fr; gap: clamp(24px, 5vw, 80px); align-items: center; }
.door { text-align: center; }
.door svg { width: min(100%, 56vh); aspect-ratio: 1; overflow: hidden; border-radius: 22px; }
.digits { font: 900 clamp(50px, 8vw, 110px)/1.1 var(--show); letter-spacing: .06em; }
.address { overflow-wrap: anywhere; }
select { font: inherit; color: inherit; background: var(--card); border: 2px solid var(--line); border-radius: 8px; padding: 6px; }
.come { display: grid; gap: 20px; }
.come h1 { font-size: clamp(28px, 4vw, 58px); }
.crowd { display: flex; flex-wrap: wrap; gap: 18px; min-height: 120px; }
.crowd li { width: 104px; text-align: center; overflow-wrap: anywhere; }
fieldset { border: 0; padding: 0; margin: 0; display: flex; flex-wrap: wrap; align-items: center; gap: 10px; }
legend { padding: 0 0 8px; }
fieldset .on { background: var(--gold); border-color: var(--gold); color: var(--on-gold); }
.start { display: flex; flex-wrap: wrap; align-items: center; justify-content: center; gap: 14px; }
.lobby .start { justify-content: start; }
.start .main { font-size: 22px; }
.board { display: flex; flex-direction: column; gap: 12px; }
.turn { display: flex; align-items: center; gap: 12px; font: 800 clamp(20px, 2.4vw, 34px)/1.1 var(--show); }
.turn svg { width: 54px; }
.grid { flex: 1; display: grid; grid-auto-rows: 1fr; gap: 8px; }
.line { display: grid; grid-template-columns: minmax(150px, 2.2fr) repeat(6, 1fr); gap: 8px; }
.line h2 { display: flex; align-items: center; padding: 8px 14px; border-radius: 12px; background: var(--deep); font-size: clamp(14px, 1.65vw, 25px); font-weight: 700; overflow-wrap: anywhere; }
.line button { min-height: 52px; border-radius: 12px; background: var(--card); color: var(--gold); font: 800 clamp(16px, 2.3vw, 38px)/1 var(--show); border-bottom: 5px solid var(--line); transition: transform .12s, background .12s; animation: lay .45s cubic-bezier(.3, 1.4, .5, 1) backwards; animation-delay: calc(var(--d) * 45ms); }
:root[data-theme='light'] .line button { color: var(--ink); }
.line button:hover:not(:disabled) { background: var(--gold); color: var(--on-gold); transform: translateY(-3px); }
.line button:disabled { background: none; border: 2px dashed var(--dim); opacity: 1; }
.question { display: flex; flex-direction: column; align-items: center; justify-content: center; gap: clamp(12px, 2.6vh, 30px); text-align: center; animation: grow .4s cubic-bezier(.2, .9, .3, 1); }
.question h1 { font-size: clamp(28px, 4.6vw, 76px); max-width: 22em; overflow-wrap: anywhere; }
.question h1.long { font-size: clamp(24px, 3.4vw, 54px); }
.theme { padding: 8px 20px; border-radius: 99px; background: var(--card); font-size: clamp(16px, 1.7vw, 25px); }
.theme b { font-family: var(--show); }
.big { font-size: clamp(18px, 2.1vw, 32px); text-wrap: balance; }
.call { padding: 12px 34px; border-radius: 16px; background: #ff5a4d; color: #1d1a3d; font-weight: 800; animation: pop .35s cubic-bezier(.3, 1.7, .5, 1); }
.flag { font-size: clamp(120px, 26vh, 300px); line-height: 1; }
.answer { font: 900 clamp(34px, 6vw, 100px)/1.1 var(--show); color: var(--good); overflow-wrap: anywhere; animation: pop .4s cubic-bezier(.3, 1.6, .5, 1); }
.speaks { display: grid; justify-items: center; gap: 8px; animation: pop .35s cubic-bezier(.3, 1.6, .5, 1); }
.speaks svg { width: clamp(110px, 20vh, 220px); }
.sack { width: clamp(150px, 26vh, 300px); animation: wiggle .5s 5; }
.options { width: min(1100px, 100%); display: grid; grid-template-columns: repeat(auto-fit, minmax(min(380px, 100%), 1fr)); gap: 12px; }
.options li { min-height: 78px; display: flex; flex-wrap: wrap; align-items: center; justify-content: center; gap: 4px 14px; padding: 10px 18px; border-radius: 16px; background: var(--card); border: 3px solid var(--line); font: 700 clamp(20px, 2.5vw, 38px)/1.15 var(--show); overflow-wrap: anywhere; transition: opacity .3s; }
.options small { font: 400 17px/1.3 'Onest Variable', sans-serif; color: var(--soft); }
.options span { display: flex; }
.options svg { width: 42px; }
.options .yes { background: var(--good); border-color: var(--good); color: #0c2a1c; }
:root[data-theme='light'] .options .yes { color: #fff; }
.options .yes small { color: inherit; }
.options .no { opacity: .55; }
.results { display: grid; gap: 8px; font-size: clamp(17px, 1.8vw, 26px); }
.results li { display: flex; flex-wrap: wrap; align-items: center; gap: 12px; }
.results svg { width: 46px; }
.results .plain { color: var(--ink); font-size: 16px; }
.podium { position: relative; display: flex; flex-direction: column; align-items: center; justify-content: space-evenly; gap: 20px; text-align: center; }
.podium h1 { font-size: clamp(32px, 5.4vw, 84px); }
.podium ol { display: flex; flex-wrap: wrap; justify-content: center; align-items: end; gap: 14px; }
.podium li { width: clamp(110px, 13vw, 200px); display: grid; justify-items: center; font-size: 20px; animation: fall .6s cubic-bezier(.3, 1.4, .5, 1) backwards; animation-delay: calc(var(--i) * .3s); }
.podium li svg { width: 72%; }
.step { width: 100%; margin-top: 6px; padding: 14px 6px; min-height: calc(76px + var(--h) * 5vh); border-radius: 14px 14px 0 0; background: var(--card); border-top: 6px solid var(--gold); font: 800 clamp(20px, 2.4vw, 36px)/1.2 var(--show); }
.step small { display: block; font: 400 15px/1.3 'Onest Variable', sans-serif; color: var(--soft); }
.paper { position: absolute; inset: 0; pointer-events: none; overflow: hidden; }
.paper i { position: absolute; top: -30px; width: 12px; height: 20px; border-radius: 3px; animation: rain 3.4s linear infinite; }
footer { display: flex; flex-wrap: wrap; justify-content: center; gap: 10px; }
footer > div { position: relative; display: flex; align-items: center; gap: 10px; padding: 8px 18px 8px 10px; border-radius: 16px; background: var(--card); border: 3px solid transparent; }
footer svg { width: 52px; }
footer b { display: block; line-height: 1.2; }
output { font: 800 24px/1 var(--show); font-variant-numeric: tabular-nums; }
footer .turn { font: inherit; border-color: var(--gold); }
footer .ready { border-color: var(--good); }
footer .out { opacity: .6; }
em { position: absolute; right: 10px; top: -20px; padding: 3px 10px; border-radius: 9px; background: var(--deep); font: 800 18px/1.2 var(--show); }
.gain-enter-active { transition: .35s cubic-bezier(.3, 1.6, .5, 1); }
.gain-enter-from { transform: translateY(34px) scale(.4); opacity: 0; }
.fall-enter-active { animation: fall .6s cubic-bezier(.3, 1.5, .5, 1); }
.fall-leave-active { transition: .2s; }
.fall-leave-to { opacity: 0; transform: scale(.3); }
dialog { width: min(760px, 94vw); max-height: 90dvh; padding: 0; border: 3px solid var(--line); border-radius: 22px; background: var(--back); color: var(--ink); }
dialog::backdrop { background: rgb(10 8 30 / .7); }
.menu { display: grid; gap: 14px; padding: 22px; }
.menu header { justify-content: space-between; }
.chips { display: flex; flex-wrap: wrap; gap: 10px; }
.menu .field { font-size: 16px; }
.menu label { cursor: pointer; }
.menu label:focus-within { outline: 3px solid var(--gold); }
.edit { display: grid; gap: 8px; }
.edit li { display: flex; flex-wrap: wrap; align-items: center; gap: 8px; }
.edit b { flex: 1; min-width: 90px; overflow-wrap: anywhere; }
@keyframes lay { from { transform: translateY(-40px); opacity: 0; } }
@keyframes grow { from { transform: translate(var(--x, 0), var(--y, 0)) scale(.15); opacity: 0; } }
@keyframes pop { from { transform: scale(.3); opacity: 0; } }
@keyframes wiggle { 25% { transform: rotate(-6deg); } 75% { transform: rotate(6deg); } }
@keyframes fall { from { transform: translateY(-50vh) rotate(-25deg); opacity: 0; } }
@keyframes rain { to { transform: translateY(105vh) rotate(700deg); } }
/* A television gives a page about 960 by 540, and some of them hide the edges. */
:root[data-tv] .screen { padding: 3vh 3.5vw; }
@media (min-width: 821px) and (max-height: 640px) {
  .screen { gap: 8px; }
  .board { gap: 6px; }
  .turn svg { width: 34px; }
  .turn { font-size: 20px; }
  .grid { gap: 5px; }
  .line { gap: 5px; }
  .line h2 { padding: 3px 10px; font-size: clamp(12px, 1.6vw, 17px); }
  .line button { min-height: 36px; border-bottom-width: 3px; font-size: 20px; }
  .tools .plain { padding: 7px 12px; }
  footer { flex-wrap: nowrap; gap: 6px; }
  footer > div { min-width: 0; max-width: 122px; gap: 6px; padding: 4px 8px 4px 5px; }
  footer p { min-width: 0; }
  footer svg { width: 30px; }
  footer b { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; font-size: 14px; }
  output { font-size: 19px; }
  .question { gap: 12px; }
  .question h1 { font-size: 38px; }
  .question h1.long { font-size: 27px; }
  .theme { padding: 5px 16px; }
  .options { gap: 8px; }
  .options li { min-height: 56px; padding: 6px 14px; font-size: 22px; }
  .options svg { width: 32px; }
  .lobby { gap: 32px; }
  .door svg { width: min(100%, 44vh); }
  .digits { font-size: 48px; }
  .come { gap: 10px; }
  .come h1 { font-size: 28px; }
  .crowd { min-height: 70px; gap: 4px 10px; }
  .crowd li { width: 60px; font-size: 13px; line-height: 1.2; }
  .crowd svg { width: 46px; margin: auto; }
  .flag { font-size: 110px; }
}
@media (max-width: 820px) {
  .lobby { grid-template-columns: 1fr; }
  .door svg { max-width: 260px; }
  .line { grid-template-columns: repeat(6, 1fr); }
  .line h2 { grid-column: 1 / -1; }
  footer > div { padding: 4px 10px 4px 6px; }
  footer svg { width: 34px; }
}
</style>
