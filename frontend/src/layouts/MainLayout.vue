<template>
  <n-flex vertical style="height: 100vh">
    <GlobalHeader />

    <n-layout-content bordered class="flex-1">
      <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
        <RouterView />
      </div>
    </n-layout-content>

    <n-layout-footer bordered >
      <div class="max-w-7xl mx-auto px-4 py-4 text-center text-sm ">
          <a
            href="https://github.com/GuGuMur/go-oj"
            target="_blank"
            rel="noopener noreferrer"
            class="text-gray-500 hover:text-gray-900 transition-colors"
            style="text-decoration: none;"
          >
            GitHub
          </a>
          · © {{ new Date().getFullYear() }} GO-OJ
      </div>
    </n-layout-footer>
  </n-flex>
</template>

<script setup lang="ts">
import {
  NLayout,
  NLayoutContent,
  NLayoutFooter,
  NFlex,
} from 'naive-ui'
import GlobalHeader from '@/components/GlobalHeader.vue'
import { useRoute } from 'vue-router'

const route = useRoute()


</script>

<style scoped>
:deep(.n-menu.n-menu--horizontal) {
  background-color: transparent;
}

:deep(.n-menu-item) {
  border-radius: 6px;
}
</style>
