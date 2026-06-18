<script setup>
import { ref, onMounted, watch, computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { repoAPI, mrAPI, issueAPI } from '../api'
import { useToastStore } from '../stores/toast'
import { GitBranch, Folder, File, GitCommit, GitPullRequest, Plus, FolderOpen, Settings, Trash2, Star, Tag, AlertCircle, GitFork } from 'lucide-vue-next'
import { marked } from 'marked'

const route = useRoute()
const router = useRouter()
const toast = useToastStore()
const owner = computed(() => route.params.owner)
const repoName = computed(() => route.params.repo)
const repoId = ref(null); const branch = ref(''); const branches = ref([])
const repoDesc = ref('')
const files = ref([]); const commits = ref([]); const mrs = ref([])
const loading = ref(true); const currentPath = ref('')
const tabs = ['文件', '提交', '合并请求', '议题', '发布']
const activeTab = ref('文件')
const showNewMR = ref(false)
const mrForm = ref({ title: '', description: '', source_branch: '', target_branch: '' })
const showSettings = ref(false)
const settingsTab = ref('info')
const editName = ref(''); const editDesc = ref('')
const newBranch = ref(''); const newBranchFrom = ref('')
const members = ref([])
const releases = ref([])
const starred = ref(false)
const inviteUserId = ref('')
const inviteRole = ref('developer')
const issues = ref([])
const readmeHtml = ref('')
const showNewIssue = ref(false)
const issueForm = ref({ title: '', description: '' })

async function resolveRepo() {
  try {
    const { data } = await repoAPI.getByOwnerName(owner.value, repoName.value)
    repoId.value = data.data?.id || data.id
    editName.value = repoName.value; editDesc.value = data.data?.description || ''
    repoDesc.value = data.data?.description || ''
  } catch { toast.error('加载仓库失败') }
}
async function fetchBranches() {
  if (!repoId.value) return
  try {
    const { data } = await repoAPI.getBranches(repoId.value)
    branches.value = (data.data || []).map(b => typeof b === 'string' ? b : b.name)
    if (branches.value.length && !branches.value.includes(branch.value)) {
      branch.value = branches.value.includes('master') ? 'master' : branches.value.includes('main') ? 'main' : branches.value[0]
    }
  } catch {}
}
async function fetchTree() {
  if (!repoId.value) return
  try {
    const p = { branch: branch.value }; if (currentPath.value) p.path = currentPath.value
    const { data } = await repoAPI.getTree(repoId.value, p)
    files.value = data.data || []
  } catch { toast.error('加载文件失败') }
}
async function fetchCommits() {
  if (!repoId.value) return; loading.value = true
  try {
    const { data } = await repoAPI.getCommits(repoId.value, { branch: branch.value, page: 1, page_size: 30 })
    commits.value = data.data || []
  } catch { toast.error('加载提交失败') }
  finally { loading.value = false }
}
async function fetchMRs() {
  if (!repoId.value) return; loading.value = true
  try {
    const { data } = await mrAPI.list(repoId.value, { page: 1, page_size: 20 })
    mrs.value = data.data || []
  } catch { toast.error('加载合并请求失败') }
  finally { loading.value = false }
}
async function fetchReleases() {
  if (!repoId.value) return; loading.value = true
  try { const { data } = await repoAPI.getReleases(repoId.value); releases.value = data.data || [] }
  catch {} finally { loading.value = false }
}
async function fetchMembers() {
  if (!repoId.value) return
  try { const { data } = await repoAPI.getMembers(repoId.value); members.value = data.data || [] }
  catch {}
}
async function inviteMember() {
  if (!inviteUserId.value) { toast.error('请输入用户 ID'); return }
  try {
    await repoAPI.addMember(repoId.value, { user_id: parseInt(inviteUserId.value), role: inviteRole.value })
    inviteUserId.value = ''; toast.success('成员添加成功'); fetchMembers()
  } catch (e) { toast.error(e.response?.data?.msg || '添加失败') }
}
async function removeMember(uid) {
  if (!confirm('确定移除该成员？')) return
  try { await repoAPI.removeMember(repoId.value, uid); toast.success('已移除'); fetchMembers() }
  catch { toast.error('移除失败') }
}

async function fetchIssues() {
  if (!repoId.value) return; loading.value = true
  try { const { data } = await issueAPI.list(repoId.value, { page: 1, page_size: 20 }); issues.value = data.data || [] }
  catch {} finally { loading.value = false }
}
async function fetchReadme() {
  if (!repoId.value) return
  try {
    const blob = await repoAPI.getBlob(repoId.value, { branch: branch.value, path: 'README.md' })
    if (typeof blob.data === 'string' && blob.data) readmeHtml.value = marked.parse(blob.data)
  } catch { readmeHtml.value = '' }
}
async function createIssue() {
  if (!issueForm.value.title) { toast.error('请填写标题'); return }
  try {
    await issueAPI.create(repoId.value, { title: issueForm.value.title, description: issueForm.value.description })
    showNewIssue.value = false; issueForm.value = { title: '', description: '' }
    toast.success('议题创建成功'); fetchIssues()
  } catch (e) { toast.error(e.response?.data?.msg || '创建失败') }
}
async function loadTab() {
  loading.value = true
  if (activeTab.value === '文件') { await fetchTree(); await fetchReadme() }
  else if (activeTab.value === '提交') await fetchCommits()
  else if (activeTab.value === '合并请求') await fetchMRs()
  else if (activeTab.value === '议题') await fetchIssues()
  else await fetchReleases()
  loading.value = false
}
function switchTab(t) { activeTab.value = t; loadTab() }
function goToFile(f) {
  if (f.type === 'tree' || f.type === 'dir') { currentPath.value = f.path || f.name; fetchTree() }
  else router.push({ path: `/${owner.value}/${repoName.value}/blob/${f.path || f.name}`, query: { branch: branch.value } })
}
function navUp() { if (!currentPath.value) return; const p = currentPath.value.split('/'); p.pop(); currentPath.value = p.join('/'); fetchTree() }
function goToMR(mr) { router.push(`/${owner.value}/${repoName.value}/mr/${mr.id}`) }

async function createMR() {
  if (!mrForm.value.title || !mrForm.value.source_branch || !mrForm.value.target_branch) { toast.error('请填写所有必填字段'); return }
  try {
    await mrAPI.create(repoId.value, { title: mrForm.value.title, description: mrForm.value.description, source_branch: mrForm.value.source_branch, target_branch: mrForm.value.target_branch })
    showNewMR.value = false; mrForm.value = { title: '', description: '', source_branch: '', target_branch: '' }
    toast.success('合并请求创建成功'); fetchMRs()
  } catch (e) { toast.error(e.response?.data?.msg || '创建失败') }
}

async function saveSettings() {
  try { await repoAPI.update(repoId.value, { name: editName.value, description: editDesc.value }); toast.success('仓库已更新') }
  catch (e) { toast.error('更新失败') }
}
async function deleteRepo() {
  if (!confirm('确定删除此仓库？')) return
  try { await repoAPI.delete(repoId.value); toast.success('仓库已删除'); router.push('/dashboard') }
  catch (e) { toast.error('删除失败') }
}
async function createBranch() {
  if (!newBranch.value || !newBranchFrom.value) { toast.error('请填写分支名和源分支'); return }
  try { await repoAPI.createBranch(repoId.value, { branch_name: newBranch.value, base_ref: newBranchFrom.value }); newBranch.value = ''; toast.success('分支创建成功'); await fetchBranches() }
  catch (e) { toast.error(e.response?.data?.msg || '创建失败') }
}
async function deleteBranch(name) {
  if (!confirm(`确定删除分支「${name}」？`)) return
  try { await repoAPI.deleteBranch(repoId.value, name); toast.success('分支已删除'); await fetchBranches() }
  catch (e) { toast.error('删除失败') }
}
async function toggleStar() {
  try {
    if (starred.value) { await repoAPI.unstar(repoId.value); starred.value = false }
    else { await repoAPI.star(repoId.value); starred.value = true; toast.success('已收藏') }
  } catch { toast.error('操作失败') }
}
async function checkStar() {
  try { const { data } = await repoAPI.checkStar(repoId.value); starred.value = data.data?.starred || false }
  catch {}
}
function copyCloneUrl() {
  const url = `${owner.value}/${repoName.value}.git`
  navigator.clipboard?.writeText(url).then(() => toast.info('已复制克隆地址')).catch(() => toast.info(url))
}
async function forkRepo() {
  const name = prompt('Fork 后的仓库名:', repoName.value + '-fork')
  if (!name) return
  try {
    await repoAPI.fork(repoId.value, name)
    toast.success('Fork 成功！刷新页面查看')
  } catch (e) { toast.error('Fork 失败') }
}

watch(branch, () => { currentPath.value = ''; loadTab() })

watch([() => route.params.owner, () => route.params.repo], async () => {
  loading.value = true
  repoId.value = null
  files.value = []; commits.value = []; mrs.value = []; issues.value = []; releases.value = []
  currentPath.value = ''; readmeHtml.value = ''
  await resolveRepo()
  if (repoId.value) {
    await fetchBranches()
    await Promise.all([fetchTree(), fetchReadme()])
    fetchMembers(); checkStar()
  }
  loading.value = false
})

onMounted(async () => {
  await resolveRepo()
  if (repoId.value) {
    await fetchBranches()
    await Promise.all([fetchTree(), fetchReadme()])
    fetchMembers(); checkStar()
  }
  loading.value = false
})
</script>
<template>
    <main class="flex-1 overflow-y-auto animate-fade-in">
      <div class="border-b border-gh-border bg-gh-surface px-8 py-3 flex items-center justify-between">
        <div class="flex items-center gap-2 text-sm text-gh-muted">
          <Folder class="w-4 h-4" />
          <span class="text-gh-text font-semibold">{{ repoName }}</span>
        </div>
        <div class="flex items-center gap-3">
          <div class="flex items-center gap-1 text-xs text-gh-muted bg-gh-bg border border-gh-border rounded-gh px-3 py-1.5 font-mono">
            <span class="text-gh-muted select-none">$</span> git clone {{ owner }}/{{ repoName }}.git
            <button @click="copyCloneUrl" class="ml-2 text-gh-accent hover:text-gh-accent-hover text-xs" title="复制">复制</button>
          </div>
          <button @click="toggleStar" :class="['flex items-center gap-1 text-xs px-2 py-1 rounded-gh border transition-colors', starred ? 'bg-gh-warning/10 border-gh-warning text-gh-warning' : 'border-gh-border text-gh-muted hover:text-gh-text']">
            <Star class="w-3.5 h-3.5" :fill="starred ? 'currentColor' : 'none'" /> {{ starred ? '已收藏' : '收藏' }}
          </button>
          <button @click="forkRepo" class="flex items-center gap-1 text-xs px-2 py-1 rounded-gh border border-gh-border text-gh-muted hover:text-gh-text transition-colors">
            <GitFork class="w-3.5 h-3.5" /> Fork
          </button>
          <button @click="showSettings = true" class="flex items-center gap-1 text-xs px-2 py-1 rounded-gh border border-gh-border text-gh-muted hover:text-gh-text transition-colors">
            <Settings class="w-3.5 h-3.5" /> 设置
          </button>
        </div>
      </div>
      <div class="border-b border-gh-border bg-gh-surface px-8">
        <div class="flex items-center gap-1">
          <button v-for="t in tabs" :key="t" @click="switchTab(t)" :class="['px-3 py-2 text-sm border-b-2 transition-colors -mb-px', activeTab===t ? 'border-gh-accent text-gh-text font-medium' : 'border-transparent text-gh-muted hover:text-gh-text']">{{ t }}</button>
          <span class="ml-auto text-xs text-gh-muted flex items-center gap-4 pr-2">
            <span><b class="text-gh-text">{{ commits.length || '-' }}</b> 提交</span>
            <span><b class="text-gh-text">{{ branches.length || '-' }}</b> 分支</span>
            <span v-if="members.length"><b class="text-gh-text">{{ members.length }}</b> 成员</span>
          </span>
        </div>
      </div>
      <div v-if="repoDesc" class="border-b border-gh-border bg-gh-surface px-8 py-2 text-sm text-gh-muted">{{ repoDesc }}</div>
      <div class="max-w-5xl mx-auto px-8 py-4">
        <div v-if="loading" class="flex justify-center py-12"><div class="w-8 h-8 border-2 border-gh-accent/30 border-t-gh-accent rounded-full animate-spin"></div></div>

        <!-- 文件 -->
        <div v-else-if="activeTab==='文件'">
          <div class="flex items-center gap-3 mb-4 flex-wrap">
            <GitBranch class="w-4 h-4 text-gh-muted shrink-0" />
            <select v-model="branch" class="text-sm border border-gh-border rounded-gh px-2 py-1 bg-gh-surface text-gh-text"><option v-for="b in branches" :key="b" :value="b">{{ b }}</option></select>
            <div v-if="currentPath" class="flex items-center gap-1 text-sm">
              <button @click="navUp" class="text-gh-muted hover:text-gh-text">&larr; 上级</button>
              <span class="text-gh-muted text-xs font-mono">{{ currentPath }}</span>
            </div>
          </div>
          <div v-if="files.length===0 && !loading" class="text-center py-16">
            <FolderOpen class="w-12 h-12 text-gh-muted mx-auto mb-3 opacity-30" /><p class="text-gh-muted text-lg">空目录</p>
          </div>
          <div v-else class="border border-gh-border rounded-gh bg-gh-surface overflow-hidden">
            <div class="bg-gh-bg px-4 py-2 border-b border-gh-border text-xs text-gh-muted font-medium grid grid-cols-[1fr_100px_140px]"><span>文件名</span><span>大小</span><span class="text-right">路径</span></div>
            <div v-for="f in files" :key="f.name" class="px-4 py-2 border-b border-gh-border last:border-b-0 hover:bg-gh-bg transition-colors cursor-pointer grid grid-cols-[1fr_100px_140px] items-center" @click="goToFile(f)">
              <div class="flex items-center gap-2">
                <component :is="(f.type==='tree'||f.type==='dir')?Folder:File" class="w-4 h-4 shrink-0" :class="(f.type==='tree'||f.type==='dir')?'text-gh-accent':'text-gh-muted'" />
                <span class="text-sm text-gh-text" :class="(f.type==='tree'||f.type==='dir')?'font-medium hover:text-gh-accent':''">{{ f.name }}</span>
              </div>
              <span class="text-xs text-gh-muted">{{ (f.type==='tree'||f.type==='dir') ? '-' : (f.size || '-') }}</span>
              <span class="text-xs text-gh-muted text-right truncate font-mono">{{ f.path || '-' }}</span>
            </div>
          </div>
          <!-- README 渲染 -->
          <div v-if="readmeHtml && !loading" class="mt-6 border border-gh-border rounded-gh bg-gh-surface p-6 prose prose-sm max-w-none" v-html="readmeHtml"></div>
        </div>

        <!-- 提交 -->
        <div v-else-if="activeTab==='提交'">
          <div class="flex items-center gap-3 mb-4">
            <GitBranch class="w-4 h-4 text-gh-muted" />
            <select v-model="branch" class="text-sm border border-gh-border rounded-gh px-2 py-1 bg-gh-surface text-gh-text"><option v-for="b in branches" :key="b" :value="b">{{ b }}</option></select>
          </div>
          <div v-if="commits.length===0 && !loading" class="text-center py-16"><GitCommit class="w-12 h-12 text-gh-muted mx-auto mb-3 opacity-30" /><p class="text-gh-muted text-lg">暂无提交</p></div>
          <div v-else class="border border-gh-border rounded-gh bg-gh-surface overflow-hidden">
            <div v-for="c in commits" :key="c.hash" class="px-4 py-3 border-b border-gh-border last:border-b-0 hover:bg-gh-bg transition-colors cursor-pointer" @click="router.push(`/${owner}/${repoName}/commit/${c.hash}`)">
              <div class="flex items-start gap-2">
                <GitCommit class="w-4 h-4 text-gh-muted mt-0.5 shrink-0" />
                <div class="flex-1 min-w-0">
                  <p class="text-sm text-gh-text font-medium truncate">{{ c.message }}</p>
                  <div class="flex items-center gap-3 mt-1 text-xs text-gh-muted">
                    <span class="font-mono text-gh-accent">{{ c.hash?.slice(0,7) }}</span><span>{{ c.author_name }}</span><span>{{ c.committed_at?.slice(0,10) }}</span>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- 合并请求 -->
        <div v-else-if="activeTab==='合并请求'">
          <div class="flex items-center justify-between mb-4">
            <h3 class="font-medium text-gh-text">合并请求</h3>
            <button @click="showNewMR = true" class="flex items-center gap-1.5 px-3 py-1.5 bg-gh-accent text-white text-sm rounded-gh hover:bg-gh-accent-hover transition-colors"><Plus class="w-4 h-4" /> 新建 MR</button>
          </div>
          <div v-if="mrs.length===0 && !loading" class="text-center py-16"><GitPullRequest class="w-12 h-12 text-gh-muted mx-auto mb-3 opacity-30" /><p class="text-gh-muted text-lg">暂无合并请求</p><button @click="showNewMR = true" class="mt-3 px-4 py-2 bg-gh-accent text-white rounded-gh text-sm hover:bg-gh-accent-hover">创建一个</button></div>
          <div v-else class="space-y-3">
            <div v-for="mr in mrs" :key="mr.id" @click="goToMR(mr)" class="bg-gh-surface border border-gh-border rounded-gh p-4 cursor-pointer hover:border-gh-accent hover:shadow-sm transition-all">
              <div class="flex items-start justify-between">
                <div><h3 class="font-semibold text-gh-text">{{ mr.title }}</h3><p class="text-sm text-gh-muted mt-1 font-mono">{{ mr.source_branch }} &rarr; {{ mr.target_branch }}</p></div>
                <span class="text-xs px-2 py-0.5 rounded-full text-white font-medium" :class="mr.status==='open'?'bg-gh-success':mr.status==='merged'?'bg-purple-600':'bg-gh-danger'">{{ mr.status==='open'?'开放':mr.status==='merged'?'已合并':'已关闭' }}</span>
              </div>
              <div class="flex items-center gap-4 mt-3 text-xs text-gh-muted"><span>#{{ mr.id }}</span><span>{{ mr.updated_at?.slice(0,10) }}</span></div>
            </div>
          </div>
        </div>

        <!-- 议题 -->
        <div v-else-if="activeTab==='议题'">
          <div class="flex items-center justify-between mb-4">
            <h3 class="font-medium text-gh-text">议题</h3>
            <button @click="showNewIssue = true" class="flex items-center gap-1.5 px-3 py-1.5 bg-gh-success text-white text-sm rounded-gh hover:opacity-90 transition-opacity"><Plus class="w-4 h-4" /> 新建议题</button>
          </div>
          <div v-if="issues.length===0 && !loading" class="text-center py-16"><AlertCircle class="w-12 h-12 text-gh-muted mx-auto mb-3 opacity-30" /><p class="text-gh-muted text-lg">暂无议题</p><button @click="showNewIssue = true" class="mt-3 px-4 py-2 bg-gh-accent text-white rounded-gh text-sm hover:bg-gh-accent-hover">创建一个</button></div>
          <div v-else class="space-y-3">
            <div v-for="iss in issues" :key="iss.id" class="bg-gh-surface border border-gh-border rounded-gh p-4 hover:border-gh-accent/30 transition-colors">
              <div class="flex items-start gap-3">
                <AlertCircle class="w-5 h-5 mt-0.5 shrink-0" :class="iss.status==='open'?'text-gh-success':'text-gh-muted'" />
                <div class="flex-1">
                  <h4 class="font-semibold text-gh-text">{{ iss.title }}</h4>
                  <p v-if="iss.description" class="text-sm text-gh-muted mt-1 line-clamp-2">{{ iss.description }}</p>
                  <div class="flex items-center gap-3 mt-2 text-xs text-gh-muted">
                    <span>#{{ iss.id }}</span>
                    <span :class="iss.status==='open'?'text-gh-success':'text-gh-muted'">{{ iss.status==='open'?'开放':'已关闭' }}</span>
                    <span>{{ iss.created_at?.slice(0,10) }}</span>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- 发布 -->
        <div v-else-if="activeTab==='发布'">
          <div v-if="releases.length===0 && !loading" class="text-center py-16"><Tag class="w-12 h-12 text-gh-muted mx-auto mb-3 opacity-30" /><p class="text-gh-muted text-lg">暂无发布</p></div>
          <div v-else class="space-y-3">
            <div v-for="r in releases" :key="r.id" class="bg-gh-surface border border-gh-border rounded-gh p-4">
              <div class="flex items-start justify-between"><div><h3 class="font-semibold text-gh-text">{{ r.title }}</h3><span class="text-xs font-mono text-gh-muted bg-gh-bg px-2 py-0.5 rounded">{{ r.tag_name }}</span></div><span class="text-xs text-gh-muted">{{ r.created_at?.slice(0,10) }}</span></div>
              <p v-if="r.note" class="text-sm text-gh-muted mt-2">{{ r.note }}</p>
            </div>
          </div>
        </div>
      </div>
    </main>

    <!-- 新建 MR 弹窗 -->
    <Teleport to="body"><div v-if="showNewMR" class="fixed inset-0 bg-black/50 z-50 flex items-center justify-center" @click.self="showNewMR = false"><div class="bg-gh-surface rounded-xl shadow-xl p-6 w-full max-w-lg mx-4">
      <h2 class="text-lg font-semibold text-gh-text mb-4">新建合并请求</h2>
      <form @submit.prevent="createMR" class="space-y-4">
        <div><label class="block text-sm font-medium text-gh-text mb-1">标题 <span class="text-gh-danger">*</span></label><input v-model="mrForm.title" required class="w-full px-3 py-2 border border-gh-border rounded-gh text-sm focus:outline-none focus:ring-2 focus:ring-gh-accent/30" placeholder="例如：修复登录 Bug" /></div>
        <div><label class="block text-sm font-medium text-gh-text mb-1">描述</label><textarea v-model="mrForm.description" rows="3" class="w-full px-3 py-2 border border-gh-border rounded-gh text-sm focus:outline-none focus:ring-2 focus:ring-gh-accent/30 resize-none"></textarea></div>
        <div class="grid grid-cols-2 gap-3">
          <div><label class="block text-sm font-medium text-gh-text mb-1">源分支 <span class="text-gh-danger">*</span></label><select v-model="mrForm.source_branch" required class="w-full px-3 py-2 border border-gh-border rounded-gh text-sm bg-gh-surface"><option value="" disabled>选择分支</option><option v-for="b in branches" :key="b" :value="b">{{ b }}</option></select></div>
          <div><label class="block text-sm font-medium text-gh-text mb-1">目标分支 <span class="text-gh-danger">*</span></label><select v-model="mrForm.target_branch" required class="w-full px-3 py-2 border border-gh-border rounded-gh text-sm bg-gh-surface"><option value="" disabled>选择分支</option><option v-for="b in branches" :key="b" :value="b">{{ b }}</option></select></div>
        </div>
        <div class="flex gap-2 justify-end"><button type="button" @click="showNewMR = false" class="px-4 py-2 text-sm text-gh-muted hover:text-gh-text">取消</button><button type="submit" class="px-4 py-2 bg-gh-accent text-white rounded-gh text-sm font-medium hover:bg-gh-accent-hover">创建 MR</button></div>
      </form>
    </div></div></Teleport>

    <!-- 新建议题弹窗 -->
    <Teleport to="body"><div v-if="showNewIssue" class="fixed inset-0 bg-black/50 z-50 flex items-center justify-center" @click.self="showNewIssue = false"><div class="bg-gh-surface rounded-xl shadow-xl p-6 w-full max-w-lg mx-4">
      <h2 class="text-lg font-semibold text-gh-text mb-4">新建议题</h2>
      <form @submit.prevent="createIssue" class="space-y-4">
        <div><label class="block text-sm font-medium text-gh-text mb-1">标题 <span class="text-gh-danger">*</span></label><input v-model="issueForm.title" required class="w-full px-3 py-2 border border-gh-border rounded-gh text-sm focus:outline-none focus:ring-2 focus:ring-gh-accent/30" placeholder="简要描述问题或建议" /></div>
        <div><label class="block text-sm font-medium text-gh-text mb-1">描述</label><textarea v-model="issueForm.description" rows="4" class="w-full px-3 py-2 border border-gh-border rounded-gh text-sm focus:outline-none focus:ring-2 focus:ring-gh-accent/30 resize-none" placeholder="详细描述..."></textarea></div>
        <div class="flex gap-2 justify-end"><button type="button" @click="showNewIssue = false" class="px-4 py-2 text-sm text-gh-muted hover:text-gh-text">取消</button><button type="submit" class="px-4 py-2 bg-gh-success text-white rounded-gh text-sm font-medium hover:opacity-90">提交</button></div>
      </form>
    </div></div></Teleport>

    <!-- 仓库设置弹窗 -->
    <Teleport to="body"><div v-if="showSettings" class="fixed inset-0 bg-black/50 z-50 flex items-center justify-center" @click.self="showSettings = null"><div class="bg-gh-surface rounded-xl shadow-xl p-6 w-full max-w-lg mx-4 max-h-[80vh] overflow-y-auto">
      <h2 class="text-lg font-semibold text-gh-text mb-4">仓库设置</h2>
      <div class="flex gap-2 mb-4 border-b border-gh-border pb-2">
        <button v-for="st in ['info','branches','members']" :key="st" @click="settingsTab = st; st==='members'&&fetchMembers()" :class="['text-sm px-3 py-1 rounded-gh transition-colors', settingsTab===st?'bg-gh-accent text-white':'text-gh-muted hover:text-gh-text']">{{ {'info':'基本信息','branches':'分支管理','members':'成员管理'}[st] }}</button>
      </div>

      <!-- 基本信息 -->
      <div v-if="settingsTab==='info'" class="space-y-4">
        <div><label class="block text-sm font-medium text-gh-text mb-1">仓库名</label><input v-model="editName" class="w-full px-3 py-2 border border-gh-border rounded-gh text-sm focus:outline-none focus:ring-2 focus:ring-gh-accent/30" /></div>
        <div><label class="block text-sm font-medium text-gh-text mb-1">描述</label><input v-model="editDesc" class="w-full px-3 py-2 border border-gh-border rounded-gh text-sm focus:outline-none focus:ring-2 focus:ring-gh-accent/30" /></div>
        <div class="flex justify-between pt-2">
          <button @click="deleteRepo" class="px-4 py-2 text-sm text-gh-danger hover:bg-red-50 rounded-gh flex items-center gap-1"><Trash2 class="w-4 h-4" />删除仓库</button>
          <div class="flex gap-2"><button @click="showSettings = false" class="px-4 py-2 text-sm text-gh-muted">取消</button><button @click="saveSettings" class="px-4 py-2 bg-gh-accent text-white rounded-gh text-sm font-medium hover:bg-gh-accent-hover">保存</button></div>
        </div>
      </div>

      <!-- 分支管理 -->
      <div v-else-if="settingsTab==='branches'" class="space-y-4">
        <div class="flex gap-2">
          <input v-model="newBranch" placeholder="新分支名" class="flex-1 px-3 py-2 border border-gh-border rounded-gh text-sm focus:outline-none focus:ring-2 focus:ring-gh-accent/30" />
          <select v-model="newBranchFrom" class="w-32 px-2 py-2 border border-gh-border rounded-gh text-sm bg-gh-surface"><option value="" disabled>源分支</option><option v-for="b in branches" :key="b" :value="b">{{ b }}</option></select>
          <button @click="createBranch" class="px-3 py-2 bg-gh-accent text-white rounded-gh text-sm hover:bg-gh-accent-hover">创建</button>
        </div>
        <div class="border border-gh-border rounded-gh divide-y divide-gh-border">
          <div v-for="b in branches" :key="b" class="flex items-center justify-between px-3 py-2 text-sm">
            <div class="flex items-center gap-2"><GitBranch class="w-4 h-4 text-gh-muted" /><span class="font-mono text-gh-text">{{ b }}</span><span v-if="b===branch" class="text-xs bg-gh-accent/10 text-gh-accent px-1.5 py-0.5 rounded">默认</span></div>
            <button @click="deleteBranch(b)" class="text-gh-danger hover:bg-red-50 rounded-gh px-2 py-1 text-xs"><Trash2 class="w-3 h-3 inline" /> 删除</button>
          </div>
        </div>
      </div>

      <!-- 成员管理 -->
      <div v-else-if="settingsTab==='members'" class="space-y-3">
        <!-- Invite form -->
        <div class="flex gap-2">
          <input v-model="inviteUserId" placeholder="用户ID" type="number" class="w-24 px-3 py-2 border border-gh-border rounded-gh text-sm" />
          <select v-model="inviteRole" class="w-28 px-2 py-2 border border-gh-border rounded-gh text-sm bg-gh-surface">
            <option value="developer">Developer</option>
            <option value="maintainer">Maintainer</option>
            <option value="reporter">Reporter</option>
          </select>
          <button @click="inviteMember" class="px-3 py-2 bg-gh-accent text-white rounded-gh text-sm hover:bg-gh-accent-hover">邀请</button>
        </div>
        <!-- Members list -->
        <div class="border border-gh-border rounded-gh divide-y divide-gh-border">
          <div v-for="m in members" :key="m.id" class="flex items-center justify-between px-3 py-2 text-sm">
            <div class="flex items-center gap-2"><span class="font-medium text-gh-text">{{ m.user?.nickname || '用户#'+m.user_id }}</span><span class="text-xs text-gh-muted bg-gh-bg px-1.5 py-0.5 rounded">{{ m.role }}</span></div>
            <button @click="removeMember(m.user_id)" class="text-gh-danger hover:bg-red-50 rounded-gh px-2 py-1 text-xs">移除</button>
          </div>
          <div v-if="members.length===0" class="px-3 py-4 text-center text-gh-muted text-sm">暂无成员</div>
        </div>
      </div>
    </div></div></Teleport>
</template>
