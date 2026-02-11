<template>
  <div class="flex flex-col items-center justify-center gap-4">
    <h1 class="text-6xl font-bold text-gray-900">404</h1>
    <p class="text-2xl text-gray-600">页面未找到</p>
    <p class="text-gray-500">{{ countdownSecond }}秒后回到<RouterLink to="/">首页</RouterLink>...</p>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRouter, RouterLink } from 'vue-router'

const router = useRouter()
const countdownSecond = ref(10)

onMounted(() => {
  const timer = setInterval(() => {
    countdownSecond.value--
    if (countdownSecond.value <= 0) {
      clearInterval(timer)
      router.push('/')
    }
  }, 1000)
})
</script>
