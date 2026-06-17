<script setup>
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '../stores/auth'
import { FolderGit2 } from 'lucide-vue-next'

const router = useRouter()
const auth = useAuthStore()
const email = ref(''); const password = ref(''); const nickname = ref('')
const error = ref(''); const loading = ref(false)

async function handleRegister() {
  if (!nickname.value || !email.value || !password.value) { error.value = '请填写所有字段'; return }
  loading.value = true; error.value = ''
  try {
    await auth.register(email.value, password.value, nickname.value)
    router.push('/login')
  } catch (e) {
    error.value = e.response?.data?.msg || '注册失败'
  } finally { loading.value = false }
}
</script>
<template>
  <div class="min-h-screen flex items-center justify-center bg-gh-bg px-4 animate-fade-in">
    <div class="w-full max-w-[420px] bg-gh-surface border border-gh-border rounded-xl p-8 shadow-sm">
      <div class="text-center mb-8">
        <FolderGit2 class="w-10 h-10 text-gh-accent mx-auto mb-3" />
        <h1 class="text-2xl font-bold text-gh-text">Gitua</h1>
        <p class="text-gh-muted text-sm mt-1">创建你的账号</p>
      </div>
      <form @submit.prevent="handleRegister" class="space-y-4">
        <div>
          <label class="block text-sm font-medium text-gh-text mb-1">昵称</label>
          <input v-model="nickname" type="text" required minlength="2"
            class="w-full px-3 py-2 border border-gh-border rounded-gh text-sm focus:outline-none focus:ring-2 focus:ring-gh-accent/30 focus:border-gh-accent transition-shadow" placeholder="你的昵称" />
        </div>
        <div>
          <label class="block text-sm font-medium text-gh-text mb-1">邮箱</label>
          <input v-model="email" type="email" required autocomplete="email"
            class="w-full px-3 py-2 border border-gh-border rounded-gh text-sm focus:outline-none focus:ring-2 focus:ring-gh-accent/30 focus:border-gh-accent transition-shadow" placeholder="you@example.com" />
        </div>
        <div>
          <label class="block text-sm font-medium text-gh-text mb-1">密码</label>
          <input v-model="password" type="password" required minlength="6" autocomplete="new-password"
            class="w-full px-3 py-2 border border-gh-border rounded-gh text-sm focus:outline-none focus:ring-2 focus:ring-gh-accent/30 focus:border-gh-accent transition-shadow" placeholder="至少6个字符" />
        </div>
        <p v-if="error" class="text-gh-danger text-sm bg-red-50 border border-red-200 rounded-gh px-3 py-2">{{ error }}</p>
        <button type="submit" :disabled="loading"
          class="w-full py-2 bg-gh-accent hover:bg-gh-accent-hover text-white rounded-gh text-sm font-medium transition-colors disabled:opacity-60">
          {{ loading ? '注册中...' : '注册' }}
        </button>
      </form>
      <p class="text-center text-sm text-gh-muted mt-6">
        已有账号？<router-link to="/login" class="text-gh-accent hover:underline">登录</router-link>
      </p>
    </div>
  </div>
</template>
