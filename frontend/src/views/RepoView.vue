<script setup>
import { ref } from 'vue'
import { useRoute } from 'vue-router'
import Sidebar from '../components/Sidebar.vue'
import { GitBranch, Folder, File, Clock } from 'lucide-vue-next'

const route = useRoute()
const owner = route.params.owner
const repo = route.params.repo
const branch = ref('main')

const files = ref([
  { name: 'src', type: 'dir', updated: '2 hours ago', size: '-' },
  { name: 'docs', type: 'dir', updated: '1 day ago', size: '-' },
  { name: 'README.md', type: 'file', updated: '5 min ago', size: '3.2 KB' },
  { name: 'package.json', type: 'file', updated: '2 hours ago', size: '1.1 KB' },
  { name: 'vite.config.js', type: 'file', updated: '2 hours ago', size: '512 B' },
  { name: 'index.html', type: 'file', updated: '2 hours ago', size: '453 B' },
])

const tabs = ['Files', 'Commits', 'MRs']
const loading = ref(false)
const activeTab = ref('Files')
</script>
<template>
  <div class="flex h-screen">
    <Sidebar />
    <main class="flex-1 overflow-y-auto">
      <div class="border-b border-gh-border bg-gh-surface px-8 py-3">
        <div class="flex items-center gap-2 text-gh-muted text-sm">
          <Folder class="w-4 h-4" />
          <span class="text-gh-text font-semibold">{{ repo }}</span>
          <span class="px-2 py-0.5 text-xs border border-gh-border rounded-full">Public</span>
        </div>
      </div>
      <div class="border-b border-gh-border bg-gh-surface px-8">
        <div class="flex items-center gap-1">
          <button v-for="t in tabs" :key="t" @click="activeTab = t"
            :class="['px-3 py-2 text-sm border-b-2 transition-colors -mb-px', activeTab === t ? 'border-gh-accent text-gh-text font-medium' : 'border-transparent text-gh-muted hover:text-gh-text']">
            {{ t }}
          </button>
        </div>
      </div>
      <div class="max-w-5xl mx-auto px-8 py-4">
        <div v-if="loading" class="flex justify-center py-12">
        <div class="w-8 h-8 border-2 border-gh-accent/30 border-t-gh-accent rounded-full animate-spin"></div>
      </div>
      <div v-else-if="files.length === 0" class="text-center py-16">
        <div class="text-gh-muted text-4xl mb-4">~/</div>
        <p class="text-gh-muted text-lg">Empty directory</p>
      </div>
      <div v-else>
      <div class="flex items-center gap-3 mb-4">
          <GitBranch class="w-4 h-4 text-gh-muted" />
          <select v-model="branch" class="text-sm border border-gh-border rounded-gh px-2 py-1 bg-gh-surface text-gh-text">
            <option>main</option><option>develop</option>
          </select>
        </div>
        <div class="border border-gh-border rounded-gh bg-gh-surface overflow-hidden">
          <div class="bg-gh-bg px-4 py-2 border-b border-gh-border text-xs text-gh-muted font-medium grid grid-cols-[1fr_100px_140px]">
            <span>Name</span><span>Size</span><span class="text-right">Last updated</span>
          </div>
          <div v-for="f in files" :key="f.name"
            class="px-4 py-2 border-b border-gh-border last:border-b-0 hover:bg-gh-bg transition-colors cursor-pointer grid grid-cols-[1fr_100px_140px] items-center">
            <div class="flex items-center gap-2">
              <component :is="f.type === 'dir' ? Folder : File" class="w-4 h-4" :class="f.type === 'dir' ? 'text-gh-accent' : 'text-gh-muted'" />
              <span class="text-sm" :class="f.type === 'dir' ? 'text-gh-accent font-medium' : 'text-gh-text'">{{ f.name }}</span>
            </div>
            <span class="text-xs text-gh-muted">{{ f.size }}</span>
            <span class="text-xs text-gh-muted text-right flex items-center justify-end gap-1"><Clock class="w-3 h-3" />{{ f.updated }}</span>
          </div>
        </div>
      </div>
    </main>
  </div>
</template>
