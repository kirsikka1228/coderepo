<script setup>
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '../stores/auth'
import Sidebar from '../components/Sidebar.vue'
import { repoAPI } from '../api'
import { useToastStore } from '../stores/toast'
import { BookOpen, Star } from 'lucide-vue-next'

const router = useRouter()
const auth = useAuthStore()
const toast = useToastStore()

const loading = ref(true)
const repos = ref([])

onMounted(async () => {
  try {
    const { data } = await repoAPI.list()
    repos.value = (data.data || []).map(r => ({
      id: r.id, name: r.name, owner: auth.user?.nickname || 'me',
      description: r.description || '', is_private: r.is_private,
      updated: r.updated_at, language: r.language || '-',
      stars: r.stars_count || r.stars || 0
    }))
  } catch (e) {
    toast.error('Failed to load repositories')
  } finally { loading.value = false }
})

function goToRepo(r) { router.push(`/${r.owner}/${r.name}`) }
</script>
<template>
  <div class="flex h-screen">
    <Sidebar />
    <main class="flex-1 overflow-y-auto">
      <div class="max-w-5xl mx-auto px-8 py-8">
        <div class="mb-8">
          <h2 class="text-xl font-semibold text-gh-text">Welcome back</h2>
          <p class="text-gh-muted text-sm mt-1">Here are your repositories</p>
        </div>
        <div v-if="loading" class="space-y-4">
        <div v-for="i in 3" :key="i" class="bg-gh-surface border border-gh-border rounded-gh p-5 animate-pulse">
          <div class="h-4 bg-gh-border rounded w-48 mb-3"></div>
          <div class="h-3 bg-gh-border rounded w-full mb-2"></div>
          <div class="h-3 bg-gh-border rounded w-3/4"></div>
        </div>
      </div>
        <div v-else-if="repos.length === 0" class="text-center py-16">
        <div class="text-gh-muted text-4xl mb-4">~</div>
        <p class="text-gh-muted text-lg">No repositories yet</p>
        <p class="text-gh-muted text-sm mt-1">Create one to get started</p>
      </div>
        <div v-else class="grid grid-cols-1 md:grid-cols-2 gap-4">
          <article v-for="r in repos" :key="r.id" @click="goToRepo(r)"
            class="bg-gh-surface border border-gh-border rounded-gh p-5 cursor-pointer hover:border-gh-accent hover:-translate-y-0.5 transition-all duration-150 shadow-sm">
            <div class="flex items-start justify-between mb-2">
              <div class="flex items-center gap-2">
                <BookOpen class="w-5 h-5 text-gh-muted" />
                <h3 class="font-semibold text-gh-accent">{{ r.owner }}/<span class="font-bold">{{ r.name }}</span></h3>
              </div>
              <span class="text-xs px-2 py-0.5 rounded-full border border-gh-border text-gh-muted">{{ r.is_private ? 'Private' : 'Public' }}</span>
            </div>
            <p class="text-sm text-gh-muted mb-4 line-clamp-2">{{ r.description }}</p>
            <div class="flex items-center gap-4 text-xs text-gh-muted">
              <span class="flex items-center gap-1"><span class="w-2.5 h-2.5 rounded-full bg-gh-accent"></span>{{ r.language }}</span>
              <span class="flex items-center gap-1"><Star class="w-3.5 h-3.5" />{{ r.stars }}</span>
              <span>{{ r.updated?.slice(0,10) }}</span>
            </div>
          </article>
        </div>
      </div>
    </main>
  </div>
</template>
