<script setup>
import { ref, onMounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import Sidebar from '../components/Sidebar.vue'
import { repoAPI, mrAPI } from '../api'
import { useToastStore } from '../stores/toast'
import { GitBranch, Folder, File, Clock, GitCommit, GitPullRequest } from 'lucide-vue-next'

const route = useRoute()
const router = useRouter()
const toast = useToastStore()

const owner = route.params.owner
const repoName = route.params.repo

const repoId = ref(null)
const branch = ref('main')
const branches = ref([])
const files = ref([])
const commits = ref([])
const mrs = ref([])
const loading = ref(false)
const tabs = ['Files', 'Commits', 'MRs']
const activeTab = ref('Files')

async function resolveRepo() {
  try {
    const { data } = await repoAPI.getByOwnerName(owner, repoName)
    repoId.value = data.data?.id || data.id
  } catch (e) {
    toast.error('Failed to load repository')
  }
}

async function fetchBranches() {
  if (!repoId.value) return
  try {
    const { data } = await repoAPI.getBranches(repoId.value)
    const raw = data.data || []
    branches.value = raw.map(b => typeof b === 'string' ? b : b.name)
    if (branches.value.length > 0 && !branches.value.includes(branch.value)) {
      branch.value = branches.value[0]
    }
  } catch (e) { /* silently fail */ }
}

async function fetchTree() {
  if (!repoId.value) return
  loading.value = true
  try {
    const { data } = await repoAPI.getTree(repoId.value, { ref: branch.value })
    files.value = data.data || []
  } catch (e) {
    toast.error('Failed to load files')
  } finally { loading.value = false }
}

async function fetchCommits() {
  if (!repoId.value) return
  loading.value = true
  try {
    const { data } = await repoAPI.getCommits(repoId.value, { branch: branch.value, page: 1, page_size: 30 })
    commits.value = data.data || []
  } catch (e) {
    toast.error('Failed to load commits')
  } finally { loading.value = false }
}

async function fetchMRs() {
  if (!repoId.value) return
  loading.value = true
  try {
    const { data } = await mrAPI.list(repoId.value, { page: 1, page_size: 20 })
    mrs.value = data.data || []
  } catch (e) {
    toast.error('Failed to load merge requests')
  } finally { loading.value = false }
}

function loadTabContent() {
  if (activeTab.value === 'Files') fetchTree()
  else if (activeTab.value === 'Commits') fetchCommits()
  else if (activeTab.value === 'MRs') fetchMRs()
}

function switchTab(tab) {
  activeTab.value = tab
  loadTabContent()
}

function goToFile(f) {
  router.push(`/${owner}/${repoName}/blob/${f.path || f.name}`)
}

function goToMR(mr) {
  router.push(`/${owner}/${repoName}/mr/${mr.id}`)
}

watch(branch, () => {
  loadTabContent()
})

onMounted(async () => {
  await resolveRepo()
  if (repoId.value) {
    await fetchBranches()
    fetchTree()
  }
})
</script>
<template>
  <div class="flex h-screen">
    <Sidebar />
    <main class="flex-1 overflow-y-auto">
      <div class="border-b border-gh-border bg-gh-surface px-8 py-3">
        <div class="flex items-center gap-2 text-gh-muted text-sm">
          <Folder class="w-4 h-4" />
          <span class="text-gh-text font-semibold">{{ repoName }}</span>
          <span class="px-2 py-0.5 text-xs border border-gh-border rounded-full">Public</span>
        </div>
      </div>
      <div class="border-b border-gh-border bg-gh-surface px-8">
        <div class="flex items-center gap-1">
          <button v-for="t in tabs" :key="t" @click="switchTab(t)"
            :class="['px-3 py-2 text-sm border-b-2 transition-colors -mb-px',
              activeTab===t ? 'border-gh-accent text-gh-text font-medium' : 'border-transparent text-gh-muted hover:text-gh-text']">
            {{ t }}
          </button>
        </div>
      </div>
      <div class="max-w-5xl mx-auto px-8 py-4">
        <!-- Loading -->
        <div v-if="loading" class="flex justify-center py-12">
          <div class="w-8 h-8 border-2 border-gh-accent/30 border-t-gh-accent rounded-full animate-spin"></div>
        </div>

        <!-- Files tab -->
        <div v-else-if="activeTab==='Files'">
          <div class="flex items-center gap-3 mb-4">
            <GitBranch class="w-4 h-4 text-gh-muted" />
            <select v-model="branch" class="text-sm border border-gh-border rounded-gh px-2 py-1 bg-gh-surface text-gh-text">
              <option v-for="b in branches" :key="b" :value="b">{{ b }}</option>
            </select>
          </div>
          <div v-if="files.length===0" class="text-center py-16">
            <div class="text-gh-muted text-4xl mb-4">~/</div>
            <p class="text-gh-muted text-lg">Empty directory</p>
          </div>
          <div v-else class="border border-gh-border rounded-gh bg-gh-surface overflow-hidden">
            <div class="bg-gh-bg px-4 py-2 border-b border-gh-border text-xs text-gh-muted font-medium grid grid-cols-[1fr_100px_140px]">
              <span>Name</span><span>Size</span><span class="text-right">Last updated</span>
            </div>
            <div v-for="f in files" :key="f.name"
              class="px-4 py-2 border-b border-gh-border last:border-b-0 hover:bg-gh-bg transition-colors cursor-pointer grid grid-cols-[1fr_100px_140px] items-center"
              @click="f.type==='tree' ? null : goToFile(f)">
              <div class="flex items-center gap-2">
                <component :is="f.type==='tree'?Folder:File" class="w-4 h-4" :class="f.type==='tree'?'text-gh-accent':'text-gh-muted'" />
                <span class="text-sm text-gh-text" :class="f.type==='tree'?'font-medium':''">{{ f.name }}</span>
              </div>
              <span class="text-xs text-gh-muted">{{ f.size || '-' }}</span>
              <span class="text-xs text-gh-muted text-right flex items-center gap-1 justify-end">
                <Clock class="w-3 h-3" />{{ f.updated_at?.slice(0,10) || '-' }}
              </span>
            </div>
          </div>
        </div>

        <!-- Commits tab -->
        <div v-else-if="activeTab==='Commits'">
          <div class="flex items-center gap-3 mb-4">
            <GitBranch class="w-4 h-4 text-gh-muted" />
            <select v-model="branch" class="text-sm border border-gh-border rounded-gh px-2 py-1 bg-gh-surface text-gh-text">
              <option v-for="b in branches" :key="b" :value="b">{{ b }}</option>
            </select>
          </div>
          <div v-if="commits.length===0" class="text-center py-16">
            <p class="text-gh-muted text-lg">No commits yet</p>
          </div>
          <div v-else class="border border-gh-border rounded-gh bg-gh-surface overflow-hidden">
            <div v-for="c in commits" :key="c.sha"
              class="px-4 py-3 border-b border-gh-border last:border-b-0 hover:bg-gh-bg transition-colors">
              <div class="flex items-start gap-2">
                <GitCommit class="w-4 h-4 text-gh-muted mt-0.5 shrink-0" />
                <div class="flex-1 min-w-0">
                  <p class="text-sm text-gh-text font-medium truncate">{{ c.message }}</p>
                  <div class="flex items-center gap-3 mt-1 text-xs text-gh-muted">
                    <span class="font-mono">{{ c.sha?.slice(0,7) }}</span>
                    <span>{{ c.author }}</span>
                    <span>{{ c.date?.slice(0,10) }}</span>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- MRs tab -->
        <div v-else-if="activeTab==='MRs'">
          <div v-if="mrs.length===0" class="text-center py-16">
            <div class="text-gh-muted text-4xl mb-4">~</div>
            <p class="text-gh-muted text-lg">No merge requests</p>
          </div>
          <div v-else class="space-y-3">
            <div v-for="mr in mrs" :key="mr.id" @click="goToMR(mr)"
              class="bg-gh-surface border border-gh-border rounded-gh p-4 cursor-pointer hover:border-gh-accent transition-colors">
              <div class="flex items-start justify-between">
                <div>
                  <h3 class="font-semibold text-gh-text">{{ mr.title }}</h3>
                  <p class="text-sm text-gh-muted mt-1">{{ mr.source }} → {{ mr.target }}</p>
                </div>
                <span class="text-xs px-2 py-0.5 rounded-full text-white font-medium"
                  :class="mr.status==='open'?'bg-gh-success':mr.status==='merged'?'bg-purple-600':'bg-gh-danger'">
                  {{ mr.status }}
                </span>
              </div>
              <div class="flex items-center gap-4 mt-3 text-xs text-gh-muted">
                <span>{{ mr.author }}</span>
                <span>{{ mr.updated_at?.slice(0,10) || mr.updated }}</span>
              </div>
            </div>
          </div>
        </div>
      </div>
    </main>
  </div>
</template>
