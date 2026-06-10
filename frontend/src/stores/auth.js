import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { authAPI } from '../api'

export const useAuthStore = defineStore('auth', () => {
  const user = ref(JSON.parse(localStorage.getItem('gitua_user') || 'null'))
  const token = ref(localStorage.getItem('gitua_token') || '')
  const isLoggedIn = computed(() => !!token.value)

  async function login(email, password) {
    const { data } = await authAPI.login({ email, password })
    token.value = data.token
    user.value = data.user
    localStorage.setItem('gitua_token', data.token)
    localStorage.setItem('gitua_user', JSON.stringify(data.user))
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
