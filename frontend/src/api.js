import axios from 'axios'

export const ADMIN_TOKEN_KEY = 'ikuaipasser_admin_token'
export const USER_TOKEN_KEY = 'ikuaipasser_user_token'

const api = axios.create({
  baseURL: import.meta.env.VITE_API_BASE_URL || '',
  timeout: 15000,
})

export const userApi = axios.create({
  baseURL: import.meta.env.VITE_API_BASE_URL || '',
  timeout: 15000,
})

api.interceptors.request.use((config) => {
  const token = localStorage.getItem(ADMIN_TOKEN_KEY)
  if (token) {
    config.headers.Authorization = `Bearer ${token}`
  }
  return config
})

api.interceptors.response.use(
  (response) => response,
  (error) => {
    if (error.response?.status === 401) {
      localStorage.removeItem(ADMIN_TOKEN_KEY)
      if (location.pathname.startsWith('/admin')) {
        location.hash = ''
        location.assign('/admin/login')
      }
    }
    return Promise.reject(error)
  },
)

userApi.interceptors.request.use((config) => {
  const token = localStorage.getItem(USER_TOKEN_KEY)
  if (token) {
    config.headers.Authorization = `Bearer ${token}`
  }
  return config
})

userApi.interceptors.response.use(
  (response) => response,
  (error) => {
    if (error.response?.status === 401) {
      localStorage.removeItem(USER_TOKEN_KEY)
      if (!location.pathname.startsWith('/admin')) {
        location.hash = ''
        location.assign('/')
      }
    }
    return Promise.reject(error)
  },
)

export function extractData(response) {
  if (response?.data?.data !== undefined) {
    return response.data.data
  }
  if (response?.data?.items !== undefined) {
    return response.data
  }
  return response.data
}

export function apiError(error) {
  return (
    error?.response?.data?.detail ||
    error?.response?.data?.message ||
    error?.message ||
    '请求失败'
  )
}

export default api
