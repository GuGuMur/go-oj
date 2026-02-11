// Add a request interceptor
// import axios from 'axios'
import { useToken } from '@/composables/useStorage'
import { client } from '@/client/client.gen'

client.instance.interceptors.request.use((config) => {
  const { getToken } = useToken()
  const token = getToken()
  if (token) {
    config.headers.Authorization = `Bearer ${token}`
  }
  return config
})
