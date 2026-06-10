<script setup>
import { ref, computed } from 'vue'
import { useRoute } from 'vue-router'
import Sidebar from '../components/Sidebar.vue'
import { ArrowLeft, Download } from 'lucide-vue-next'

const route = useRoute()
const owner = route.params.owner
const repo = route.params.repo
const filePath = route.params.pathMatch

const code = ref(`package main

import "fmt"

func main() {
\tfmt.Println("Hello, gitua!")
}
`)
const lines = computed(() => code.value.split("\n"))

const goKeywords = new Set(['package', 'import', 'func', 'type', 'struct', 'interface', 'var', 'const', 'return', 'if', 'else', 'for', 'range', 'switch', 'case', 'default', 'go', 'defer', 'chan', 'map', 'string', 'int', 'bool', 'error', 'nil', 'true', 'false', 'make', 'new', 'append'])

function highlightLine(line) {
  let html = line.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;')
  const words = html.split(/(\s+|"|'|`|\(|\)|{|}|\[|\]|\.|,|:)/)
  return words.map(w => goKeywords.has(w) ? '<span class="text-gh-accent font-medium">' + w + '</span>' :
    /^"|^'|^`$/.test(w) ? '<span class="text-gh-success">' + w + '</span>' : w).join('')
}
</script>
<template>
  <div class="flex h-screen">
    <Sidebar />
    <main class="flex-1 overflow-y-auto">
      <div class="border-b border-gh-border bg-gh-surface px-6 py-2 flex items-center gap-4">
        <button @click="$router.back()" class="flex items-center gap-1 text-sm text-gh-muted hover:text-gh-text"><ArrowLeft class="w-4 h-4" />Back</button>
        <span class="text-sm text-gh-text font-medium truncate">{{ filePath }}</span>
        <button class="ml-auto flex items-center gap-1 text-sm text-gh-muted hover:text-gh-text"><Download class="w-4 h-4" />Download</button>
      </div>
      <div class="max-w-4xl mx-auto px-6 py-4">
        <div class="border border-gh-border rounded-gh overflow-hidden bg-gh-surface">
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
