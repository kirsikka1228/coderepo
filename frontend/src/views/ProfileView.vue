<script setup>
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '../stores/auth'
import { useToastStore } from '../stores/toast'
import api from '../api'
import { User, Mail, Clock, Save } from 'lucide-vue-next'

const router = useRouter()
const auth = useAuthStore()
const toast = useToastStore()
const nickname = ref(auth.user?.nickname || '')
const saving = ref(false)
const createdAt = ref(auth.user?.created_at || '')

async function saveProfile() {
  if (!nickname.value) { toast.error('昵称不能为空'); return }
  saving.value = true
  try {
    await api.put('/users/profile', { nickname: nickname.value })
    auth.user.nickname = nickname.value
    localStorage.setItem('gitua_user', JSON.stringify(auth.user))
    toast.success('个人资料已更新')
  } catch (e) { toast.error(e.response?.data?.msg || '更新失败') }
  finally { saving.value = false }
}
</script>
<template>
    <main class="flex-1 overflow-y-auto animate-fade-in">
      <div class="max-w-2xl mx-auto px-8 py-12">
        <h2 class="text-xl font-semibold text-gh-text mb-8">个人中心</h2>
        
        <div class="bg-gh-surface border border-gh-border rounded-xl p-6 mb-6">
          <div class="flex items-center gap-4 mb-6">
            <div class="w-16 h-16 rounded-full bg-gh-accent/10 flex items-center justify-center">
              <User class="w-8 h-8 text-gh-accent" />
            </div>
            <div>
              <h3 class="text-lg font-semibold text-gh-text">{{ auth.user?.nickname }}</h3>
              <p class="text-sm text-gh-muted flex items-center gap-1"><Mail class="w-3.5 h-3.5" /> {{ auth.user?.email }}</p>
            </div>
          </div>

          <form @submit.prevent="saveProfile" class="space-y-4">
            <div>
              <label class="block text-sm font-medium text-gh-text mb-1">昵称</label>
              <input v-model="nickname" class="w-full px-3 py-2 border border-gh-border rounded-gh text-sm focus:outline-none focus:ring-2 focus:ring-gh-accent/30 transition-shadow" />
            </div>
            <div>
              <label class="block text-sm font-medium text-gh-text mb-1">邮箱</label>
              <input :value="auth.user?.email" disabled class="w-full px-3 py-2 border border-gh-border rounded-gh text-sm bg-gh-bg text-gh-muted" />
            </div>
            <div>
              <label class="block text-sm font-medium text-gh-text mb-1">注册时间</label>
              <input :value="createdAt?.slice(0, 10)" disabled class="w-full px-3 py-2 border border-gh-border rounded-gh text-sm bg-gh-bg text-gh-muted" />
            </div>
            <button type="submit" :disabled="saving" class="flex items-center gap-2 px-5 py-2 bg-gh-accent text-white rounded-gh text-sm font-medium hover:bg-gh-accent-hover disabled:opacity-60 transition-colors">
              <Save class="w-4 h-4" /> {{ saving ? '保存中...' : '保存修改' }}
            </button>
          </form>
        </div>
      </div>
    </main>
</template>
