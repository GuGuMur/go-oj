<script setup lang="ts">
import { computed } from 'vue'
import { useRoute, useRouter, RouterView } from 'vue-router'
import { NCard, NTabs, NTabPane, NIcon } from 'naive-ui'
import { SettingsOutline as SettingsIcon, PeopleOutline as PeopleIcon } from '@vicons/ionicons5'

const route = useRoute()
const router = useRouter()

const currentTab = computed(() => {
  if (route.name === 'admin-users') return 'users'
  return 'site'
})

const handleTabChange = (value: string) => {
  router.push({ name: value === 'users' ? 'admin-users' : 'admin-site' })
}
</script>

<template>
  <div class="flex flex-col gap-6">
    <n-card bordered>
      <div class="text-xl font-semibold text-gray-900">管理后台</div>
      <div class="mt-2 text-sm text-gray-600">管理系统配置、用户与运行状态。</div>
    </n-card>

    <n-card bordered>
      <n-tabs type="line" :value="currentTab" @update:value="handleTabChange">
        <n-tab-pane name="site">
          <template #tab>
            <n-icon><SettingsIcon /></n-icon>
            <span class="ml-2">站点概览</span>
          </template>
        </n-tab-pane>
        <n-tab-pane name="users">
          <template #tab>
            <n-icon><PeopleIcon /></n-icon>
            <span class="ml-2">用户管理</span>
          </template>
        </n-tab-pane>
      </n-tabs>
    </n-card>

    <RouterView />
  </div>
</template>
