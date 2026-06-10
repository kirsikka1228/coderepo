<script setup>
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import Sidebar from '../components/Sidebar.vue'
import { BookOpen, GitFork, Star } from 'lucide-vue-next'

const router = useRouter()

const repos = ref([
  { id: 1, name: 'my-project', owner: 'lonius', description: 'A full-stack web application built with Vue and Go', language: 'Vue', updated: '2 hours ago', stars: 3, isPrivate: false },
  { id: 2, name: 'gitua', owner: 'lonius', description: 'Self-hosted Git platform with code quality integration', language: 'Go', updated: '5 min ago', stars: 12, isPrivate: false },
  { id: 3, name: 'internal-tools', owner: 'lonius', description: 'Internal developer tooling', language: 'Python', updated: '1 day ago', stars: 1, isPrivate: true },
])

function goToRepo(r) { router.push(`/${r.owner}/${r.name}`) }
</script>
<template>
  <div class="flex h-screen">
    <Sidebar />
    <main class="flex-1 overflow-y-auto">
      <div class="max-w-5xl mx-auto px-8 py-8">
        <div class="mb-8">
          <h2 class="text-xl font-semibold text-gh-text">Welcome back</h2>
          <p class="text-gh-muted text-sm mt-1">Here are your repositories</p>
        </div>
        <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
          <article v-for="r in repos" :key="r.id" @click="goToRepo(r)"
            class="bg-gh-surface border border-gh-border rounded-gh p-5 cursor-pointer hover:border-gh-accent hover:-translate-y-0.5 transition-all duration-150 shadow-sm">
            <div class="flex items-start justify-between mb-2">
              <div class="flex items-center gap-2">
                <BookOpen class="w-5 h-5 text-gh-muted" />
                <h3 class="font-semibold text-gh-accent">{{ r.owner }}/<span class="font-bold">{{ r.name }}</span></h3>
              </div>
              <span class="text-xs px-2 py-0.5 rounded-full border border-gh-border text-gh-muted">{{ r.isPrivate ? 'Private' : 'Public' }}</span>
            </div>
            <p class="text-sm text-gh-muted mb-4 line-clamp-2">{{ r.description }}</p>
            <div class="flex items-center gap-4 text-xs text-gh-muted">
              <span class="flex items-center gap-1"><span class="w-2.5 h-2.5 rounded-full bg-gh-accent"></span>{{ r.language }}</span>
              <span class="flex items-center gap-1"><Star class="w-3.5 h-3.5" />{{ r.stars }}</span>
              <span>{{ r.updated }}</span>
            </div>
          </article>
        </div>
      </div>
    </main>
  </div>
</template>
