<script setup>
import { useRouter } from 'vue-router'
import { api, currentUser } from './api'

const router = useRouter()

async function logout() {
  await api('/api/logout', { method: 'POST' })
  currentUser.value = null
  router.push('/login')
}
</script>

<template>
  <header v-if="currentUser" class="topbar">
    <span class="brand">🎧 精听播放器</span>
    <nav>
      <RouterLink to="/">播放</RouterLink>
      <RouterLink v-if="currentUser.role === 'admin'" to="/admin">管理</RouterLink>
    </nav>
    <span class="spacer" />
    <span class="who">{{ currentUser.username }}</span>
    <button class="ghost" @click="logout">退出</button>
  </header>
  <main>
    <RouterView />
  </main>
</template>
