import router from '@/router'
import { useUserInfoStore } from '@/stores/userInfo'
import { checkAuth } from './action'
import { ACCESS_ENUM } from './model'

router.beforeEach((to, from, next) => {
  const userInfoStore = useUserInfoStore()
  if (!checkAuth(userInfoStore.userInfo, to.meta.requiresAdmin ? ACCESS_ENUM.ADMIN : ACCESS_ENUM.NOT_LOGIN)) {
    return {
      path: '/',
      query: { redirect: to.fullPath },
    }
  }
})
