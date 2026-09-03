import axios from 'axios'

const api = axios.create({
  baseURL: '/api',
  headers: { 'Content-Type': 'application/json' },
})

export async function getBusinesses() {
  const res = await api.get('/businesses')
  return res.data
}

export async function createBusiness(name: string, address: string, phone: string, website: string) {
  const res = await api.post('/audits', { name, address, phone, website })
  return res.data
}

export async function getAudits(businessId: string) {
  const res = await api.get(`/audits/${businessId}`)
  return res.data
}

export async function getScore(businessId: string) {
  const res = await api.get(`/audits/${businessId}/score`)
  return res.data
}
