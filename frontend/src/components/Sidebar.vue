<script setup>
import { ref, onMounted, computed } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '../stores/auth'
import { useRepoStore } from '../stores/repo'
import { repoAPI } from '../api'
import { useToastStore } from '../stores/toast'
import { FolderGit2, Plus, LogOut, Search, User, Moon, Sun } from 'lucide-vue-next'
import { useThemeStore } from '../stores/theme'

const router = useRouter()
const auth = useAuthStore()
const repoStore = useRepoStore()
const theme = useThemeStore()
const toast = useToastStore()
const search = ref('')
const showNewModal = ref(false)
const creatingSide = ref(false)
const newName = ref('')
const newDesc = ref('')
const newPrivate = ref(false)

onMounted(async () => { await repoStore.fetchRepos() })

const filteredRepos = computed(() => repoStore.repos.filter(r => r.name.includes(search.value)))
function goToRepo(r) {
  const owner = r.owner?.nickname || auth.user?.nickname || 'me'
  router.push(`/${owner}/${r.name}`)
}
function logout() { auth.logout(); router.push('/login') }

async function createRepo() {
  if (!newName.value || creatingSide.value) return
  creatingSide.value = true
  try {
    await repoAPI.create({ name: newName.value, description: newDesc.value, is_private: newPrivate.value })
    showNewModal.value = false; newName.value = ''; newDesc.value = ''
    toast.success('仓库创建成功')
    await repoStore.fetchRepos()
  } catch (e) {
    toast.error(e.response?.data?.msg || '创建仓库失败')
  } finally { creatingSide.value = false }
}
</script>
<template>
  <aside class="w-[240px] h-screen bg-slate-900 text-slate-300 flex flex-col shrink-0">
    <div class="p-4 border-b border-slate-700">
      <h1 @click="router.push('/dashboard')" class="text-lg font-bold text-white cursor-pointer">Gitua</h1>
    </div>
    <div class="px-3 py-3 border-b border-slate-700">
      <div class="flex items-center gap-2 bg-slate-800 rounded-gh px-2 py-1.5">
        <Search class="w-4 h-4 text-slate-500" />
        <input v-model="search" placeholder="搜索仓库..." class="bg-transparent text-sm text-slate-200 placeholder-slate-500 outline-none w-full" />
      </div>
    </div>
    <nav class="flex-1 overflow-y-auto p-3 space-y-0.5">
      <button v-for="r in filteredRepos" :key="r.id" @click="goToRepo(r)" class="w-full text-left px-2 py-1.5 rounded-gh hover:bg-slate-800 transition-colors text-sm flex items-center gap-2">
        <FolderGit2 class="w-4 h-4 text-slate-400 shrink-0" />
        <span class="truncate">{{ r.owner?.nickname || auth.user?.nickname || 'me' }}/<span class="text-white font-medium">{{ r.name }}</span></span>
      </button>
    </nav>
    <div class="p-3 border-t border-slate-700 space-y-1">
      <button @click="router.push('/profile')" class="w-full flex items-center gap-2 px-2 py-1.5 text-sm rounded-gh hover:bg-slate-800 transition-colors">
        <div class="w-6 h-6 rounded-full bg-gh-accent/20 flex items-center justify-center shrink-0">
          <User class="w-3.5 h-3.5 text-gh-accent" />
        </div>
        <span class="truncate text-white">{{ auth.user?.nickname || '用户' }}</span>
      </button>
      <button @click="theme.toggle()" class="w-full flex items-center gap-2 px-2 py-1.5 text-sm rounded-gh hover:bg-slate-800 transition-colors text-slate-400">
        <Sun v-if="theme.dark" class="w-4 h-4" />
        <Moon v-else class="w-4 h-4" />
        {{ theme.dark ? '亮色模式' : '暗色模式' }}
      </button>
      <button @click="showNewModal = true" class="w-full flex items-center gap-2 px-2 py-1.5 text-sm rounded-gh hover:bg-slate-800 transition-colors">
        <Plus class="w-4 h-4" /> 新建仓库
      </button>
      <button @click="logout" class="w-full flex items-center gap-2 px-2 py-1.5 text-sm rounded-gh hover:bg-slate-800 transition-colors text-slate-400">
        <LogOut class="w-4 h-4" /> 退出登录
      </button>
    </div>
  </aside>
  <Teleport to="body">
    <div v-if="showNewModal" class="fixed inset-0 bg-black/50 z-50 flex items-center justify-center" @click.self="showNewModal = false">
      <div class="bg-gh-surface rounded-xl shadow-xl p-6 w-full max-w-md mx-4">
        <h2 class="text-lg font-semibold text-gh-text mb-4">创建新仓库</h2>
        <form @submit.prevent="createRepo" class="space-y-4">
          <div>
            <label class="block text-sm font-medium text-gh-text mb-1">仓库名</label>
            <input v-model="newName" required class="w-full px-3 py-2 border border-gh-border rounded-gh text-sm focus:outline-none focus:ring-2 focus:ring-gh-accent/30" placeholder="my-project" />
          </div>
          <div>
            <label class="block text-sm font-medium text-gh-text mb-1">描述（可选）</label>
            <input v-model="newDesc" class="w-full px-3 py-2 border border-gh-border rounded-gh text-sm focus:outline-none focus:ring-2 focus:ring-gh-accent/30" placeholder="简单描述一下仓库" />
          </div>
          <label class="flex items-center gap-2 text-sm text-gh-text">
            <input type="checkbox" v-model="newPrivate" class="rounded" /> 私有仓库
          </label>
          <div class="flex gap-2 justify-end">
            <button type="button" @click="showNewModal = false" class="px-4 py-2 text-sm text-gh-muted hover:text-gh-text">取消</button>
            <button type="submit" :disabled="creatingSide" class="px-4 py-2 bg-gh-accent text-white rounded-gh text-sm font-medium hover:bg-gh-accent-hover disabled:opacity-60">{{ creatingSide ? '创建中...' : '创建' }}</button>
          </div>
        </form>
      </div>
    </div>
  </Teleport>
</template>
