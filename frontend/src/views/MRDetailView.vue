<script setup>
import { ref, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import Sidebar from '../components/Sidebar.vue'
import { repoAPI, mrAPI } from '../api'
import { useToastStore } from '../stores/toast'
import { GitPullRequest, GitMerge, ArrowLeft } from 'lucide-vue-next'

const route = useRoute()
const router = useRouter()
const toast = useToastStore()

const owner = route.params.owner
const repoName = route.params.repo
const mrId = route.params.id

const mr = ref(null)
const diffLines = ref([])
const loading = ref(true)

function diffColor(t) { return t === 'add' ? 'bg-green-50 text-green-800' : t === 'del' ? 'bg-red-50 text-red-800' : '' }

onMounted(async () => {
  try {
    const { data: repoData } = await repoAPI.getByOwnerName(owner, repoName)
    const repoId = repoData.data?.id || repoData.id
    if (!repoId) { toast.error('Repository not found'); loading.value = false; return }

    const { data } = await mrAPI.detail(repoId, mrId)
    mr.value = data.data || data

    if (mr.value) {
      const diff = await repoAPI.getDiff(repoId, { from: mr.value.target, to: mr.value.source })
      diffLines.value = (diff.data?.data || diff.data || []).map(d => ({
        type: d.type || (d.content?.startsWith('+') ? 'add' : d.content?.startsWith('-') ? 'del' : 'normal'),
        line: d.line || d.new_line || d.old_line || '',
        content: d.content || ''
      }))
    }
  } catch (e) {
    toast.error('Failed to load merge request')
  } finally { loading.value = false }
})
</script>
<template>
  <div class="flex h-screen">
    <Sidebar />
    <main class="flex-1 overflow-y-auto">
      <div v-if="loading" class="flex justify-center py-12">
        <div class="w-8 h-8 border-2 border-gh-accent/30 border-t-gh-accent rounded-full animate-spin"></div>
      </div>
      <template v-else-if="mr">
        <div class="border-b border-gh-border bg-gh-surface px-6 py-2 flex items-center gap-4">
          <button @click="router.back()" class="flex items-center gap-1 text-sm text-gh-muted hover:text-gh-text"><ArrowLeft class="w-4 h-4" />Back</button>
          <span class="text-sm text-gh-text font-medium">{{ repoName }}</span>
          <span class="text-xs px-2 py-0.5 rounded-full text-white font-medium"
            :class="mr.status==='open'?'bg-gh-success':mr.status==='merged'?'bg-purple-600':'bg-gh-danger'">
            {{ mr.status }}
          </span>
        </div>
        <div class="max-w-4xl mx-auto px-6 py-6">
          <div class="mb-6">
            <h1 class="text-2xl font-semibold text-gh-text">{{ mr.title }}</h1>
            <div class="flex items-center gap-3 mt-2 text-sm text-gh-muted">
              <span>{{ mr.author }}</span>
              <span class="font-mono text-xs bg-gh-bg px-1.5 py-0.5 rounded">{{ mr.source }} → {{ mr.target }}</span>
            </div>
            <p v-if="mr.description" class="mt-3 text-sm text-gh-text">{{ mr.description }}</p>
          </div>
          <div v-if="diffLines.length > 0" class="border border-gh-border rounded-gh overflow-hidden bg-gh-surface">
            <div class="bg-gh-bg border-b border-gh-border px-4 py-2 text-xs text-gh-muted font-medium">Changes</div>
            <div class="font-mono text-sm leading-relaxed">
              <div v-for="(d, i) in diffLines" :key="i" :class="['flex', diffColor(d.type)]">
                <span class="text-right text-gh-muted text-xs select-none w-10 pr-3 py-0.5 shrink-0">{{ d.line }}</span>
                <span class="flex-1 pl-2 py-0.5 whitespace-pre-wrap">{{ d.content }}</span>
              </div>
            </div>
          </div>
          <div v-else class="text-center py-8 text-gh-muted text-sm">No diff data available</div>
          <div v-if="mr.status === 'open'" class="mt-6 flex gap-3">
            <button class="px-5 py-2 bg-gh-success text-white rounded-gh text-sm font-medium hover:opacity-90 transition-opacity flex items-center gap-2">
              <GitMerge class="w-4 h-4" /> Merge
            </button>
          </div>
        </div>
      </template>
      <div v-else class="text-center py-16">
        <p class="text-gh-muted text-lg">Merge request not found</p>
      </div>
    </main>
  </div>
</template>
