<script setup>
import { ref } from 'vue'
import { useRoute } from 'vue-router'
import Sidebar from '../components/Sidebar.vue'
import { GitPullRequest, GitMerge, ArrowLeft } from 'lucide-vue-next'

const route = useRoute()
const owner = route.params.owner
const repo = route.params.repo
const mrId = route.params.id

const mr = ref({
  title: 'Add user authentication', source: 'feat/auth', target: 'main',
  status: 'open', author: 'lonius', description: 'Implements JWT-based auth flow',
  has_conflicts: false
})

const diffLines = ref([
  { type: 'add', line: 1, content: '+func NewAuthHandler(svc AuthService) *AuthHandler {' },
  { type: 'add', line: 2, content: '+\treturn &AuthHandler{authService: svc}' },
  { type: 'normal', line: 3, content: ' func (h *AuthHandler) Login(c *gin.Context) {' },
  { type: 'del', line: 4, content: '-\ttoken := generateToken(user.ID)' },
  { type: 'add', line: 5, content: '+\ttoken, err := h.authService.Login(ctx, req)' },
])

function diffColor(t) { return t === 'add' ? 'bg-green-50 text-green-800' : t === 'del' ? 'bg-red-50 text-red-800' : '' }
</script>
<template>
  <div class="flex h-screen">
    <Sidebar />
    <main class="flex-1 overflow-y-auto">
      <div class="border-b border-gh-border bg-gh-surface px-6 py-2 flex items-center gap-4">
        <button @click="$router.back()" class="flex items-center gap-1 text-sm text-gh-muted hover:text-gh-text"><ArrowLeft class="w-4 h-4" />Back</button>
        <span class="text-sm text-gh-text font-medium">{{ repo }}</span>
        <span class="text-xs px-2 py-0.5 rounded-full text-white font-medium bg-gh-success">{{ mr.status }}</span>
      </div>
      <div class="max-w-4xl mx-auto px-6 py-6">
        <div class="mb-6">
          <h1 class="text-2xl font-semibold text-gh-text">{{ mr.title }}</h1>
          <div class="flex items-center gap-3 mt-2 text-sm text-gh-muted">
            <span>{{ mr.author }}</span>
            <span class="font-mono text-xs bg-gh-bg px-1.5 py-0.5 rounded">{{ mr.source }} → {{ mr.target }}</span>
          </div>
        </div>
        <div class="border border-gh-border rounded-gh overflow-hidden bg-gh-surface">
          <div class="bg-gh-bg border-b border-gh-border px-4 py-2 text-xs text-gh-muted font-medium">
            Changes
          </div>
          <div class="font-mono text-sm leading-relaxed">
            <div v-for="(d, i) in diffLines" :key="i" :class="['flex', diffColor(d.type)]">
              <span class="text-right text-gh-muted text-xs select-none w-10 pr-3 py-0.5 shrink-0">{{ d.line }}</span>
              <span class="flex-1 pl-2 py-0.5 whitespace-pre-wrap">{{ d.content }}</span>
            </div>
          </div>
        </div>
        <div class="mt-6 flex gap-3">
          <button class="px-5 py-2 bg-gh-success text-white rounded-gh text-sm font-medium hover:opacity-90 transition-opacity flex items-center gap-2">
            <GitMerge class="w-4 h-4" /> Merge
          </button>
        </div>
      </div>
    </main>
  </div>
</template>
