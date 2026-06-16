<script setup>
import { ref, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import Sidebar from '../components/Sidebar.vue'
import { repoAPI, mrAPI } from '../api'
import { useToastStore } from '../stores/toast'
import { GitPullRequest } from 'lucide-vue-next'

const route = useRoute()
const router = useRouter()
const toast = useToastStore()

const owner = route.params.owner
const repoName = route.params.repo

const loading = ref(true)
const mrs = ref([])

function statusColor(s) { return s === 'open' ? 'bg-gh-success' : s === 'merged' ? 'bg-purple-600' : 'bg-gh-danger' }

onMounted(async () => {
  try {
    const { data: repoData } = await repoAPI.getByOwnerName(owner, repoName)
    const repoId = repoData.data?.id || repoData.id
    if (!repoId) { toast.error('Repository not found'); loading.value = false; return }
    const { data } = await mrAPI.list(repoId, { page: 1, page_size: 30 })
    mrs.value = data.data || []
  } catch (e) {
    toast.error('Failed to load merge requests')
  } finally { loading.value = false }
})
</script>
<template>
  <div class="flex h-screen">
    <Sidebar />
    <main class="flex-1 overflow-y-auto">
      <div class="border-b border-gh-border bg-gh-surface px-8 py-3 flex items-center gap-3">
        <GitPullRequest class="w-5 h-5 text-gh-muted" />
        <h2 class="font-semibold text-gh-text">{{ repoName }}</h2>
        <span class="text-gh-muted text-sm">Merge Requests</span>
      </div>
      <div v-if="loading" class="flex justify-center py-12">
        <div class="w-8 h-8 border-2 border-gh-accent/30 border-t-gh-accent rounded-full animate-spin"></div>
      </div>
      <div v-else-if="mrs.length === 0" class="text-center py-16">
        <div class="text-gh-muted text-4xl mb-4">~</div>
        <p class="text-gh-muted text-lg">No merge requests</p>
      </div>
      <div v-else class="max-w-4xl mx-auto px-8 py-4 space-y-3">
        <div v-for="mr in mrs" :key="mr.id" @click="router.push(`/${owner}/${repoName}/mr/${mr.id}`)"
          class="bg-gh-surface border border-gh-border rounded-gh p-4 cursor-pointer hover:border-gh-accent transition-colors">
          <div class="flex items-start justify-between">
            <div>
              <h3 class="font-semibold text-gh-text">{{ mr.title }}</h3>
              <p class="text-sm text-gh-muted mt-1">{{ mr.source }} → {{ mr.target }}</p>
            </div>
            <span :class="['text-xs px-2 py-0.5 rounded-full text-white font-medium', statusColor(mr.status)]">{{ mr.status }}</span>
          </div>
          <div class="flex items-center gap-4 mt-3 text-xs text-gh-muted">
            <span>{{ mr.author }}</span>
            <span>{{ mr.updated_at?.slice(0,10) || mr.updated }}</span>
          </div>
        </div>
      </div>
    </main>
  </div>
</template>
