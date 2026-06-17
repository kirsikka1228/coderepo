<script setup>
import { ref, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { repoAPI, mrAPI } from '../api'
import { useToastStore } from '../stores/toast'
import { GitPullRequest, GitMerge, ArrowLeft, XCircle } from 'lucide-vue-next'

const route = useRoute(); const router = useRouter(); const toast = useToastStore()
const owner = route.params.owner; const repoName = route.params.repo; const mrId = route.params.id
const mr = ref(null); const diffLines = ref([]); const loading = ref(true)
const merging = ref(false); const forceMergeReason = ref(''); const showForceMerge = ref(false)

function diffColor(t) { return t==='add'?'bg-green-50 text-green-800':t==='del'?'bg-red-50 text-red-800':'' }

function parseDiff(p) {
  if (!p) return []
  return p.split('\n').map(l => ({ type: l.startsWith('+')?'add':l.startsWith('-')?'del':'normal', content: l }))
}

async function handleMerge() {
  if (!confirm('确定合并此请求？')) return; merging.value = true
  try {
    const { data: rd } = await repoAPI.getByOwnerName(owner, repoName)
    await mrAPI.merge(rd.data?.id || rd.id, mrId)
    toast.success('合并成功'); mr.value.status = 'merged'
  } catch (e) { toast.error(e.response?.data?.msg || '合并失败') }
  finally { merging.value = false }
}

async function handleForceMerge() {
  if (!forceMergeReason.value) { toast.error('请输入强制合并原因'); return }
  try {
    const { data: rd } = await repoAPI.getByOwnerName(owner, repoName)
    await mrAPI.forceMerge(rd.data?.id || rd.id, mrId, forceMergeReason.value)
    toast.success('强制合并成功'); mr.value.status = 'merged'; showForceMerge.value = false
  } catch (e) { toast.error(e.response?.data?.msg || '强制合并失败') }
}

onMounted(async () => {
  try {
    const { data: rd } = await repoAPI.getByOwnerName(owner, repoName)
    const rid = rd.data?.id || rd.id
    if (!rid) { toast.error('仓库不存在'); loading.value = false; return }
    const { data } = await mrAPI.detail(rid, mrId)
    mr.value = data.data || data
    if (mr.value) diffLines.value = parseDiff(mr.value.diff_patch)
  } catch { toast.error('加载合并请求失败') }
  finally { loading.value = false }
})
</script>
<template>
    <main class="flex-1 overflow-y-auto animate-fade-in">
      <div v-if="loading" class="flex justify-center py-12"><div class="w-8 h-8 border-2 border-gh-accent/30 border-t-gh-accent rounded-full animate-spin"></div></div>
      <template v-else-if="mr">
        <div class="border-b border-gh-border bg-gh-surface px-6 py-2 flex items-center gap-4">
          <button @click="router.push({name:'Repo',params:{owner,repo:repoName}})" class="flex items-center gap-1 text-sm text-gh-muted hover:text-gh-text"><ArrowLeft class="w-4 h-4" />返回</button>
          <span class="text-sm text-gh-text font-medium">{{ repoName }}</span>
          <span class="text-xs px-2 py-0.5 rounded-full text-white font-medium" :class="mr.status==='open'?'bg-gh-success':mr.status==='merged'?'bg-purple-600':'bg-gh-danger'">{{ mr.status==='open'?'开放':mr.status==='merged'?'已合并':'已关闭' }}</span>
        </div>
        <div class="max-w-4xl mx-auto px-6 py-6">
          <h1 class="text-2xl font-semibold text-gh-text mb-4">{{ mr.title }}</h1>
          <div class="flex items-center gap-3 mb-6 text-sm text-gh-muted">
            <span>{{ mr.creator_nickname }}</span>
            <span class="font-mono text-xs bg-gh-bg px-1.5 py-0.5 rounded">{{ mr.source_branch }} &rarr; {{ mr.target_branch }}</span>
          </div>
          <p v-if="mr.description" class="mb-6 text-sm text-gh-text whitespace-pre-wrap">{{ mr.description }}</p>

          <!-- Diff -->
          <div v-if="diffLines.length" class="border border-gh-border rounded-gh overflow-hidden bg-gh-surface mb-6">
            <div class="bg-gh-bg border-b border-gh-border px-4 py-2 text-xs text-gh-muted font-medium flex justify-between"><span>变更内容</span><span class="font-normal">{{ diffLines.length }} 行</span></div>
            <div class="font-mono text-sm leading-relaxed overflow-auto max-h-[500px]">
              <div v-for="(d,i) in diffLines" :key="i" :class="['px-4 py-0.5 whitespace-pre-wrap break-all', diffColor(d.type)]">{{ d.content }}</div>
            </div>
          </div>
          <div v-else class="text-center py-8 text-gh-muted text-sm mb-6">暂无差异数据</div>

          <!-- 合并按钮 -->
          <div v-if="mr.status==='open'" class="flex gap-3">
            <button @click="handleMerge" :disabled="merging" class="px-5 py-2 bg-gh-success text-white rounded-gh text-sm font-medium hover:opacity-90 flex items-center gap-2 disabled:opacity-60"><GitMerge class="w-4 h-4" />{{ merging?'合并中...':'合并' }}</button>
            <button @click="showForceMerge = !showForceMerge" class="px-5 py-2 border border-gh-border text-gh-muted rounded-gh text-sm font-medium hover:text-gh-text flex items-center gap-2"><XCircle class="w-4 h-4" />强制合并</button>
          </div>
          <div v-if="showForceMerge && mr.status==='open'" class="mt-3 p-3 border border-gh-warning rounded-gh bg-gh-warning/5">
            <p class="text-xs text-gh-warning mb-2">强制合并将跳过质量门禁检查，请谨慎操作</p>
            <div class="flex gap-2">
              <input v-model="forceMergeReason" placeholder="请填写强制合并的原因" class="flex-1 px-3 py-2 border border-gh-border rounded-gh text-sm focus:outline-none focus:ring-2 focus:ring-gh-accent/30" />
              <button @click="handleForceMerge" class="px-4 py-2 bg-gh-warning text-white rounded-gh text-sm font-medium hover:opacity-90">确认强制合并</button>
            </div>
          </div>
        </div>
      </template>
      <div v-else class="text-center py-16"><GitPullRequest class="w-12 h-12 text-gh-muted mx-auto mb-3 opacity-30" /><p class="text-gh-muted text-lg">合并请求不存在</p></div>
    </main>
</template>
