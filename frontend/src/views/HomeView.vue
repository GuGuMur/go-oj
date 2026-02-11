<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { NButton, NCard, NEmpty, NGrid, NGridItem, NSkeleton, NTag, NThing, useMessage } from 'naive-ui'
import { postQuestionListPageVo, type HandlersQuestionVo } from '@/client'
import { useTimeAgo } from '@vueuse/core'

const router = useRouter()
const message = useMessage()

const loading = ref(true)
const questions = ref<HandlersQuestionVo[]>([])

const formatTime = (time?: string) => (time ? useTimeAgo(time).value : '')

const fetchList = async () => {
  loading.value = true
  try {
    const res = await postQuestionListPageVo({
      body: {
        current: 1,
        pageSize: 6,
      },
    })
    if (res.data?.code !== 0) {
      message.warning(res.data?.message || '获取题目失败')
      return
    }
    questions.value = res.data?.data?.records ?? []
  } catch (error) {
    message.error('获取题目失败')
  } finally {
    loading.value = false
  }
}

const goToList = () => router.push({ name: 'question-list' })
const goToDetail = (id?: number) => {
  if (!id) return
  router.push({ name: 'question-detail', params: { id } })
}

onMounted(fetchList)
</script>

<template>
  <div class="flex flex-col gap-6">
    <n-card bordered class="bg-white">
      <div class="flex flex-col gap-4 md:flex-row md:items-center md:justify-between">
        <div>
          <div class="text-3xl font-bold text-gray-900">Go OJ</div>
          <div class="mt-2 text-gray-600">快速进入题库，选择语言，开始你的练习。</div>
        </div>
        <n-button type="primary" size="large" @click="goToList">进入题库</n-button>
      </div>
    </n-card>

    <n-card title="最新题目" bordered>
      <n-grid :cols="1" :x-gap="16" :y-gap="16" responsive="screen" class="!grid md:!grid-cols-2 lg:!grid-cols-3">
        <n-grid-item v-if="loading" v-for="index in 6" :key="index">
          <n-card bordered>
            <n-skeleton text :repeat="3" />
          </n-card>
        </n-grid-item>

        <n-grid-item v-else-if="questions.length === 0" :span="3">
          <n-empty description="暂无题目" />
        </n-grid-item>

        <n-grid-item v-else v-for="item in questions" :key="item.id">
          <n-card bordered hoverable @click="goToDetail(item.id)">
            <n-thing :title="item.title || '未命名题目'" content-style="margin-top: 8px">
              <div class="line-clamp-2 text-sm text-gray-600">{{ item.content || '暂无描述' }}</div>
              <div class="mt-3 flex flex-wrap gap-2">
                <n-tag v-for="tag in item.tags || []" :key="tag" size="small" type="info">{{ tag }}</n-tag>
              </div>
              <div class="mt-3 text-xs text-gray-400">{{ formatTime(item.createTime) }}</div>
            </n-thing>
          </n-card>
        </n-grid-item>
      </n-grid>
    </n-card>
  </div>
</template>
