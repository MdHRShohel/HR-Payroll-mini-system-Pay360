import axios from 'axios'
import { getToken, redirectToLogin } from './auth'

const API_URL = process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8080/api/v1'

const apiClient = axios.create({
  baseURL: API_URL,
  headers: {
    'Content-Type': 'application/json',
  },
})

// Add token to requests
apiClient.interceptors.request.use((config) => {
  const token = getToken()
  if (token) {
    config.headers.Authorization = `Bearer ${token}`
  }
  return config
})

// Handle 401 responses
apiClient.interceptors.response.use(
  (response) => response,
  (error) => {
    if (error.response?.status === 401) {
      redirectToLogin()
    }
    return Promise.reject(error)
  }
)

// Employee endpoints
export const employees = {
  list: () => apiClient.get('/employees'),
  create: (data: any) => apiClient.post('/employees', data),
  get: (id: string) => apiClient.get(`/employees/${id}`),
  update: (id: string, data: any) => apiClient.put(`/employees/${id}`, data),
  delete: (id: string) => apiClient.delete(`/employees/${id}`),
}

// Attendance endpoints
export const attendance = {
  create: (data: any) => apiClient.post('/attendance', data),
  getByMonth: (employeeId: string, month: string) =>
    apiClient.get(`/attendance/${employeeId}/${month}`),
  update: (id: string, data: any) => apiClient.put(`/attendance/${id}`, data),
}

// Leaves endpoints
export const leaves = {
  create: (data: any) => apiClient.post('/leaves', data),
  getByMonth: (employeeId: string, month: string) =>
    apiClient.get(`/leaves/${employeeId}/${month}`),
  update: (id: string, data: any) => apiClient.put(`/leaves/${id}`, data),
}

// Payroll endpoints
export const payroll = {
  generate: (data: any) => apiClient.post('/payroll/generate', data),
  get: (id: string) => apiClient.get(`/payroll/${id}`),
  updateStatus: async (id: string, status: 'draft' | 'approved' | 'paid') => {
    const payload = { status: status.toLowerCase() }
    const endpoints = [
      { method: 'put' as const, path: `/payroll/${id}/status` },
      { method: 'patch' as const, path: `/payroll/${id}/status` },
      { method: 'put' as const, path: `/payroll/status/${id}` },
      { method: 'patch' as const, path: `/payroll/status/${id}` },
    ]

    let lastError: any
    for (const endpoint of endpoints) {
      try {
        if (endpoint.method === 'put') {
          return await apiClient.put(endpoint.path, payload)
        }
        return await apiClient.patch(endpoint.path, payload)
      } catch (error: any) {
        lastError = error
        const code = error?.response?.status
        if (code !== 404 && code !== 405) {
          throw error
        }
      }
    }

    throw lastError
  },
  getByMonth: (month: string) => apiClient.get(`/payroll/month/${month}`),
  getByEmployee: (employeeId: string) =>
    apiClient.get(`/payroll/employee/${employeeId}`),
  exportCsv: (month: string) =>
    apiClient.get(`/payroll/export/${month}`, { responseType: 'blob' }),
}

export const payslips = {
  list: (limit = 20) => apiClient.get(`/payslips?limit=${limit}`),
  generate: (payrollId: string) => apiClient.post(`/payslips/${payrollId}/generate`, {}),
  get: (payslipId: string) => apiClient.get(`/payslips/${payslipId}`),
  download: (payslipId: string) => apiClient.get(`/payslips/${payslipId}/download`, { responseType: 'blob' }),
}

export default apiClient
