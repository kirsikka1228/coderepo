<script setup>
import { ref, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { repoAPI, mrAPI } from '../api'
import { useToastStore } from '../stores/toast'
import { GitPullRequest } from 'lucide-vue-next'

const route = useRoute(); const router = useRouter(); const toast = useToastStore()
const owner = route.params.owner; const repoName = route.params.repo
const loading = ref(true); const mrs = ref([])

function statusLabel(s) { return s==='open'?'开放':s==='merged'?'已合并':'已关闭' }
function statusColor(s) { return s==='open'?'bg-gh-success':s==='merged'?'bg-purple-600':'bg-gh-danger' }

onMounted(async () => {
  try {
    const { data: rd } = await repoAPI.getByOwnerName(owner, repoName)
    const rid = rd.data?.id || rd.id
    if (!rid) { toast.error('仓库不存在'); loading.value = false; return }
    const { data } = await mrAPI.list(rid, { page:1, page_size:30 })
    mrs.value = data.data || []
  } catch { toast.error('加载合并请求失败') }
  finally { loading.value = false }
})
</script>
<template>
    <main class="flex-1 overflow-y-auto animate-fade-in">
      <div class="border-b border-gh-border bg-gh-surface px-8 py-3 flex items-center gap-3">
        <GitPullRequest class="w-5 h-5 text-gh-muted" /><h2 class="font-semibold text-gh-text">{{ repoName }}</h2><span class="text-gh-muted text-sm">合并请求</span>
      </div>
      <div v-if="loading" class="flex justify-center py-12"><div class="w-8 h-8 border-2 border-gh-accent/30 border-t-gh-accent rounded-full animate-spin"></div></div>
      <div v-else-if="mrs.length===0" class="text-center py-16"><GitPullRequest class="w-12 h-12 text-gh-muted mx-auto mb-3 opacity-30" /><p class="text-gh-muted text-lg">暂无合并请求</p></div>
      <div v-else class="max-w-4xl mx-auto px-8 py-4 space-y-3">
        <div v-for="mr in mrs" :key="mr.id" @click="router.push(`/${owner}/${repoName}/mr/${mr.id}`)" class="bg-gh-surface border border-gh-border rounded-gh p-4 cursor-pointer hover:border-gh-accent hover:shadow-sm transition-all">
          <div class="flex items-start justify-between"><div><h3 class="font-semibold text-gh-text">{{ mr.title }}</h3><p class="text-sm text-gh-muted mt-1 font-mono">{{ mr.source_branch }} &rarr; {{ mr.target_branch }}</p></div><span :class="['text-xs px-2 py-0.5 rounded-full text-white font-medium', statusColor(mr.status)]">{{ statusLabel(mr.status) }}</span></div>
          <div class="flex items-center gap-4 mt-3 text-xs text-gh-muted"><span>#{{ mr.id }}</span><span>{{ mr.updated_at?.slice(0,10) }}</span></div>
        </div>
      </div>
    </main>
</template>
