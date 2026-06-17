import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { authAPI } from '../api'

function safeParse(key) {
  try {
    const v = localStorage.getItem(key)
    if (!v || v === 'undefined' || v === 'null') return null
    return JSON.parse(v)
  } catch {
    localStorage.removeItem(key)
    return null
  }
}

export const useAuthStore = defineStore('auth', () => {
  const user = ref(safeParse('gitua_user'))
  const rawToken = localStorage.getItem('gitua_token')
  const token = ref(rawToken && rawToken !== 'undefined' ? rawToken : '')

  const isLoggedIn = computed(() => !!token.value)

  async function login(email, password) {
    const { data } = await authAPI.login({ email, password })
    const payload = data.data || data
    token.value = payload.token
    user.value = payload.user
    localStorage.setItem('gitua_token', payload.token)
    localStorage.setItem('gitua_user', JSON.stringify(payload.user))
  }

  async function register(email, password, nickname) {
    await authAPI.register({ email, password, nickname })
  }

  function logout() {
    token.value = ''
    user.value = null
    localStorage.removeItem('gitua_token')
    localStorage.removeItem('gitua_user')
  }

  return { user, token, isLoggedIn, login, register, logout }
})
