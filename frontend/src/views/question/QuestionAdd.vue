<script setup lang="ts">
import { computed, ref } from 'vue'
import { useRouter } from 'vue-router'
import {
  NButton,
  NCard,
  NDynamicInput,
  NDynamicTags,
  NForm,
  NFormItem,
  NInput,
  NInputNumber,
  useMessage,
  NSpace
} from 'naive-ui'
import { postQuestionAdd } from '@/client'
import { useLocalStorage } from '@vueuse/core'

const router = useRouter()
const message = useMessage()
const submitting = ref(false)

const createJudgeCase = () => ({ input: '', output: '' })
const createDraft = () => ({
  title: '',
  content: '',
  answer: '',
  tags: [] as string[],
  judgeConfig: {
    timeLimit: 1000,
    memoryLimit: 256,
    stackLimit: 256,
  },
  judgeCase: [createJudgeCase()],
})

const draft = useLocalStorage('oj-question-add-draft', createDraft())

const canSubmit = computed(() => Boolean(draft.value.title && draft.value.content))

const handleSubmit = async () => {
  if (!canSubmit.value) {
    message.warning('请完善题目信息')
    return
  }
  submitting.value = true
  try {
    const res = await postQuestionAdd({
      body: {
        title: draft.value.title,
        content: draft.value.content,
        answer: draft.value.answer,
        tags: draft.value.tags,
        judgeConfig: draft.value.judgeConfig,
        judgeCase: draft.value.judgeCase,
      },
    })
    if (res.data?.code !== 0) {
      message.warning(res.data?.message || '新增失败')
      return
    }
    message.success('新增成功')
    draft.value = createDraft()
    router.push({ name: 'question-list' })
  } catch (error) {
    message.error('新增失败')
  } finally {
    submitting.value = false
  }
}
</script>

<template>
  <div class="flex flex-col gap-6">
    <n-card bordered>
      <div class="text-xl font-semibold text-gray-900">新增题目</div>
      <div class="mt-2 text-sm text-gray-600">创建新的编程题目与判题规则。</div>
    </n-card>

    <n-card bordered>
      <n-form label-width="90">
        <n-form-item label="标题">
          <n-input v-model:value="draft.title" placeholder="请输入题目标题" />
        </n-form-item>
        <n-form-item label="描述">
          <n-input v-model:value="draft.content" type="textarea" :rows="4" placeholder="请输入题目描述" />
        </n-form-item>
        <n-form-item label="答案">
          <n-input v-model:value="draft.answer" type="textarea" :rows="4" placeholder="请输入参考答案" />
        </n-form-item>
        <n-form-item label="标签">
          <n-dynamic-tags v-model:value="draft.tags" />
        </n-form-item>
        <n-form-item label="判题配置" >
          <n-space>
            <n-input-number v-model:value="draft.judgeConfig.timeLimit" :min="100" :step="100" placeholder="时间" class="w-80">
              <template #prefix>
                时间：
              </template>
              <template #suffix>
                ms
              </template>
            </n-input-number>
            <n-input-number v-model:value="draft.judgeConfig.memoryLimit" :min="64" :step="64" placeholder="内存" class="w-80">
              <template #prefix>
                内存：
              </template>
              <template #suffix>
                MB
              </template>
            </n-input-number>
            <n-input-number v-model:value="draft.judgeConfig.stackLimit" :min="64" :step="64" placeholder="栈" class="w-80">
              <template #prefix>
                栈：
              </template>
              <template #suffix>
                MB
              </template>
            </n-input-number>
          </n-space>
        </n-form-item>
        <n-form-item label="判题用例">
          <n-dynamic-input
            v-model:value="draft.judgeCase"
            :on-create="createJudgeCase"
          >
            <template #default="{ value }">
              <div v-if="value" class="flex w-full gap-2">
                <n-input v-model:value="value.input" placeholder="输入" />
                <n-input v-model:value="value.output" placeholder="输出" />
              </div>
            </template>
          </n-dynamic-input>
        </n-form-item>
        <n-form-item>
          <div class="flex gap-3">
            <n-button type="primary" :loading="submitting" :disabled="!canSubmit" @click="handleSubmit">
              提交
            </n-button>
            <n-button secondary @click="router.push({ name: 'question-list' })">返回题库</n-button>
          </div>
        </n-form-item>
      </n-form>
    </n-card>
  </div>
</template>
