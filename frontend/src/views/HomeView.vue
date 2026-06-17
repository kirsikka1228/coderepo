<script setup>
import { useRouter } from 'vue-router'
import { useAuthStore } from '../stores/auth'
import { computed } from 'vue'
import { FolderGit2, GitBranch, Shield, Users, Rocket, ArrowRight } from 'lucide-vue-next'

const router = useRouter()
const auth = useAuthStore()

const features = [
  { icon: GitBranch, title: 'Git 仓库托管', desc: '创建和管理 Git 仓库，支持分支浏览、提交历史查询和代码差异比对' },
  { icon: Shield, title: '权限控制', desc: '四级角色权限（Owner/Maintainer/Developer/Reporter），分支保护与质量门禁' },
  { icon: Users, title: '团队协作', desc: '合并请求（MR）工作流，代码审查，成员管理，协作开发' },
  { icon: Rocket, title: '自动化发布', desc: 'Release 版本管理，Webhook 事件通知，CI/CD 集成' },
  { icon: FolderGit2, title: '大文件存储', desc: 'MinIO 对象存储，分块断点续传，秒传策略，文件版本管理' },
  { icon: Shield, title: '质量保障', desc: 'SonarQube 代码质量扫描，合并前质量门禁检查，审计日志' },
]

function goLogin() { router.push('/login') }
function goRegister() { router.push('/register') }
function goDashboard() { auth.isLoggedIn ? router.push('/dashboard') : goLogin() }
</script>

<template>
  <div class="min-h-screen bg-gh-bg animate-fade-in">
    <!-- Nav -->
    <nav class="border-b border-gh-border bg-gh-surface/80 backdrop-blur-sm sticky top-0 z-40">
      <div class="max-w-6xl mx-auto px-6 h-14 flex items-center justify-between">
        <div class="flex items-center gap-2">
          <FolderGit2 class="w-6 h-6 text-gh-accent" />
          <span class="text-lg font-bold text-gh-text">Gitua</span>
        </div>
        <div class="flex items-center gap-3">
          <button v-if="!auth.isLoggedIn" @click="goLogin" class="text-sm text-gh-muted hover:text-gh-text transition-colors">登录</button>
          <button v-if="!auth.isLoggedIn" @click="goRegister" class="px-4 py-1.5 bg-gh-accent text-white text-sm rounded-gh hover:bg-gh-accent-hover transition-colors">注册</button>
          <button v-else @click="goDashboard" class="px-4 py-1.5 bg-gh-accent text-white text-sm rounded-gh hover:bg-gh-accent-hover transition-colors">进入工作台</button>
        </div>
      </div>
    </nav>

    <!-- Hero -->
    <section class="max-w-4xl mx-auto px-6 py-24 text-center">
      <h1 class="text-5xl font-extrabold text-gh-text mb-6 tracking-tight animate-slide-up">
        新一代代码托管平台
      </h1>
      <p class="text-lg text-gh-muted mb-10 max-w-2xl mx-auto leading-relaxed" style="animation: slideUp 0.4s 0.1s ease both;">
        Gitua 是面向开发团队的生产级代码托管与协作平台，提供 Git 仓库管理、合并请求、大文件存储、CI/CD 集成等一站式服务。
      </p>
      <div class="flex items-center justify-center gap-4" style="animation: slideUp 0.4s 0.2s ease both;">
        <button @click="goRegister" class="px-8 py-3 bg-gh-accent text-white rounded-gh text-base font-medium hover:bg-gh-accent-hover transition-all shadow-lg shadow-gh-accent/20 hover:shadow-xl hover:-translate-y-0.5 flex items-center gap-2">
          立即开始 <ArrowRight class="w-4 h-4" />
        </button>
        <button @click="goLogin" class="px-8 py-3 border border-gh-border text-gh-text rounded-gh text-base font-medium hover:bg-gh-bg transition-colors">
          已有账号
        </button>
      </div>
    </section>

    <!-- Features -->
    <section class="max-w-6xl mx-auto px-6 pb-24">
      <div class="text-center mb-14">
        <h2 class="text-3xl font-bold text-gh-text mb-4">核心功能</h2>
        <p class="text-gh-muted">覆盖代码托管全生命周期的完整工具体系</p>
      </div>
      <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
        <div v-for="f in features" :key="f.title"
          class="bg-gh-surface border border-gh-border rounded-xl p-6 hover:border-gh-accent/30 hover:shadow-lg hover:-translate-y-0.5 transition-all duration-200">
          <component :is="f.icon" class="w-8 h-8 text-gh-accent mb-4" />
          <h3 class="text-lg font-semibold text-gh-text mb-2">{{ f.title }}</h3>
          <p class="text-sm text-gh-muted leading-relaxed">{{ f.desc }}</p>
        </div>
      </div>
    </section>

    <!-- Footer -->
    <footer class="border-t border-gh-border py-8 text-center text-sm text-gh-muted">
      &copy; 2026 Gitua. Built with Go + Vue 3.
    </footer>
  </div>
</template>
