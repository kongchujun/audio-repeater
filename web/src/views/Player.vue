<script setup>
import { computed, nextTick, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import { marked } from 'marked'
import { api } from '../api'

const tracks = ref([])
const track = ref(null)
const subs = ref([])
const audio = ref(null)
const listEl = ref(null)

const playing = ref(false)
const currentTime = ref(0)
const duration = ref(0)
const rate = ref(1)
const loopIndex = ref(-1) // subtitle index being loop-repeated, -1 = off
const rates = [0.5, 0.75, 1, 1.25, 1.5, 2]

// --- shadowing practice (record & compare) ---
const practiceIndex = ref(-1)
const recording = ref(false)
const recordings = reactive({}) // subtitle index -> object URL of my recording
const playingMine = ref(false)
const micError = ref('')
let mediaRecorder = null
let recChunks = []
let myAudio = null
let stopAt = null // pause main audio when it reaches this time
let afterStop = null // callback once the segment finishes (compare mode)

// --- AI explain chat ---
const chatOpen = ref(false)
const chatSentence = ref('')
const chatContext = ref('')
const chatMessages = ref([])
const chatInput = ref('')
const chatLoading = ref(false)
const chatError = ref('')
const chatListEl = ref(null)

const activeIndex = computed(() => {
  const t = currentTime.value
  return subs.value.findIndex((s) => t >= s.start && t < s.end)
})

onMounted(async () => {
  tracks.value = await api('/api/tracks')
  if (tracks.value.length) selectTrack(tracks.value[0])
})

async function selectTrack(t) {
  track.value = t
  loopIndex.value = -1
  chatOpen.value = false
  practiceIndex.value = -1
  stopMine()
  for (const k of Object.keys(recordings)) {
    URL.revokeObjectURL(recordings[k])
    delete recordings[k]
  }
  subs.value = await api(`/api/tracks/${t.id}/subtitles`)
  await nextTick()
  audio.value.src = `/api/tracks/${t.id}/audio`
  audio.value.playbackRate = rate.value
}

function playLine(i) {
  const s = subs.value[i]
  if (!s || !audio.value) return
  audio.value.currentTime = s.start
  audio.value.play()
  if (loopIndex.value !== -1) loopIndex.value = i
}

function toggleLoop(i) {
  loopIndex.value = loopIndex.value === i ? -1 : i
  if (loopIndex.value === i) playLine(i)
}

function onTimeUpdate() {
  const a = audio.value
  if (!a) return
  currentTime.value = a.currentTime
  // Practice playback: stop at the end of the segment, then run the
  // compare callback if one is queued.
  if (stopAt !== null && a.currentTime >= stopAt) {
    a.pause()
    stopAt = null
    const cb = afterStop
    afterStop = null
    if (cb) cb()
    return
  }
  const s = subs.value[loopIndex.value]
  // Single-sentence loop: jump back once we pass the end of the looped line.
  if (s && (a.currentTime >= s.end || a.currentTime < s.start - 0.3)) {
    a.currentTime = s.start
    if (a.paused) a.play()
  }
}

function togglePlay() {
  const a = audio.value
  if (!a || !track.value) return
  a.paused ? a.play() : a.pause()
}

function setRate(r) {
  rate.value = r
  if (audio.value) audio.value.playbackRate = r
}

function fmt(t) {
  if (!isFinite(t)) return '0:00'
  const m = Math.floor(t / 60)
  const s = Math.floor(t % 60)
  return `${m}:${String(s).padStart(2, '0')}`
}

function seek(e) {
  const a = audio.value
  if (!a || !duration.value) return
  const rect = e.currentTarget.getBoundingClientRect()
  a.currentTime = ((e.clientX - rect.left) / rect.width) * duration.value
}

// Keep the active line visible while playing.
watch(activeIndex, (i) => {
  if (i < 0 || !listEl.value) return
  const el = listEl.value.children[i]
  el?.scrollIntoView({ block: 'center', behavior: 'smooth' })
})

function onKey(e) {
  if (e.code === 'Escape' && chatOpen.value) {
    chatOpen.value = false
    return
  }
  if (e.target.tagName === 'INPUT' || e.target.tagName === 'SELECT') return
  if (e.code === 'Space') {
    e.preventDefault()
    togglePlay()
  } else if (e.code === 'ArrowLeft' || e.code === 'ArrowRight') {
    e.preventDefault()
    const cur = activeIndex.value
    const next = e.code === 'ArrowLeft' ? Math.max(0, cur - 1) : Math.min(subs.value.length - 1, cur + 1)
    playLine(next)
  }
}
onMounted(() => window.addEventListener('keydown', onKey))
onBeforeUnmount(() => window.removeEventListener('keydown', onKey))

// --- shadowing practice ---

function togglePractice(i) {
  micError.value = ''
  practiceIndex.value = practiceIndex.value === i ? -1 : i
}

function playOriginalOnce(i, then) {
  const s = subs.value[i]
  if (!s || !audio.value) return
  stopMine()
  loopIndex.value = -1 // loop would fight the segment stop
  audio.value.currentTime = s.start
  stopAt = s.end
  afterStop = then || null
  audio.value.play()
}

async function startRecording() {
  micError.value = ''
  try {
    const stream = await navigator.mediaDevices.getUserMedia({ audio: true })
    recChunks = []
    mediaRecorder = new MediaRecorder(stream)
    mediaRecorder.ondataavailable = (e) => {
      if (e.data.size) recChunks.push(e.data)
    }
    const i = practiceIndex.value
    mediaRecorder.onstop = () => {
      stream.getTracks().forEach((t) => t.stop())
      const blob = new Blob(recChunks, { type: mediaRecorder.mimeType })
      if (recordings[i]) URL.revokeObjectURL(recordings[i])
      recordings[i] = URL.createObjectURL(blob)
      recording.value = false
    }
    audio.value?.pause()
    stopMine()
    mediaRecorder.start()
    recording.value = true
  } catch (e) {
    micError.value = `无法使用麦克风: ${e.message}(浏览器要求 HTTPS 或 localhost 才允许录音)`
  }
}

function stopRecording() {
  if (mediaRecorder && recording.value) mediaRecorder.stop()
}

function playMine(i, then) {
  const url = recordings[i]
  if (!url) return
  audio.value?.pause()
  stopAt = null
  stopMine()
  myAudio = new Audio(url)
  playingMine.value = true
  myAudio.onended = () => {
    playingMine.value = false
    if (then) then()
  }
  myAudio.play()
}

function stopMine() {
  if (myAudio) {
    myAudio.pause()
    myAudio = null
  }
  playingMine.value = false
}

function compareLine(i) {
  playOriginalOnce(i, () => playMine(i))
}

onBeforeUnmount(() => {
  stopMine()
  if (recording.value) stopRecording()
  for (const k of Object.keys(recordings)) URL.revokeObjectURL(recordings[k])
})

// --- AI explain ---

function renderMd(text) {
  return marked.parse(text)
}

function scrollChat() {
  nextTick(() => {
    if (chatListEl.value) chatListEl.value.scrollTop = chatListEl.value.scrollHeight
  })
}

function explainLine(i) {
  const s = subs.value[i]
  if (!s) return
  chatSentence.value = s.text
  chatContext.value = [subs.value[i - 1]?.text, s.text, subs.value[i + 1]?.text].filter(Boolean).join('\n')
  chatMessages.value = []
  chatError.value = ''
  chatOpen.value = true
  sendChat('请解析这句话的意思、语法结构和重点词汇。')
}

function ask() {
  const text = chatInput.value.trim()
  if (!text || chatLoading.value) return
  chatInput.value = ''
  sendChat(text)
}

async function sendChat(text) {
  chatError.value = ''
  const history = chatMessages.value
    .filter((m) => m.content)
    .map((m) => ({ role: m.role, content: m.content }))
  chatMessages.value.push({ role: 'user', content: text })
  const assistant = reactive({ role: 'assistant', content: '' })
  chatMessages.value.push(assistant)
  chatLoading.value = true
  scrollChat()
  try {
    const res = await fetch('/api/explain', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        title: track.value?.title || '',
        sentence: chatSentence.value,
        context: chatContext.value,
        messages: [...history, { role: 'user', content: text }],
      }),
    })
    if (!res.ok) {
      const data = await res.json().catch(() => ({}))
      throw new Error(data.error || `HTTP ${res.status}`)
    }
    const reader = res.body.getReader()
    const decoder = new TextDecoder()
    while (true) {
      const { done, value } = await reader.read()
      if (done) break
      assistant.content += decoder.decode(value, { stream: true })
      scrollChat()
    }
    if (!assistant.content) assistant.content = '(没有收到回复)'
  } catch (e) {
    chatMessages.value.pop() // drop the empty assistant bubble
    chatError.value = e.message
    scrollChat()
  } finally {
    chatLoading.value = false
  }
}
</script>

<template>
  <div class="player-layout">
    <aside class="card track-list">
      <h2>音频列表</h2>
      <p v-if="!tracks.length" class="muted">还没有音频,请到管理页上传。</p>
      <button
        v-for="t in tracks"
        :key="t.id"
        class="track-item"
        :class="{ active: track && track.id === t.id }"
        @click="selectTrack(t)"
      >
        {{ t.title }}
      </button>
    </aside>

    <section class="card player-main">
      <template v-if="track">
        <h2>{{ track.title }}</h2>
        <div ref="listEl" class="subtitle-list">
          <div v-for="(s, i) in subs" :key="i" class="sub-item">
            <div
              class="sub-line"
              :class="{ active: i === activeIndex, looping: i === loopIndex }"
              @click="playLine(i)"
            >
              <span class="sub-time">{{ fmt(s.start) }}</span>
              <span class="sub-text">{{ s.text }}</span>
              <button class="line-btn" title="AI 解析这句话" @click.stop="explainLine(i)">✨</button>
              <button
                class="line-btn"
                :class="{ shown: i === practiceIndex }"
                title="跟读练习(录音对比)"
                @click.stop="togglePractice(i)"
              >
                🎙️
              </button>
              <button
                class="line-btn"
                :title="i === loopIndex ? '取消单句循环' : '单句循环'"
                @click.stop="toggleLoop(i)"
              >
                {{ i === loopIndex ? '🔁' : '↻' }}
              </button>
            </div>
            <div v-if="i === practiceIndex" class="practice-bar">
              <button class="pb-btn" @click="playOriginalOnce(i)">▶ 原音</button>
              <button
                class="pb-btn rec"
                :class="{ on: recording }"
                @click="recording ? stopRecording() : startRecording()"
              >
                {{ recording ? '⏹ 停止录音' : '⏺ 录音' }}
              </button>
              <button class="pb-btn" :disabled="!recordings[i] || recording" @click="playMine(i)">
                {{ playingMine ? '🔊 播放中…' : '▶ 我的录音' }}
              </button>
              <button class="pb-btn" :disabled="!recordings[i] || recording" @click="compareLine(i)">
                🆚 对比
              </button>
              <span v-if="micError" class="error mic-error">{{ micError }}</span>
            </div>
          </div>
        </div>

        <div class="controls">
          <button class="play-btn" @click="togglePlay">{{ playing ? '⏸' : '▶' }}</button>
          <span class="time">{{ fmt(currentTime) }} / {{ fmt(duration) }}</span>
          <div class="progress" @click="seek">
            <div class="progress-bar" :style="{ width: duration ? (currentTime / duration) * 100 + '%' : '0%' }" />
          </div>
          <div class="rate-group">
            <button
              v-for="r in rates"
              :key="r"
              class="rate-btn"
              :class="{ active: rate === r }"
              @click="setRate(r)"
            >
              {{ r }}x
            </button>
          </div>
          <span v-if="loopIndex !== -1" class="loop-tag" @click="loopIndex = -1">🔁 单句循环中 ✕</span>
        </div>
      </template>
      <p v-else class="muted center">选择左侧的音频开始精听</p>

      <audio
        ref="audio"
        @timeupdate="onTimeUpdate"
        @play="playing = true"
        @pause="playing = false"
        @loadedmetadata="duration = audio.duration"
      />
    </section>

    <div v-if="chatOpen" class="chat-overlay" @click.self="chatOpen = false">
      <aside class="card chat-panel">
      <div class="chat-head">
        <span>✨ AI 句子解析</span>
        <button class="ghost small" @click="chatOpen = false">✕</button>
      </div>
      <blockquote class="chat-sentence">{{ chatSentence }}</blockquote>
      <div ref="chatListEl" class="chat-messages">
        <div v-for="(m, i) in chatMessages" :key="i" class="chat-msg" :class="m.role">
          <div v-if="m.role === 'assistant'" class="md" v-html="renderMd(m.content)" />
          <template v-else>{{ m.content }}</template>
        </div>
        <p v-if="chatLoading && !chatMessages[chatMessages.length - 1]?.content" class="muted typing">思考中…</p>
        <p v-if="chatError" class="error">{{ chatError }}</p>
      </div>
      <form class="chat-input" @submit.prevent="ask">
        <input v-model="chatInput" placeholder="继续追问,例如:用这个短语造个句" :disabled="chatLoading" />
        <button type="submit" :disabled="chatLoading || !chatInput.trim()">发送</button>
      </form>
      </aside>
    </div>
  </div>
</template>
