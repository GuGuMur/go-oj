<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  NButton,
  NCard,
  NDescriptions,
  NDescriptionsItem,
  NDivider,
  NDynamicInput,
  NDynamicTags,
  NForm,
  NFormItem,
  NInput,
  NInputNumber,
  NModal,
  NPopconfirm,
  NTag,
  useMessage,
} from 'naive-ui'
import { getQuestionGet, getQuestionGetVo, postQuestionDelete, postQuestionUpdate, type HandlersQuestionVo, type ModelsQuestion } from '@/client'
import { useTimeAgo } from '@vueuse/core'
import { useUserInfoStore } from '@/stores/userInfo'
import { storeToRefs } from 'pinia'

const route = useRoute()
const router = useRouter()
const message = useMessage()

const loading = ref(false)
const question = ref<HandlersQuestionVo | null>(null)
const editVisible = ref(false)
const editLoading = ref(false)
const editForm = ref({
  id: 0,
  title: '',
  content: '',
  answer: '',
  tags: [] as string[],
  judgeConfig: {
    timeLimit: 1000,
    memoryLimit: 256,
    stackLimit: 256,
  },
  judgeCase: [{ input: '', output: '' }],
})

const userInfoStore = useUserInfoStore()
const { isAdmin } = storeToRefs(userInfoStore)

const questionId = computed(() => Number(route.params.id))
const createTimeText = computed(() =>
  question.value?.createTime ? useTimeAgo(question.value.createTime).value : ''
)

const fetchDetail = async () => {
  if (!questionId.value) return
  loading.value = true
  try {
    const res = await getQuestionGetVo({
      query: { id: questionId.value },
    })
    if (res.data?.code !== 0) {
      message.warning(res.data?.message || '获取题目失败')
      return
    }
    question.value = res.data?.data ?? null
  } catch (error) {
    message.error('获取题目失败')
  } finally {
    loading.value = false
  }
}

const safeParseJson = <T,>(value?: string, fallback?: T): T | undefined => {
  if (!value) return fallback
  try {
    return JSON.parse(value) as T
  } catch (error) {
    return fallback
  }
}

const openEdit = async () => {
  if (!questionId.value) return
  editLoading.value = true
  try {
    const res = await getQuestionGet({ query: { id: questionId.value } })
    if (res.data?.code !== 0 || !res.data?.data) {
      message.warning(res.data?.message || '获取题目失败')
      return
    }
    const data = res.data.data as ModelsQuestion
    editForm.value = {
      id: data.id || questionId.value,
      title: data.title || '',
      content: data.content || '',
      answer: data.answer || '',
      tags: safeParseJson<string[]>(data.tags, []) || [],
      judgeConfig: safeParseJson(data.judgeConfig, {
        timeLimit: 1000,
        memoryLimit: 256,
        stackLimit: 256,
      }) || {
        timeLimit: 1000,
        memoryLimit: 256,
        stackLimit: 256,
      },
      judgeCase: safeParseJson<Array<{ input: string; output: string }>>(data.judgeCase, [
        { input: '', output: '' },
      ]) || [{ input: '', output: '' }],
    }
    editVisible.value = true
  } catch (error) {
    message.error('获取题目失败')
  } finally {
    editLoading.value = false
  }
}

const handleUpdate = async () => {
  editLoading.value = true
  try {
    const res = await postQuestionUpdate({
      body: {
        id: editForm.value.id,
        title: editForm.value.title,
        content: editForm.value.content,
        answer: editForm.value.answer,
        tags: editForm.value.tags,
        judgeConfig: editForm.value.judgeConfig,
        judgeCase: editForm.value.judgeCase,
      },
    })
    if (res.data?.code !== 0) {
      message.warning(res.data?.message || '更新失败')
      return
    }
    message.success('更新成功')
    editVisible.value = false
    fetchDetail()
  } catch (error) {
    message.error('更新失败')
  } finally {
    editLoading.value = false
  }
}

const handleDelete = async () => {
  if (!questionId.value) return
  editLoading.value = true
  try {
    const res = await postQuestionDelete({ body: { id: questionId.value } })
    if (res.data?.code !== 0) {
      message.warning(res.data?.message || '删除失败')
      return
    }
    message.success('删除成功')
    router.push({ name: 'question-list' })
  } catch (error) {
    message.error('删除失败')
  } finally {
    editLoading.value = false
  }
}

const goToSubmit = () => {
  if (!questionId.value) return
  router.push({ name: 'question-submit', params: { id: questionId.value } })
}

onMounted(fetchDetail)
</script>

<template>
  <div class="flex flex-col gap-6">
    <n-card bordered :loading="loading">
      <div class="flex flex-col gap-4">
        <div>
          <div class="text-2xl font-semibold text-gray-900">{{ question?.title || '题目详情' }}</div>
          <div class="mt-2 text-sm text-gray-500">{{ createTimeText }}</div>
        </div>
        <div class="flex flex-wrap gap-2">
          <n-tag v-for="tag in question?.tags || []" :key="tag" size="small" type="info">{{ tag }}</n-tag>
        </div>
        <div class="text-sm text-gray-700 whitespace-pre-wrap">{{ question?.content || '暂无内容' }}</div>
        <n-divider />
        <n-descriptions title="提交统计" :column="3" size="small" bordered>
          <n-descriptions-item label="提交数">{{ question?.submitNum ?? 0 }}</n-descriptions-item>
          <n-descriptions-item label="通过数">{{ question?.acceptedNum ?? 0 }}</n-descriptions-item>
          <n-descriptions-item label="点赞">{{ question?.thumbNum ?? 0 }}</n-descriptions-item>
        </n-descriptions>
        <div class="flex gap-3">
          <n-button type="primary" @click="goToSubmit">开始作答</n-button>
          <n-button secondary @click="router.push({ name: 'question-list' })">返回题库</n-button>
          <template v-if="isAdmin">
            <n-button type="warning" secondary :loading="editLoading" @click="openEdit">编辑</n-button>
            <n-popconfirm
              :show-icon="false"
              :positive-button-props="{ type: 'error' }"
              @positive-click="handleDelete"
            >
              <template #trigger>
                <n-button type="error" secondary :loading="editLoading">删除</n-button>
              </template>
              确认删除该题目？
            </n-popconfirm>
          </template>
        </div>
      </div>
    </n-card>

    <n-modal v-model:show="editVisible" preset="card" title="编辑题目" style="width: 860px">
      <n-form label-width="90">
        <n-form-item label="标题">
          <n-input v-model:value="editForm.title" placeholder="请输入题目标题" />
        </n-form-item>
        <n-form-item label="描述">
          <n-input v-model:value="editForm.content" type="textarea" :rows="4" placeholder="请输入题目描述" />
        </n-form-item>
        <n-form-item label="答案">
          <n-input v-model:value="editForm.answer" type="textarea" :rows="4" placeholder="请输入参考答案" />
        </n-form-item>
        <n-form-item label="标签">
          <n-dynamic-tags v-model:value="editForm.tags" />
        </n-form-item>
        <n-form-item label="判题配置">
          <div class="flex flex-wrap gap-3">
            <n-input-number v-model:value="editForm.judgeConfig.timeLimit" :min="100" :step="100" placeholder="时间(ms)" />
            <n-input-number v-model:value="editForm.judgeConfig.memoryLimit" :min="64" :step="64" placeholder="内存(MB)" />
            <n-input-number v-model:value="editForm.judgeConfig.stackLimit" :min="64" :step="64" placeholder="栈(MB)" />
          </div>
        </n-form-item>
        <n-form-item label="判题用例">
          <n-dynamic-input v-model:value="editForm.judgeCase">
            <template #default="{ value }">
              <div class="flex w-full gap-2">
                <n-input v-model:value="value.input" placeholder="输入" />
                <n-input v-model:value="value.output" placeholder="输出" />
              </div>
            </template>
          </n-dynamic-input>
        </n-form-item>
      </n-form>
      <div class="mt-4 flex justify-end gap-3">
        <n-button @click="editVisible = false">取消</n-button>
        <n-button type="primary" :loading="editLoading" @click="handleUpdate">保存</n-button>
      </div>
    </n-modal>
  </div>
</template>
