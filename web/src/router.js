import { createRouter, createWebHistory } from 'vue-router'
import { currentUser, fetchMe } from './api'
import Login from './views/Login.vue'
import Player from './views/Player.vue'
import Admin from './views/Admin.vue'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/login', component: Login },
    { path: '/', component: Player },
    { path: '/admin', component: Admin, meta: { admin: true } },
  ],
})

router.beforeEach(async (to) => {
  if (currentUser.value === null) await fetchMe()
  if (to.path === '/login') {
    return currentUser.value ? '/' : true
  }
  if (!currentUser.value) return '/login'
  if (to.meta.admin && currentUser.value.role !== 'admin') return '/'
  return true
})

export default router
