import { defineStore } from 'pinia'
import { ref } from 'vue'

export const useToastStore = defineStore('toast', () => {
  const toasts = ref([])
  let id = 0

  function add(msg, type = 'info', duration = 3000) {
    const t = { id: ++id, msg, type, duration }
    toasts.value.push(t)
    setTimeout(() => remove(t.id), duration)
    return t.id
  }

  function remove(tid) {
    toasts.value = toasts.value.filter(t => t.id !== tid)
  }

  function success(msg) { return add(msg, 'success') }
  function error(msg) { return add(msg, 'error') }
  function info(msg) { return add(msg, 'info') }

  return { toasts, success, error, info, remove }
})
