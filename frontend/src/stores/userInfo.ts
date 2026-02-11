import { ref, computed } from 'vue'
import { defineStore } from 'pinia'
import { ACCESS_ENUM, type AccessEnumType } from '@/auth/model'
import { useToken } from '@/composables/useStorage'
import { getUserGetLogin } from '@/client'


export interface UserInfo {
  id: number;
  userAccount: string;
  userName: string;
  role: AccessEnumType;
}
export const useUserInfoStore = defineStore('userInfo', () => {
  const { getToken, clearToken } = useToken()

  const userInfo = ref<UserInfo>({
    id: 0,
    userAccount: '',
    userName: '',
    role: ACCESS_ENUM.NOT_LOGIN
  })
  const loaded = ref(false)

  const isLoggedIn = computed(() => userInfo.value.id > 0)
  const isAdmin = computed(() => userInfo.value.role === ACCESS_ENUM.ADMIN)

  function setUserInfo(info: UserInfo) {
    userInfo.value = info
    loaded.value = true
  }

  function clearUserInfo() {
    userInfo.value = {
      id: 0,
      userAccount: '',
      userName: '',
      role: ACCESS_ENUM.NOT_LOGIN
    }
    clearToken()
    loaded.value = true
  }

  async function fetchLoginUser() {
    // 如果没有token，直接清除用户信息
    if (!getToken()) {
      clearUserInfo()
      return
    }

    if (loaded.value) {
      return
    }
    try {
      const res = await getUserGetLogin()
      if (res.data?.code === 0 && res.data?.data) {
        const data = res.data.data
        setUserInfo({
          id: data.id ?? 0,
          userAccount: data.userAccount ?? '',
          userName: data.userName ?? '',
          role: (data.userRole as AccessEnumType) ?? ACCESS_ENUM.NOT_LOGIN,
        })
        return
      }
    } catch (error) {
      // 如果获取失败，清除token和用户信息
      console.error('Failed to fetch login user:', error)
      clearToken()
    }
    clearUserInfo()
  }

  return { userInfo, isLoggedIn, isAdmin, setUserInfo, clearUserInfo, fetchLoginUser }
})
