import { ref } from 'vue'

export const currentUser = ref(null)

export async function api(path, options = {}) {
  const res = await fetch(path, {
    headers: options.body instanceof FormData ? {} : { 'Content-Type': 'application/json' },
    ...options,
  })
  const data = await res.json().catch(() => ({}))
  if (!res.ok) {
    const err = new Error(data.error || `HTTP ${res.status}`)
    err.status = res.status
    throw err
  }
  return data
}

export async function fetchMe() {
  try {
    currentUser.value = await api('/api/me')
  } catch {
    currentUser.value = null
  }
  return currentUser.value
}
