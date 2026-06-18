<script setup>
import { ref, onMounted, computed } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '../stores/auth'
import { useRepoStore } from '../stores/repo'
import { repoAPI } from '../api'
import { useToastStore } from '../stores/toast'
import { BookOpen, FolderGit2, Settings, Trash2, GitBranch, Star } from 'lucide-vue-next'

const router = useRouter()
const auth = useAuthStore()
const repoStore = useRepoStore()
const toast = useToastStore()
const loading = ref(true)
const creating = ref(false)
const repos = computed(() => repoStore.repos)
const starredRepos = ref([])
const showNewModal = ref(false)
const activeFilter = ref('all')
const showSettings = ref(null)
const editName = ref('')
const editDesc = ref('')
const newName = ref('')
const newDesc = ref('')
const newPrivate = ref(false)

onMounted(async () => {
  try { 
    await repoStore.fetchRepos()
    const res = await repoAPI.listStarred()
    if (res.data && res.data.data) {
      starredRepos.value = res.data.data.map(r => r.id)
    }
  } catch (e) { console.error('Star load error:', e) }
  finally { loading.value = false }
})

function goToRepo(r) {
  const owner = r.owner?.nickname || auth.user?.nickname || 'me'
  router.push(`/${owner}/${r.name}`)
}

async function createRepo() {
  if (!newName.value || creating.value) return
  creating.value = true
  try {
    await repoAPI.create({ name: newName.value, description: newDesc.value, is_private: newPrivate.value })
    showNewModal.value = false; newName.value = ''; newDesc.value = ''; newPrivate.value = false
    toast.success('仓库创建成功')
    await repoStore.fetchRepos()
  } catch (e) { toast.error(e.response?.data?.msg || '创建失败') }
  finally { creating.value = false }
}

function openSettings(r, e) { e.stopPropagation(); showSettings.value = r; editName.value = r.name; editDesc.value = r.description || '' }
async function saveSettings() {
  if (!editName.value) return
  try {
    await repoAPI.update(showSettings.value.id, { name: editName.value, description: editDesc.value })
    toast.success('仓库信息已更新')
    showSettings.value = null
    await repoStore.fetchRepos()
  } catch (e) { toast.error(e.response?.data?.msg || '更新失败') }
}
async function deleteRepo() {
  if (!confirm(`确定要删除仓库「${showSettings.value.name}」吗？删除后 15 天内可恢复。`)) return
  try {
    await repoAPI.delete(showSettings.value.id)
    toast.success('仓库已删除')
    showSettings.value = null
    await repoStore.fetchRepos()
  } catch (e) { toast.error(e.response?.data?.msg || '删除失败') }
}

function timeAgo(d) {
  if (!d) return ''
  const s = (Date.now() - new Date(d).getTime()) / 1000
  if (s < 60) return '刚刚'
  if (s < 3600) return Math.floor(s / 60) + ' 分钟前'
  if (s < 86400) return Math.floor(s / 3600) + ' 小时前'
  if (s < 604800) return Math.floor(s / 86400) + ' 天前'
  return d.slice(0, 10)
}
</script>
<template>
  <main class="flex-1 overflow-y-auto animate-fade-in">
      <div class="max-w-5xl mx-auto px-8 py-8">
        <div class="mb-8 flex items-center justify-between">
          <div>
            <h2 class="text-xl font-semibold text-gh-text">欢迎回来</h2>
            <p class="text-gh-muted text-sm mt-1">{{ auth.user?.nickname }}，以下是你的仓库</p>
          </div>
          <button @click="showNewModal = true" class="flex items-center gap-1.5 px-4 py-2 bg-gh-accent text-white text-sm rounded-gh hover:bg-gh-accent-hover transition-colors">
            <FolderGit2 class="w-4 h-4" /> 新建
          </button>
        </div>
        <!-- 统计卡片 -->
        <div class="grid grid-cols-3 gap-4 mb-8">
          <div class="bg-gh-surface border border-gh-border rounded-xl p-4 flex items-center gap-3">
            <div class="w-10 h-10 rounded-lg bg-gh-accent/10 flex items-center justify-center"><FolderGit2 class="w-5 h-5 text-gh-accent" /></div>
            <div><p class="text-2xl font-bold text-gh-text">{{ repos.length }}</p><p class="text-xs text-gh-muted">仓库总数</p></div>
          </div>
          <div class="bg-gh-surface border border-gh-border rounded-xl p-4 flex items-center gap-3">
            <div class="w-10 h-10 rounded-lg bg-gh-success/10 flex items-center justify-center"><GitBranch class="w-5 h-5 text-gh-success" /></div>
            <div><p class="text-2xl font-bold text-gh-text">{{ repos.length }}</p><p class="text-xs text-gh-muted">活跃项目</p></div>
          </div>
          <div class="bg-gh-surface border border-gh-border rounded-xl p-4 flex items-center gap-3">
            <div class="w-10 h-10 rounded-lg bg-purple-100 flex items-center justify-center"><Star class="w-5 h-5 text-purple-600" /></div>
            <div><p class="text-2xl font-bold text-gh-text">{{ starredRepos.length }}</p><p class="text-xs text-gh-muted">星标收藏</p></div>
          </div>
        </div>
        <!-- Filters -->
        <div class="flex gap-2 mb-6">
          <button @click="activeFilter='all'" :class="['text-sm px-3 py-1 rounded-full transition-colors', activeFilter==='all'?'bg-gh-accent text-white':'border border-gh-border text-gh-muted hover:text-gh-text']">全部</button>
          <button @click="activeFilter='starred'" :class="['text-sm px-3 py-1 rounded-full transition-colors', activeFilter==='starred'?'bg-gh-accent text-white':'border border-gh-border text-gh-muted hover:text-gh-text']">星标收藏</button>
        </div>
        <div v-if="loading" class="space-y-4">
          <div v-for="i in 3" :key="i" class="bg-gh-surface border border-gh-border rounded-gh p-5 animate-pulse">
            <div class="h-4 bg-gh-border rounded w-48 mb-3"></div>
            <div class="h-3 bg-gh-border rounded w-full mb-2"></div>
          </div>
        </div>
        <div v-else-if="(activeFilter==='starred' ? repos.filter(r => starredRepos.includes(r.id)) : repos).length === 0" class="text-center py-16">
          <FolderGit2 class="w-16 h-16 text-gh-muted mx-auto mb-4 opacity-30" />
          <p class="text-gh-muted text-lg">还没有仓库</p>
          <p class="text-gh-muted text-sm mt-1">创建一个开始使用吧</p>
          <button @click="showNewModal = true" class="mt-4 px-5 py-2 bg-gh-accent text-white rounded-gh text-sm font-medium hover:bg-gh-accent-hover transition-colors">创建仓库</button>
        </div>
        <div v-else class="grid grid-cols-1 md:grid-cols-2 gap-4">
          <article v-for="r in (activeFilter==='starred' ? repos.filter(r => starredRepos.includes(r.id)) : repos)" :key="r.id" @click="goToRepo(r)"
            class="bg-gh-surface border border-gh-border rounded-gh p-5 cursor-pointer hover:border-gh-accent hover:-translate-y-0.5 hover:shadow-md transition-all duration-150 shadow-sm relative group">
            <button @click="openSettings(r, $event)" class="absolute top-3 right-3 p-1 rounded-gh opacity-0 group-hover:opacity-100 hover:bg-gh-bg transition-all text-gh-muted" title="仓库设置">
              <Settings class="w-4 h-4" />
            </button>
            <div class="flex items-start justify-between mb-2 pr-8">
              <div class="flex items-center gap-2">
                <BookOpen class="w-5 h-5 text-gh-accent" />
                <h3 class="font-semibold text-gh-text">{{ r.owner?.nickname || auth.user?.nickname || 'me' }}/<span class="font-bold">{{ r.name }}</span></h3>
              </div>
              <span class="text-xs px-2 py-0.5 rounded-full border shrink-0" :class="r.is_private ? 'border-gh-warning text-gh-warning' : 'border-gh-border text-gh-muted'">{{ r.is_private ? '私有' : '公开' }}</span>
              <Star v-if="starredRepos.includes(r.id)" class="w-3.5 h-3.5 text-gh-warning shrink-0" fill="currentColor" />
            </div>
            <p class="text-sm text-gh-muted mb-4 line-clamp-2">{{ r.description || '暂无描述' }}</p>
            <div class="flex items-center gap-4 text-xs text-gh-muted">
              <span>{{ timeAgo(r.updated_at) }}更新</span>
            </div>
          </article>
        </div>
      </div>
    </main>

    <!-- 新建仓库弹窗 -->
    <Teleport to="body">
      <div v-if="showNewModal" class="fixed inset-0 bg-black/50 z-50 flex items-center justify-center" @click.self="showNewModal = false">
        <div class="bg-gh-surface rounded-xl shadow-xl p-6 w-full max-w-md mx-4">
          <h2 class="text-lg font-semibold text-gh-text mb-4">创建新仓库</h2>
          <form @submit.prevent="createRepo" class="space-y-4">
            <div>
              <label class="block text-sm font-medium text-gh-text mb-1">仓库名 <span class="text-gh-danger">*</span></label>
              <input v-model="newName" required class="w-full px-3 py-2 border border-gh-border rounded-gh text-sm focus:outline-none focus:ring-2 focus:ring-gh-accent/30" placeholder="my-awesome-project" />
            </div>
            <div>
              <label class="block text-sm font-medium text-gh-text mb-1">描述</label>
              <input v-model="newDesc" class="w-full px-3 py-2 border border-gh-border rounded-gh text-sm focus:outline-none focus:ring-2 focus:ring-gh-accent/30" placeholder="可选描述" />
            </div>
            <label class="flex items-center gap-2 text-sm text-gh-text">
              <input type="checkbox" v-model="newPrivate" class="rounded" /> 私有仓库
            </label>
            <div class="flex gap-2 justify-end">
              <button type="button" @click="showNewModal = false" class="px-4 py-2 text-sm text-gh-muted hover:text-gh-text">取消</button>
              <button type="submit" :disabled="creating" class="px-4 py-2 bg-gh-accent text-white rounded-gh text-sm font-medium hover:bg-gh-accent-hover disabled:opacity-60">{{ creating ? '创建中...' : '创建' }}</button>
            </div>
          </form>
        </div>
      </div>
    </Teleport>

    <!-- 仓库设置弹窗 -->
    <Teleport to="body">
      <div v-if="showSettings" class="fixed inset-0 bg-black/50 z-50 flex items-center justify-center" @click.self="showSettings = null">
        <div class="bg-gh-surface rounded-xl shadow-xl p-6 w-full max-w-md mx-4">
          <h2 class="text-lg font-semibold text-gh-text mb-4">仓库设置 - {{ showSettings.name }}</h2>
          <form @submit.prevent="saveSettings" class="space-y-4">
            <div>
              <label class="block text-sm font-medium text-gh-text mb-1">仓库名</label>
              <input v-model="editName" required class="w-full px-3 py-2 border border-gh-border rounded-gh text-sm focus:outline-none focus:ring-2 focus:ring-gh-accent/30" />
            </div>
            <div>
              <label class="block text-sm font-medium text-gh-text mb-1">描述</label>
              <input v-model="editDesc" class="w-full px-3 py-2 border border-gh-border rounded-gh text-sm focus:outline-none focus:ring-2 focus:ring-gh-accent/30" />
            </div>
            <div class="flex gap-2 justify-between">
              <button type="button" @click="deleteRepo" class="px-4 py-2 text-sm text-gh-danger hover:bg-red-50 rounded-gh flex items-center gap-1"><Trash2 class="w-4 h-4" />删除仓库</button>
              <div class="flex gap-2">
                <button type="button" @click="showSettings = null" class="px-4 py-2 text-sm text-gh-muted hover:text-gh-text">取消</button>
                <button type="submit" class="px-4 py-2 bg-gh-accent text-white rounded-gh text-sm font-medium hover:bg-gh-accent-hover">保存</button>
              </div>
            </div>
          </form>
        </div>
      </div>
    </Teleport>
</template>
