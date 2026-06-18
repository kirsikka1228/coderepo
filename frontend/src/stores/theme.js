import { defineStore } from 'pinia'
import { ref, watchEffect } from 'vue'

export const useThemeStore = defineStore('theme', () => {
  const dark = ref(localStorage.getItem('gitua_dark') === 'true')
  watchEffect(() => {
    document.documentElement.classList.toggle('dark', dark.value)
    localStorage.setItem('gitua_dark', dark.value)
  })
  function toggle() { dark.value = !dark.value }
  return { dark, toggle }
})
