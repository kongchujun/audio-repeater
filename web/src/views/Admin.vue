<script setup>
import { onMounted, ref } from 'vue'
import { api } from '../api'

const tracks = ref([])
const users = ref([])
const msg = ref('')
const err = ref('')

const title = ref('')
const mp3File = ref(null)
const srtFile = ref(null)
const uploading = ref(false)

const newUsername = ref('')
const newPassword = ref('')

async function refresh() {
  ;[tracks.value, users.value] = await Promise.all([api('/api/tracks'), api('/api/users')])
}
onMounted(refresh)

function flash(ok, text) {
  msg.value = ok ? text : ''
  err.value = ok ? '' : text
  setTimeout(() => ((msg.value = ''), (err.value = '')), 4000)
}

async function upload() {
  if (!title.value.trim() || !mp3File.value?.files[0] || !srtFile.value?.files[0]) {
    flash(false, '标题、MP3 和 SRT 都不能为空')
    return
  }
  const fd = new FormData()
  fd.append('title', title.value.trim())
  fd.append('mp3', mp3File.value.files[0])
  fd.append('srt', srtFile.value.files[0])
  uploading.value = true
  try {
    await api('/api/tracks', { method: 'POST', body: fd })
    title.value = ''
    mp3File.value.value = srtFile.value.value = ''
    flash(true, '上传成功')
    refresh()
  } catch (e) {
    flash(false, e.message)
  } finally {
    uploading.value = false
  }
}

async function deleteTrack(t) {
  if (!confirm(`删除「${t.title}」及其音频文件?`)) return
  await api(`/api/tracks/${t.id}`, { method: 'DELETE' })
  refresh()
}

async function createUser() {
  try {
    await api('/api/users', {
      method: 'POST',
      body: JSON.stringify({ username: newUsername.value.trim(), password: newPassword.value }),
    })
    newUsername.value = newPassword.value = ''
    flash(true, '用户已创建')
    refresh()
  } catch (e) {
    flash(false, e.message)
  }
}

async function deleteUser(u) {
  if (!confirm(`删除用户「${u.username}」?`)) return
  await api(`/api/users/${u.id}`, { method: 'DELETE' })
  refresh()
}
</script>

<template>
  <div class="admin-layout">
    <p v-if="msg" class="flash ok">{{ msg }}</p>
    <p v-if="err" class="flash error">{{ err }}</p>

    <section class="card">
      <h2>上传音频</h2>
      <form class="upload-form" @submit.prevent="upload">
        <input v-model="title" placeholder="标题,例如:老友记 S01E01" />
        <label>MP3 文件 <input ref="mp3File" type="file" accept=".mp3,audio/mpeg" /></label>
        <label>SRT 字幕 <input ref="srtFile" type="file" accept=".srt" /></label>
        <button type="submit" :disabled="uploading">{{ uploading ? '上传中…' : '上传' }}</button>
      </form>
    </section>

    <section class="card">
      <h2>音频管理</h2>
      <p v-if="!tracks.length" class="muted">暂无音频</p>
      <table v-else>
        <thead><tr><th>标题</th><th>上传时间</th><th></th></tr></thead>
        <tbody>
          <tr v-for="t in tracks" :key="t.id">
            <td>{{ t.title }}</td>
            <td class="muted">{{ t.created_at }}</td>
            <td><button class="danger" @click="deleteTrack(t)">删除</button></td>
          </tr>
        </tbody>
      </table>
    </section>

    <section class="card">
      <h2>用户管理</h2>
      <form class="user-form" @submit.prevent="createUser">
        <input v-model="newUsername" placeholder="用户名" />
        <input v-model="newPassword" type="password" placeholder="密码(至少 4 位)" />
        <button type="submit">创建普通用户</button>
      </form>
      <table>
        <thead><tr><th>用户名</th><th>角色</th><th></th></tr></thead>
        <tbody>
          <tr v-for="u in users" :key="u.id">
            <td>{{ u.username }}</td>
            <td>{{ u.role === 'admin' ? '管理员' : '普通用户' }}</td>
            <td><button v-if="u.role !== 'admin'" class="danger" @click="deleteUser(u)">删除</button></td>
          </tr>
        </tbody>
      </table>
    </section>
  </div>
</template>
