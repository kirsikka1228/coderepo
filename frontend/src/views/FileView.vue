<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import Sidebar from '../components/Sidebar.vue'
import { repoAPI } from '../api'
import { useToastStore } from '../stores/toast'
import { ArrowLeft, Download } from 'lucide-vue-next'

const route = useRoute()
const router = useRouter()
const toast = useToastStore()

const owner = route.params.owner
const repoName = route.params.repo
const filePath = route.params.pathMatch

const code = ref('')
const loading = ref(true)
const language = computed(() => {
  const ext = (filePath || '').split('.').pop()?.toLowerCase()
  const map = { go: 'go', js: 'javascript', ts: 'typescript', vue: 'vue', py: 'python', rs: 'rust', java: 'java', c: 'c', cpp: 'cpp', h: 'c', css: 'css', html: 'html', json: 'json', md: 'markdown', yml: 'yaml', yaml: 'yaml', xml: 'xml', sql: 'sql', sh: 'bash', toml: 'toml' }
  return map[ext] || ''
})
const lines = computed(() => code.value.split('\n'))

const goKeywords = new Set(['package', 'import', 'func', 'type', 'struct', 'interface', 'var', 'const', 'return', 'if', 'else', 'for', 'range', 'switch', 'case', 'default', 'go', 'defer', 'chan', 'map', 'string', 'int', 'bool', 'error', 'nil', 'true', 'false', 'make', 'new', 'append'])

function highlightLine(line) {
  let html = line.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;')
  const words = html.split(/(\s+|"(?:[^"\\]|\\.)*"|'(?:[^'\\]|\\.)*'|`(?:[^`\\]|\\.)*`|\(|\)|\{|\}|\[|\]|\.|,|:|;)/)
  return words.map(w => {
    if (goKeywords.has(w)) return '<span class="text-gh-accent font-medium">' + w + '</span>'
    if (/^["'`]/.test(w) || /^\/\//.test(w)) return '<span class="text-gh-success">' + w + '</span>'
    return w
  }).join('')
}

onMounted(async () => {
  try {
    const { data } = await repoAPI.getByOwnerName(owner, repoName)
    const repoId = data.data?.id || data.id
    if (!repoId) { toast.error('Repository not found'); loading.value = false; return }
    const blob = await repoAPI.getBlob(repoId, { path: filePath })
    code.value = blob.data?.content || blob.data?.data || ''
    if (typeof code.value !== 'string') code.value = ''
  } catch (e) {
    toast.error('Failed to load file')
  } finally { loading.value = false }
})
</script>
<template>
  <div class="flex h-screen">
    <Sidebar />
    <main class="flex-1 overflow-y-auto">
      <div class="border-b border-gh-border bg-gh-surface px-6 py-2 flex items-center gap-4">
        <button @click="router.back()" class="flex items-center gap-1 text-sm text-gh-muted hover:text-gh-text"><ArrowLeft class="w-4 h-4" />Back</button>
        <span class="text-sm text-gh-text font-medium truncate">{{ filePath }}</span>
        <button class="ml-auto flex items-center gap-1 text-sm text-gh-muted hover:text-gh-text"><Download class="w-4 h-4" />Download</button>
      </div>
      <div class="max-w-4xl mx-auto px-6 py-4">
        <div v-if="loading" class="flex justify-center py-12">
          <div class="w-8 h-8 border-2 border-gh-accent/30 border-t-gh-accent rounded-full animate-spin"></div>
        </div>
        <div v-else-if="!code" class="text-center py-16">
          <p class="text-gh-muted text-lg">Unable to display this file</p>
        </div>
        <div v-else class="border border-gh-border rounded-gh overflow-hidden bg-gh-surface">
          <div class="bg-gh-bg border-b border-gh-border px-4 py-2 flex items-center justify-between">
            <span class="text-xs font-mono text-gh-muted">{{ filePath }}</span>
            <span class="text-xs text-gh-muted">{{ lines.length }} lines</span>
          </div>
          <div class="overflow-auto font-mono text-sm leading-relaxed">
            <table class="w-full">
              <tr v-for="(line, i) in lines" :key="i" class="hover:bg-gh-bg">
                <td class="text-right text-gh-muted text-xs select-none pr-4 pl-4 py-0.5 min-w-[50px] align-top border-r border-gh-border">{{ i + 1 }}</td>
                <td class="pl-4 py-0.5 whitespace-pre-wrap break-all" v-html="highlightLine(line)"></td>
              </tr>
            </table>
          </div>
        </div>
      </div>
    </main>
  </div>
</template>
