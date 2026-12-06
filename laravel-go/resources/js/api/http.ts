import axios from 'axios'
import { ElMessage } from 'element-plus'

const http = axios.create({
  baseURL: '/api',
  timeout: 30000,
})

http.interceptors.request.use((config) => {
  const token = localStorage.getItem('token')
  if (token) {
    config.headers['Auth-Token'] = token
  }
  return config
})

http.interceptors.response.use(
  (response) => {
    const body = response.data
    if (body && body.code === 0) {
      return body.data
    }
    if (body && body.code === 401) {
      localStorage.clear()
      window.location.hash = '#/user/login'
      return Promise.reject(new Error(body.message || '认证失败'))
    }
    if (body && body.code === 801) {
      window.location.hash = '#/install'
      return Promise.reject(new Error(body.message || '应用未安装'))
    }
    const message = body?.message || '请求失败'
    ElMessage.error(message)
    return Promise.reject(new Error(message))
  },
  (error) => {
    ElMessage.error('请求失败 - ' + error.message)
    return Promise.reject(error)
  },
)

export function get<T>(url: string, params?: Record<string, any>): Promise<T> {
  return http.get(url, { params }) as unknown as Promise<T>
}

function toForm(data?: Record<string, any>): URLSearchParams {
  const form = new URLSearchParams()
  if (!data) return form
  Object.entries(data).forEach(([key, value]) => {
    if (value === undefined || value === null) return
    if (Array.isArray(value)) {
      form.append(key, value.join(','))
    } else {
      form.append(key, String(value))
    }
  })
  return form
}

export function post<T>(url: string, data?: Record<string, any>): Promise<T> {
  return http.post(url, toForm(data), {
    headers: { 'Content-Type': 'application/x-www-form-urlencoded' },
  }) as unknown as Promise<T>
}
