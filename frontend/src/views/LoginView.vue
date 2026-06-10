<script setup>
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '../stores/auth'

const router = useRouter()
const auth = useAuthStore()
const email = ref('')
const password = ref('')
const error = ref('')
const loading = ref(false)

async function handleLogin() {
  if (!email.value || !password.value) return
  loading.value = true; error.value = ''
  try {
    await auth.login(email.value, password.value)
    router.push('/dashboard')
  } catch (e) {
    error.value = e.response?.data?.msg || 'Login failed'
  } finally { loading.value = false }
}
</script>
<template>
  <div class="min-h-screen flex items-center justify-center bg-gh-bg px-4">
    <div class="w-full max-w-[420px] bg-gh-surface border border-gh-border rounded-xl p-8 shadow-sm">
      <div class="text-center mb-8">
        <h1 class="text-2xl font-bold text-gh-text">gitua</h1>
        <p class="text-gh-muted text-sm mt-1">Sign in to your account</p>
      </div>
      <form @submit.prevent="handleLogin" class="space-y-4">
        <div v-if="loading" class="flex justify-center py-2">
          <div class="w-5 h-5 border-2 border-gh-accent/30 border-t-gh-accent rounded-full animate-spin"></div>
        </div>
        <div>
          <label class="block text-sm font-medium text-gh-text mb-1">Email</label>
          <input v-model="email" type="email" required
            class="w-full px-3 py-2 border border-gh-border rounded-gh text-sm focus:outline-none focus:ring-2 focus:ring-gh-accent/30 focus:border-gh-accent" />
        </div>
        <div>
          <label class="block text-sm font-medium text-gh-text mb-1">Password</label>
          <input v-model="password" type="password" required
            class="w-full px-3 py-2 border border-gh-border rounded-gh text-sm focus:outline-none focus:ring-2 focus:ring-gh-accent/30 focus:border-gh-accent" />
        </div>
        <p v-if="error" class="text-gh-danger text-sm">{{ error }}</p>
        <button type="submit" :disabled="loading"
          class="w-full py-2 bg-gh-accent hover:bg-gh-accent-hover text-white rounded-gh text-sm font-medium transition-colors disabled:opacity-60">
          {{ loading ? 'Signing in...' : 'Sign in' }}
        </button>
      </form>
      <p class="text-center text-sm text-gh-muted mt-6">
        New here? <router-link to="/register" class="text-gh-accent hover:underline">Create an account</router-link>
      </p>
    </div>
  </div>
</template>
