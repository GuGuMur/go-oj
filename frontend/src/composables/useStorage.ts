import { useStorage as useStorageVueuse } from '@vueuse/core'

/**
 * JWT Token管理
 */
export const TOKEN_KEY = 'gooj_token'

export function useToken() {
  const token = useStorageVueuse<string>(TOKEN_KEY, '')

  const getToken = () => token.value
  const setTokenValue = (t: string) => {
    token.value = t
  }
  const clearToken = () => {
    token.value = ''
  }
  const hasToken = () => token.value !== ''

  return {
    token,
    getToken,
    setTokenValue,
    clearToken,
    hasToken,
  }
}

