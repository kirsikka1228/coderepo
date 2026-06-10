<script setup>
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '../stores/auth'

const router = useRouter()
const auth = useAuthStore()
const email = ref(''); const password = ref(''); const nickname = ref('')
const error = ref(''); const loading = ref(false)

async function handleRegister() {
  loading.value = true; error.value = ''
  try {
    await auth.register(email.value, password.value, nickname.value)
    router.push('/login')
  } catch (e) {
    error.value = e.response?.data?.msg || 'Registration failed'
  } finally { loading.value = false }
}
</script>
<template>
  <div class="min-h-screen flex items-center justify-center bg-gh-bg px-4">
    <div class="w-full max-w-[420px] bg-gh-surface border border-gh-border rounded-xl p-8 shadow-sm">
      <div class="text-center mb-8">
        <h1 class="text-2xl font-bold text-gh-text">gitua</h1>
        <p class="text-gh-muted text-sm mt-1">Create your account</p>
      </div>
      <form @submit.prevent="handleRegister" class="space-y-4">
        <div>
          <label class="block text-sm font-medium text-gh-text mb-1">Nickname</label>
          <input v-model="nickname" type="text" required minlength="2"
            class="w-full px-3 py-2 border border-gh-border rounded-gh text-sm focus:outline-none focus:ring-2 focus:ring-gh-accent/30 focus:border-gh-accent" />
        </div>
        <div>
          <label class="block text-sm font-medium text-gh-text mb-1">Email</label>
          <input v-model="email" type="email" required
            class="w-full px-3 py-2 border border-gh-border rounded-gh text-sm focus:outline-none focus:ring-2 focus:ring-gh-accent/30 focus:border-gh-accent" />
        </div>
        <div>
          <label class="block text-sm font-medium text-gh-text mb-1">Password</label>
          <input v-model="password" type="password" required minlength="6"
            class="w-full px-3 py-2 border border-gh-border rounded-gh text-sm focus:outline-none focus:ring-2 focus:ring-gh-accent/30 focus:border-gh-accent" />
        </div>
        <p v-if="error" class="text-gh-danger text-sm">{{ error }}</p>
        <button type="submit" :disabled="loading"
          class="w-full py-2 bg-gh-accent hover:bg-gh-accent-hover text-white rounded-gh text-sm font-medium transition-colors disabled:opacity-60">
          {{ loading ? 'Creating...' : 'Sign up' }}
        </button>
      </form>
      <p class="text-center text-sm text-gh-muted mt-6">
        Already have an account? <router-link to="/login" class="text-gh-accent hover:underline">Sign in</router-link>
      </p>
    </div>
  </div>
</template>
