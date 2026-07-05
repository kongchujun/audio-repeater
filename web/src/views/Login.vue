<script setup>
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { api, currentUser } from '../api'

const router = useRouter()
const username = ref('')
const password = ref('')
const error = ref('')

async function login() {
  error.value = ''
  try {
    currentUser.value = await api('/api/login', {
      method: 'POST',
      body: JSON.stringify({ username: username.value, password: password.value }),
    })
    router.push('/')
  } catch (e) {
    error.value = e.message
  }
}
</script>

<template>
  <div class="login-wrap">
    <form class="card login-card" @submit.prevent="login">
      <h1>🎧 精听播放器</h1>
      <input v-model="username" placeholder="用户名" autocomplete="username" autofocus />
      <input v-model="password" type="password" placeholder="密码" autocomplete="current-password" />
      <button type="submit">登录</button>
      <p v-if="error" class="error">{{ error }}</p>
    </form>
  </div>
</template>
