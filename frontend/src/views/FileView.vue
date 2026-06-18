<script setup>
import { ref, computed, onMounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { repoAPI } from '../api'
import { useToastStore } from '../stores/toast'
import { ArrowLeft, Download, Edit3, Save, X } from 'lucide-vue-next'

const route = useRoute(); const router = useRouter(); const toast = useToastStore()
const owner = computed(() => route.params.owner)
const repoName = computed(() => route.params.repo)
const filePath = computed(() => Array.isArray(route.params.pathMatch) ? route.params.pathMatch.join('/') : route.params.pathMatch)
const branch = computed(() => route.query.branch || 'main')
const code = ref(''); const loading = ref(true); const repoId = ref(null)
const editing = ref(false); const editContent = ref(''); const commitMsg = ref(''); const saving = ref(false)
const language = computed(() => { const e = (filePath.value || '').split('.').pop()?.toLowerCase(); const m = { go:'go',js:'javascript',ts:'typescript',vue:'vue',py:'python',rs:'rust',java:'java',c:'c',cpp:'cpp',css:'css',html:'html',json:'json',md:'markdown',yml:'yaml',yaml:'yaml',xml:'xml',sql:'sql',sh:'bash',toml:'toml' }; return m[e]||'' })
const lines = computed(() => code.value.split('\n'))
const goKws = new Set(['package','import','func','type','struct','interface','var','const','return','if','else','for','range','switch','case','default','go','defer','chan','map','string','int','bool','error','nil','true','false','make','new','append'])
const jsKws = new Set(['function','const','let','var','return','if','else','for','while','switch','case','break','continue','new','class','extends','import','export','default','async','await','try','catch','throw','typeof','instanceof','this','super','null','undefined','true','false','console','document','window','require','module'])
const pyKws = new Set(['def','class','import','from','return','if','elif','else','for','while','break','continue','try','except','finally','with','as','pass','yield','lambda','None','True','False','and','or','not','in','is','print','self'])
const langMap = { go: goKws, js: jsKws, javascript: jsKws, ts: jsKws, typescript: jsKws, py: pyKws, python: pyKws, vue: jsKws }

function hl(line) {
  let h = line.replace(/&/g,'&amp;').replace(/</g,'&lt;').replace(/>/g,'&gt;')
  const kws = langMap[language.value] || goKws
  return h.split(/(\s+|"(?:[^"\\]|\\.)*"|'(?:[^'\\]|\\.)*'|`(?:[^`\\]|\\.)*`|\(|\)|\{|\}|\[|\]|\.|,|:|;)/).map(w => {
    if (kws.has(w)) return '<span class="text-gh-accent font-medium">'+w+'</span>'
    if (/^["'`]/.test(w)||/^\/\//.test(w)) return '<span class="text-gh-success">'+w+'</span>'
    if (/^#/.test(w)) return '<span class="text-gh-muted">'+w+'</span>'
    return w
  }).join('')
}

onMounted(loadFile)
watch([() => route.params.owner, () => route.params.repo, () => route.params.pathMatch], loadFile)

async function loadFile() {
  loading.value = true
  code.value = ''
  editing.value = false
  try {
    const { data } = await repoAPI.getByOwnerName(owner.value, repoName.value)
    repoId.value = data.data?.id || data.id
    if (!repoId.value) { toast.error('仓库不存在'); loading.value = false; return }
    const blob = await repoAPI.getBlob(repoId.value, { branch: branch.value, path: filePath.value })
    code.value = typeof blob.data === 'string' ? blob.data : ''
  } catch { toast.error('加载文件失败') }
  finally { loading.value = false }
}

function startEdit() { editContent.value = code.value; commitMsg.value = '更新 ' + filePath.value; editing.value = true }
function cancelEdit() { editing.value = false }

async function saveEdit() {
  if (!commitMsg.value) { toast.error('请输入提交信息'); return }
  saving.value = true
  try {
    const br = await repoAPI.getBranches(repoId.value)
    const hash = (br.data.data || br.data || []).find(b => b.name === branch.value)?.commit_id
    await repoAPI.commitFile(repoId.value, { branch: branch.value, file_path: filePath.value, content: editContent.value, message: commitMsg.value, base_hash: hash })
    code.value = editContent.value
    editing.value = false
    toast.success('保存成功')
  } catch (e) { toast.error(e.response?.data?.msg || '保存失败') }
  finally { saving.value = false }
}
</script>
<template>
    <main class="flex-1 overflow-y-auto animate-fade-in">
      <div class="border-b border-gh-border bg-gh-surface px-6 py-2 flex items-center gap-4">
        <button @click="router.push({name:'Repo',params:{owner,repo:repoName}})" class="flex items-center gap-1 text-sm text-gh-muted hover:text-gh-text"><ArrowLeft class="w-4 h-4" />返回</button>
        <span class="text-sm text-gh-text font-medium truncate">{{ filePath }}</span>
        <div class="ml-auto flex items-center gap-2">
          <template v-if="!editing && code">
            <button @click="startEdit" class="flex items-center gap-1 text-sm text-gh-muted hover:text-gh-text"><Edit3 class="w-4 h-4" />编辑</button>
            <a :href="'data:text/plain;charset=utf-8,'+encodeURIComponent(code)" :download="filePath.split('/').pop()" class="flex items-center gap-1 text-sm text-gh-muted hover:text-gh-text"><Download class="w-4 h-4" />下载</a>
          </template>
          <template v-if="editing">
            <span class="text-xs text-gh-muted">提交信息:</span>
            <input v-model="commitMsg" class="text-sm border border-gh-border rounded-gh px-2 py-1 flex-1" />
            <button @click="saveEdit" :disabled="saving" class="flex items-center gap-1 text-sm bg-gh-success text-white px-3 py-1 rounded-gh hover:opacity-90"><Save class="w-3.5 h-3.5" />{{ saving?'保存中':'提交' }}</button>
            <button @click="cancelEdit" class="flex items-center gap-1 text-sm text-gh-muted hover:text-gh-text"><X class="w-4 h-4" />取消</button>
          </template>
        </div>
      </div>
      <div class="max-w-4xl mx-auto px-6 py-4">
        <div v-if="loading" class="flex justify-center py-12"><div class="w-8 h-8 border-2 border-gh-accent/30 border-t-gh-accent rounded-full animate-spin"></div></div>
        <div v-else-if="!code" class="text-center py-16"><p class="text-gh-muted text-lg">无法显示此文件</p></div>
        <!-- Edit mode -->
        <div v-else-if="editing" class="border border-gh-border rounded-gh overflow-hidden bg-gh-surface">
          <div class="bg-gh-bg border-b border-gh-border px-4 py-2 flex items-center justify-between"><span class="text-xs font-mono text-gh-muted">编辑: {{ filePath }}</span></div>
          <textarea v-model="editContent" class="w-full h-96 font-mono text-sm p-4 bg-gh-surface text-gh-text outline-none resize-none leading-relaxed"></textarea>
        </div>
        <!-- View mode -->
        <div v-else class="border border-gh-border rounded-gh overflow-hidden bg-gh-surface">
          <div class="bg-gh-bg border-b border-gh-border px-4 py-2 flex items-center justify-between"><span class="text-xs font-mono text-gh-muted">{{ filePath }}</span><span class="text-xs text-gh-muted">{{ lines.length }} 行</span></div>
          <div class="overflow-auto font-mono text-sm leading-relaxed">
            <table class="w-full"><tr v-for="(l,i) in lines" :key="i" class="hover:bg-gh-bg"><td class="text-right text-gh-muted text-xs select-none pr-4 pl-4 py-0.5 min-w-[50px] align-top border-r border-gh-border">{{ i+1 }}</td><td class="pl-4 py-0.5 whitespace-pre-wrap break-all" v-html="hl(l)"></td></tr></table>
          </div>
        </div>
      </div>
    </main>
</template>
