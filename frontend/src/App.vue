<script setup>
import { RouterView } from 'vue-router'
import { useToastStore } from './stores/toast'
import { X, CheckCircle, AlertCircle, Info } from 'lucide-vue-next'
const toast = useToastStore()
</script>
<template>
  <RouterView v-slot="{ Component }">
    <Transition name="fade" mode="out-in">
      <component :is="Component" />
    </Transition>
  </RouterView>
  <div class="fixed top-4 right-4 z-50 space-y-2 w-80">
    <TransitionGroup name="toast">
      <div v-for="t in toast.toasts" :key="t.id"
        :class="['flex items-start gap-3 px-4 py-3 rounded-gh border shadow-lg text-sm',
          t.type === 'success' ? 'bg-green-50 border-green-200 text-green-800' :
          t.type === 'error' ? 'bg-red-50 border-red-200 text-red-800' :
          'bg-blue-50 border-blue-200 text-blue-800']">
        <CheckCircle v-if="t.type === 'success'" class="w-4 h-4 mt-0.5 shrink-0" />
        <AlertCircle v-else-if="t.type === 'error'" class="w-4 h-4 mt-0.5 shrink-0" />
        <Info v-else class="w-4 h-4 mt-0.5 shrink-0" />
        <span class="flex-1">{{ t.msg }}</span>
        <button @click="toast.remove(t.id)" class="shrink-0 opacity-60 hover:opacity-100"><X class="w-4 h-4" /></button>
      </div>
    </TransitionGroup>
  </div>
</template>
<style scoped>
.fade-enter-active, .fade-leave-active { transition: opacity 0.15s ease; }
.fade-enter-from, .fade-leave-to { opacity: 0; }
.toast-enter-active { transition: all 0.3s ease-out; }
.toast-leave-active { transition: all 0.2s ease-in; }
.toast-enter-from { opacity: 0; transform: translateX(20px); }
.toast-leave-to { opacity: 0; transform: translateX(20px); }
</style>
