import { ref, computed } from 'vue'
import { defineStore } from 'pinia'
// import { getUserList } from '@/client';
import { ACCESS_ENUM, type AccessEnumType } from '@/auth/model'


export interface UserInfo {
  username: string;
  token: string;
  role: AccessEnumType;
}
export const useUserInfoStore = defineStore('userInfo', () => {
  const userInfo = ref<UserInfo>({
    username: '',
    token: '',
    role: ACCESS_ENUM.NOT_LOGIN
  })

  const isLoggedIn = computed(() => !!userInfo.value.username)
  const isAdmin = computed(() => userInfo.value.role === ACCESS_ENUM.ADMIN)
  function setUserInfo(info: UserInfo) {
    userInfo.value = info
  }

  function clearUserInfo() {
    userInfo.value = {
      username: '',
      token: '',
      role: ACCESS_ENUM.NOT_LOGIN
    }
  }

  // async function hookUserInfo() {
  //   userInfo.value = {
  //     username: 'testuser',
  //     email: 'test@test.com',
  //     role: 'admin'
  //   }
  // }


  return { userInfo, isLoggedIn, isAdmin, setUserInfo, clearUserInfo }
})
