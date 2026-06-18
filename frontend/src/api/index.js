import axios from 'axios'

const api = axios.create({ baseURL: '/api/v1' })

api.interceptors.request.use(c => {
  const t = localStorage.getItem('gitua_token')
  if (t && t !== 'undefined') c.headers.Authorization = 'Bearer ' + t
  return c
})

api.interceptors.response.use(r => r, e => {
  if (e.response?.status === 401) {
    localStorage.removeItem('gitua_token')
    localStorage.removeItem('gitua_user')
    window.location.href = '/login'
  }
  return Promise.reject(e)
})

export const authAPI = { login: d => api.post('/auth/login', d), register: d => api.post('/auth/register', d) }
export const repoAPI = {
  create: d => api.post('/repositories', d),
  list: () => api.get('/repositories'),
  listStarred: () => api.get('/repositories?starred=true'),
  getBranches: id => api.get('/repositories/' + id + '/branches'),
  getByOwnerName: (owner, name) => api.get('/repositories/lookup?owner=' + owner + '&name=' + name),
  getCommits: (id, p) => api.get('/repositories/' + id + '/commits', { params: p }),
  getCommitFiles: (id, hash) => api.get('/repositories/' + id + '/commits/' + hash + '/files'),
  getDiff: (id, p) => api.get('/repositories/' + id + '/diff', { params: p }),
  getTree: (id, p) => api.get('/repositories/' + id + '/tree', { params: p }),
  getBlob: (id, p) => api.get('/repositories/' + id + '/blob', { params: p, responseType: 'text' }),
  commitFile: (id, d) => api.post('/repositories/' + id + '/commit', d),
  update: (id, d) => api.put('/repositories/' + id, d),
  delete: id => api.delete('/repositories/' + id),
  restore: id => api.post('/repositories/' + id + '/restore'),
  star: id => api.post('/repositories/' + id + '/star'),
  unstar: id => api.delete('/repositories/' + id + '/star'),
  checkStar: id => api.get('/repositories/' + id + '/star'),
  createBranch: (id, d) => api.post('/repositories/' + id + '/branches', d),
  deleteBranch: (id, name) => api.delete('/repositories/' + id + '/branches/' + encodeURIComponent(name)),
  renameBranch: (id, oldName, newName) => api.put('/repositories/' + id + '/branches/' + encodeURIComponent(oldName), { new_name: newName }),
  getMembers: id => api.get('/repositories/' + id + '/members'),
  addMember: (id, d) => api.post('/repositories/' + id + '/members', d),
  removeMember: (id, uid) => api.delete('/repositories/' + id + '/members/' + uid),
  updateMember: (id, uid, d) => api.put('/repositories/' + id + '/members/' + uid, d),
  getReleases: id => api.get('/repositories/' + id + '/releases'),
  getDefaultBranch: id => api.get('/repositories/' + id + '/default-branch'),
  setDefaultBranch: (id, branch) => api.put('/repositories/' + id + '/default-branch', { branch_name: branch }),
  fork: (id, name) => api.post('/repositories/' + id + '/fork', { name }),
  downloadZip: (id, fileIds) => api.post('/repositories/' + id + '/files/download-zip', { file_ids: fileIds }, { responseType: 'blob' }),
}
export const mrAPI = {
  list: (id, p) => api.get('/repositories/' + id + '/mrs', { params: p }),
  detail: (id, mr) => api.get('/repositories/' + id + '/mrs/' + mr),
  create: (id, d) => api.post('/repositories/' + id + '/mrs', d),
  merge: (id, mr) => api.post('/repositories/' + id + '/mrs/' + mr + '/merge'),
  forceMerge: (id, mr, reason) => api.post('/repositories/' + id + '/mrs/' + mr + '/force-merge', { reason }),
}
export const fileAPI = {
  download: (id, fid) => api.get('/repositories/' + id + '/files/' + fid + '/download', { responseType: 'blob' }),
  delete: (id, fid) => api.delete('/repositories/' + id + '/files/' + fid),
  rename: (id, fid, name) => api.put('/repositories/' + id + '/files/' + fid + '/rename', { new_name: name }),
  upload: (id, fd, onProgress) => api.post('/repositories/' + id + '/files/init', fd, onProgress ? { onUploadProgress: onProgress } : {}),
}
export const issueAPI = {
  list: (id, p) => api.get('/repositories/' + id + '/issues', { params: p }),
  create: (id, d) => api.post('/repositories/' + id + '/issues', d),
  close: (id, iid) => api.put('/repositories/' + id + '/issues/' + iid + '/close'),
}
export default api
