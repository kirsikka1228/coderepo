import { defineStore } from 'pinia'
import { ref } from 'vue'
import { repoAPI } from '../api'

export const useRepoStore = defineStore('repo', () => {
  const repos = ref([])
  const currentRepo = ref(null)
  const branches = ref([])
  const files = ref([])
  const readme = ref('')
  const loading = ref(false)

  async function fetchRepos() {
    try {
      const { data } = await repoAPI.list()
      repos.value = data.data || []
    } catch (e) {
      // silently fail
    }
  }

  async function fetchBranches(repoId) {
    const { data } = await repoAPI.getBranches(repoId)
    branches.value = data.data || []
  }

  async function fetchCommits(repoId, branch = 'main', page = 1) {
    const { data } = await repoAPI.getCommits(repoId, { branch, page, page_size: 30 })
    return data.data || []
  }

  async function fetchDiff(repoId, from, to) {
    const { data } = await repoAPI.getDiff(repoId, { from, to })
    return data.data || []
  }

  return { repos, currentRepo, branches, files, readme, loading, fetchRepos, fetchBranches, fetchCommits, fetchDiff }
})
