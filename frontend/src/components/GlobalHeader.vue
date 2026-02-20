<template>
  <n-layout-header bordered>
    <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
      <div class="flex items-center h-12">
        <RouterLink to="/" class="flex items-center gap-3 mr-8 no-underline text-gray-900">
          <img src="@/assets/logo.svg" alt="Logo" class="h-8 w-8" />
          <span class="text-xl font-semibold ">GO-OJ</span>
        </RouterLink>

        <n-menu v-model:value="activeKey" mode="horizontal" :options="menuOptions" class="flex-1" />

        <n-popover v-if="isLoggedIn" trigger="hover" placement="bottom-end">
          <template #trigger>
            <n-button quaternary type="primary">
              {{ userInfo.userName || userInfo.userAccount }}
            </n-button>
          </template>
          <div class="text-sm">
            <div class="font-medium text-gray-900">{{ userInfo.userName || userInfo.userAccount }}</div>
            <div class="font-medium text-gray-900">权限：{{ showUserRole() }}</div>
            <div class="mt-3 flex flex-col gap-2">
              <n-button quaternary type="primary" @click="() => router.push({ name: 'profile' })">
                个人中心
              </n-button>
              <n-button quaternary type="warning" bordered @click="handleLogout">
                退出登录
              </n-button>
            </div>
          </div>
        </n-popover>
        <n-dropdown v-else trigger="hover" placement="bottom-end" :options="authOptions" @select="handleAuthSelect">
          <n-button secondary type="primary">
            <template #icon>
              <n-icon>
                <LoginIcon />
              </n-icon>
            </template>
            登录 / 注册
          </n-button>
        </n-dropdown>

      </div>
    </div>
  </n-layout-header>
</template>
<script setup lang="ts">

import { ref, h, computed, type Component } from 'vue'
import { storeToRefs } from 'pinia'
import {
  NIcon,
  NMenu,
  NLayoutHeader,
  NButton,
  NPopover,
  NDropdown,
} from 'naive-ui'
import { RouterLink, useRoute, useRouter } from 'vue-router'
import type { MenuOption } from 'naive-ui'
import {
  HomeOutline as HomeIcon,
  InformationCircleOutline as AboutIcon,
  LogInOutline as LoginIcon,
  PersonAddOutline as RegisterIcon,
  AddCircleOutline as AddIcon,
} from '@vicons/ionicons5'
import { UserAdmin as AdminIcon } from '@vicons/carbon'
import { useUserInfoStore } from '@/stores/userInfo'
import { ACCESS_ENUM, type AccessEnumType } from '@/auth/model'
import { checkAuth } from '@/auth/action'
import { postUserLogout } from '@/client'


const route = useRoute()
const router = useRouter()
const userInfoStore = useUserInfoStore()
const { userInfo, isLoggedIn } = storeToRefs(userInfoStore)

const showUserRole = () => {
  switch (userInfo.value?.role) {
    case ACCESS_ENUM.ADMIN:
      return '管理员'
    case ACCESS_ENUM.USER:
      return '普通用户'
    default:
      return '未知角色'
  }
}
function renderIcon(icon: Component) {
  return () => h(NIcon, null, { default: () => h(icon) })
}

type MenuOptionWithAuth = MenuOption & { requiredAuth?: AccessEnumType }

const baseOptions: MenuOptionWithAuth[] = [
  {
    label: () =>
      h(
        RouterLink,
        {
          to: {
            name: 'home',
          },
        },
        { default: () => '首页' }
      ),
    key: 'home',
    icon: renderIcon(HomeIcon),
  },
  {
    label: () =>
      h(
        RouterLink,
        {
          to: {
            name: 'question-list',
          },
        },
        { default: () => '题库' }
      ),
    key: 'question-list',
    icon: renderIcon(AboutIcon),
  },
  {
    label: () =>
      h(
        RouterLink,
        {
          to: {
            name: 'question-add',
          },
        },
        { default: () => '添加题目' }
      ),
    key: 'question-add',
    icon: renderIcon(AddIcon),
    requiredAuth: ACCESS_ENUM.ADMIN,
  },
  {
    label: () =>
      h(
        RouterLink,
        {
          to: {
            name: 'question-submission-list',
          },
        },
        { default: () => '我的提交' }
      ),
    key: 'question-submission-list',
    icon: renderIcon(AboutIcon),
    requiredAuth: ACCESS_ENUM.USER,
  },
  // {
  //   label: () =>
  //     h(
  //       RouterLink,
  //       {
  //         to: {
  //           name: 'about',
  //         },
  //       },
  //       { default: () => '关于' }
  //     ),
  //   key: 'about',
  //   icon: renderIcon(AboutIcon),
  // },
  {
    label: () =>
      h(
        RouterLink,
        {
          to: {
            name: 'admin',
          },
        },
        { default: () => '管理' }
      ),
    key: 'admin',
    icon: renderIcon(AdminIcon),
    requiredAuth: ACCESS_ENUM.ADMIN,
  }
]

const menuOptions = computed<MenuOption[]>(() => {
  return baseOptions.filter(option => {
    if (option.requiredAuth) {
      return checkAuth(userInfo.value, option.requiredAuth)
    }
    return true
  })
})

const activeKey = ref(route.name as string)

const authOptions = [
  {
    label: '登录',
    key: 'login',
    icon: renderIcon(LoginIcon),
  },
  {
    label: '注册',
    key: 'register',
    icon: renderIcon(RegisterIcon),
  },
]

const handleAuthSelect = async (key: string) => {
  if (key === 'login') {
    await router.push({ name: 'login' })
  } else if (key === 'register') {
    await router.push({ name: 'register' })
  }
}

const handleLogout = async () => {
  try {
    await postUserLogout()
  } finally {
    userInfoStore.clearUserInfo()
    await router.push({ name: 'home' })

  }
}
</script>
