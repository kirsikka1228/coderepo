import axios from 'axios'

const api = axios.create({ baseURL: '/api/v1' })

api.interceptors.request.use(c => {
  const t = localStorage.getItem('gitua_token')
  if (t) c.headers.Authorization = 'Bearer ' + t
  return c
})

api.interceptors.response.use(r => r, e => {
  if (e.response?.status === 401) {
    localStorage.removeItem('gitua_token')
    window.location.href = '/login'
  }
  return Promise.reject(e)
})

export const authAPI = { login: d => api.post('/auth/login', d), register: d => api.post('/auth/register', d) }
export const repoAPI = {
  create: d => api.post('/repositories', d),
  list: () => api.get('/repositories'),
  getBranches: id => api.get('/repositories/' + id + '/branches'),
  getByOwnerName: (owner, name) => api.get('/repositories/by-name?owner=' + owner + '&name=' + name),
  getCommits: (id, p) => api.get('/repositories/' + id + '/commits', { params: p }),
  getDiff: (id, p) => api.get('/repositories/' + id + '/diff', { params: p }),
  getTree: (id, p) => api.get('/repositories/' + id + '/tree', { params: p }),
  getBlob: (id, p) => api.get('/repositories/' + id + '/blob', { params: p }),
}
export const mrAPI = {
  list: (id, p) => api.get('/repositories/' + id + '/mrs', { params: p }),
  detail: (id, mr) => api.get('/repositories/' + id + '/mrs/' + mr),
  create: (id, d) => api.post('/repositories/' + id + '/mrs', d),
}
export default api
