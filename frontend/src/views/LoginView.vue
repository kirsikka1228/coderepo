<script setup>
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '../stores/auth'
import { FolderGit2 } from 'lucide-vue-next'

const router = useRouter()
const auth = useAuthStore()
const email = ref('')
const password = ref('')
const error = ref('')
const loading = ref(false)

async function handleLogin() {
  if (!email.value || !password.value) { error.value = '请填写所有字段'; return }
  loading.value = true; error.value = ''
  try {
    await auth.login(email.value, password.value)
    router.push('/dashboard')
  } catch (e) {
    error.value = e.response?.data?.msg || '登录失败'
  } finally { loading.value = false }
}
</script>
<template>
  <div class="min-h-screen flex items-center justify-center bg-gh-bg px-4 animate-fade-in">
    <div class="w-full max-w-[420px] bg-gh-surface border border-gh-border rounded-xl p-8 shadow-sm">
      <div class="text-center mb-8">
        <FolderGit2 class="w-10 h-10 text-gh-accent mx-auto mb-3" />
        <h1 class="text-2xl font-bold text-gh-text">Gitua</h1>
        <p class="text-gh-muted text-sm mt-1">登录你的账号</p>
      </div>
      <form @submit.prevent="handleLogin" class="space-y-4">
        <div>
          <label class="block text-sm font-medium text-gh-text mb-1">邮箱</label>
          <input v-model="email" type="email" required autocomplete="email"
            class="w-full px-3 py-2 border border-gh-border rounded-gh text-sm focus:outline-none focus:ring-2 focus:ring-gh-accent/30 focus:border-gh-accent transition-shadow" placeholder="you@example.com" />
        </div>
        <div>
          <label class="block text-sm font-medium text-gh-text mb-1">密码</label>
          <input v-model="password" type="password" required autocomplete="current-password"
            class="w-full px-3 py-2 border border-gh-border rounded-gh text-sm focus:outline-none focus:ring-2 focus:ring-gh-accent/30 focus:border-gh-accent transition-shadow" placeholder="••••••••" />
        </div>
        <p v-if="error" class="text-gh-danger text-sm bg-red-50 border border-red-200 rounded-gh px-3 py-2">{{ error }}</p>
        <button type="submit" :disabled="loading"
          class="w-full py-2 bg-gh-accent hover:bg-gh-accent-hover text-white rounded-gh text-sm font-medium transition-colors disabled:opacity-60">
          {{ loading ? '登录中...' : '登录' }}
        </button>
      </form>
      <p class="text-center text-sm text-gh-muted mt-6">
        还没有账号？<router-link to="/register" class="text-gh-accent hover:underline">注册</router-link>
      </p>
    </div>
  </div>
</template>
