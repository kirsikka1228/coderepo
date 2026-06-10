<script setup>
import { ref } from 'vue'
import { useRoute } from 'vue-router'
import Sidebar from '../components/Sidebar.vue'
import { GitPullRequest, GitMerge } from 'lucide-vue-next'

const route = useRoute()
const owner = route.params.owner
const repo = route.params.repo

const loading = ref(false)
const mrs = ref([
  { id: 1, title: 'Add user authentication', source: 'feat/auth', target: 'main', status: 'open', author: 'lonius', updated: '2h ago' },
  { id: 2, title: 'Fix file upload quota check', source: 'fix/quota', target: 'main', status: 'merged', author: 'lonius', updated: '1d ago' },
  { id: 3, title: 'Update README', source: 'docs/readme', target: 'main', status: 'open', author: 'lonius', updated: '3d ago' },
])

function statusColor(s) { return s === 'open' ? 'bg-gh-success' : s === 'merged' ? 'bg-purple-600' : 'bg-gh-danger' }
</script>
<template>
  <div class="flex h-screen">
    <Sidebar />
    <main class="flex-1 overflow-y-auto">
      <div class="border-b border-gh-border bg-gh-surface px-8 py-3 flex items-center gap-3">
        <GitPullRequest class="w-5 h-5 text-gh-muted" />
        <h2 class="font-semibold text-gh-text">{{ repo }}</h2>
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
        <div v-for="mr in mrs" :key="mr.id" @click="$router.push(`/${owner}/${repo}/mr/${mr.id}`)"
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
            <span>{{ mr.updated }}</span>
          </div>
        </div>
      </div>
    </main>
  </div>
</template>
