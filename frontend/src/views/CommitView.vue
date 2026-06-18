<script setup>
import { ref, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import Sidebar from '../components/Sidebar.vue'
import { repoAPI } from '../api'
import { useToastStore } from '../stores/toast'
import { ArrowLeft, GitCommit, File, Folder } from 'lucide-vue-next'

const route = useRoute(); const router = useRouter(); const toast = useToastStore()
const owner = route.params.owner; const repoName = route.params.repo
const commitHash = route.params.hash
const commit = ref(null)
const files = ref([])
const loading = ref(true)

onMounted(async () => {
  try {
    const { data: rd } = await repoAPI.getByOwnerName(owner, repoName)
    const rid = rd.data?.id || rd.id
    if (!rid) { toast.error('仓库不存在'); loading.value = false; return }
    const { data } = await repoAPI.getCommitFiles(rid, commitHash)
    files.value = data.data || []
  } catch { toast.error('加载提交详情失败') }
  finally { loading.value = false }
})
</script>
<template>
  <div class="flex h-screen">
    <Sidebar />
    <main class="flex-1 overflow-y-auto animate-fade-in">
      <div class="border-b border-gh-border bg-gh-surface px-6 py-2 flex items-center gap-4">
        <button @click="router.back()" class="flex items-center gap-1 text-sm text-gh-muted hover:text-gh-text"><ArrowLeft class="w-4 h-4" />返回</button>
        <span class="text-sm font-mono text-gh-accent">{{ commitHash?.slice(0,7) }}</span>
        <span class="text-sm text-gh-muted">提交详情</span>
      </div>
      <div class="max-w-4xl mx-auto px-6 py-4">
        <div v-if="loading" class="flex justify-center py-12"><div class="w-8 h-8 border-2 border-gh-accent/30 border-t-gh-accent rounded-full animate-spin"></div></div>
        <div v-else-if="files.length===0" class="text-center py-16 text-gh-muted">无法加载提交文件</div>
        <div v-else class="border border-gh-border rounded-gh bg-gh-surface overflow-hidden">
          <div class="bg-gh-bg px-4 py-2 border-b text-xs text-gh-muted font-medium">{{ files.length }} 个文件变更</div>
          <div v-for="f in files" :key="f.path" class="px-4 py-2 border-b border-gh-border last:border-b-0 flex items-center gap-2 text-sm">
            <File class="w-4 h-4 text-gh-muted" />
            <span class="font-mono text-gh-text">{{ f.path || f.name }}</span>
            <span class="text-xs text-gh-muted ml-auto">{{ f.status || 'modified' }}</span>
          </div>
        </div>
      </div>
    </main>
  </div>
</template>
