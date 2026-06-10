<script setup>
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '../stores/auth'
import { FolderGit2, Plus, LogOut, Search } from 'lucide-vue-next'

const router = useRouter()
const auth = useAuthStore()
const search = ref('')

const repos = ref([
  { id: 1, name: 'my-project', owner: 'lonius', description: 'A sample repository' },
  { id: 2, name: 'gitua', owner: 'lonius', description: 'Self-hosted Git platform' },
])

function goToRepo(r) { router.push(`/${r.owner}/${r.name}`) }
function logout() { auth.logout(); router.push('/login') }
</script>
<template>
  <aside class="w-[240px] h-screen bg-slate-900 text-slate-300 flex flex-col shrink-0">
    <div class="p-4 border-b border-slate-700">
      <h1 @click="$router.push('/dashboard')" class="text-lg font-bold text-white cursor-pointer">gitua</h1>
    </div>
    <div class="px-3 py-3 border-b border-slate-700">
      <div class="flex items-center gap-2 bg-slate-800 rounded-gh px-2 py-1.5">
        <Search class="w-4 h-4 text-slate-500" />
        <input v-model="search" placeholder="Find a repository..." class="bg-transparent text-sm text-slate-200 placeholder-slate-500 outline-none w-full" />
      </div>
    </div>
    <nav class="flex-1 overflow-y-auto p-3 space-y-0.5">
      <button v-for="r in repos" :key="r.id" @click="goToRepo(r)" class="w-full text-left px-2 py-1.5 rounded-gh hover:bg-slate-800 transition-colors text-sm flex items-center gap-2">
        <FolderGit2 class="w-4 h-4 text-gh-muted shrink-0" />
        <span class="truncate">{{ r.owner }}/<span class="text-white font-medium">{{ r.name }}</span></span>
      </button>
    </nav>
    <div class="p-3 border-t border-slate-700 space-y-1">
      <button class="w-full flex items-center gap-2 px-2 py-1.5 text-sm rounded-gh hover:bg-slate-800 transition-colors">
        <Plus class="w-4 h-4" /> New repository
      </button>
      <button @click="logout" class="w-full flex items-center gap-2 px-2 py-1.5 text-sm rounded-gh hover:bg-slate-800 transition-colors text-slate-400">
        <LogOut class="w-4 h-4" /> Sign out
      </button>
    </div>
  </aside>
</template>
