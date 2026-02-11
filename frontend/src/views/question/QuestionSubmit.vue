<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
	NAlert,
	NButton,
	NCard,
	NDivider,
	NForm,
	NFormItem,
	NSelect,
	NSkeleton,
	useMessage,
} from 'naive-ui'
import MonacoEditor from 'monaco-editor-vue3'
import { getQuestionGetVo, postQuestionSubmitDo, type HandlersQuestionVo } from '@/client'
import { useLocalStorage, useWindowSize } from '@vueuse/core'

const route = useRoute()
const router = useRouter()
const message = useMessage()

const questionId = computed(() => Number(route.params.id))
const loading = ref(false)
const submitting = ref(false)
const question = ref<HandlersQuestionVo | null>(null)

const language = ref('go')
const languageOptions = [
	{ label: 'Go', value: 'go' },
	{ label: 'Java', value: 'java' },
	{ label: 'C++', value: 'cpp' },
	{ label: 'JavaScript', value: 'javascript' },
	{ label: 'Python', value: 'python' },
]

const drafts = useLocalStorage<Record<string, string>>('oj-question-code-drafts', {})
const draftKey = computed(() => `question-${questionId.value}-lang-${language.value}`)
const code = computed({
	get: () => drafts.value[draftKey.value] || '',
	set: (value: string) => {
		drafts.value = {
			...drafts.value,
			[draftKey.value]: value,
		}
	},
})

const { height } = useWindowSize()
const editorHeight = computed(() => Math.max(360, height.value - 420))

const editorOptions = {
	fontSize: 14,
	minimap: { enabled: false },
	scrollBeyondLastLine: false,
	automaticLayout: true,
}

const fetchDetail = async () => {
	if (!questionId.value) return
	loading.value = true
	try {
		const res = await getQuestionGetVo({ query: { id: questionId.value } })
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

const handleSubmit = async () => {
	if (!questionId.value) return
	if (!code.value.trim()) {
		message.warning('请先填写代码')
		return
	}
	submitting.value = true
	try {
		const res = await postQuestionSubmitDo({
			body: {
				questionId: questionId.value,
				language: language.value,
				code: code.value,
			},
		})
		if (res.data?.code !== 0) {
			message.warning(res.data?.message || '提交失败')
			return
		}
		message.success('提交成功')
		router.push({ name: 'question-submission-list' })
	} catch (error) {
		message.error('提交失败')
	} finally {
		submitting.value = false
	}
}

onMounted(fetchDetail)
</script>

<template>
	<div class="flex flex-col gap-6">
		<n-card bordered>
			<template v-if="loading">
				<n-skeleton text :repeat="3" />
			</template>
			<template v-else>
				<div class="text-xl font-semibold text-gray-900">{{ question?.title || '题目提交' }}</div>
				<div class="mt-2 text-sm text-gray-600 line-clamp-2">{{ question?.content || '暂无描述' }}</div>
			</template>
		</n-card>

		<n-card bordered>
			<n-form label-width="80">
				<n-form-item label="语言">
					<n-select v-model:value="language" :options="languageOptions" />
				</n-form-item>
			</n-form>

			<n-divider />

			<div class="rounded-md border border-gray-200 overflow-hidden">
				<MonacoEditor
					v-model:value="code"
					:language="language"
					theme="vs-dark"
					  :height="`${editorHeight}px`"
					:options="editorOptions"
				/>
			</div>

			<n-alert class="mt-4" type="info" :show-icon="true">
				草稿已自动保存在浏览器本地，切换语言也不会丢失。
			</n-alert>

			<div class="mt-4 flex gap-3">
				<n-button type="primary" :loading="submitting" @click="handleSubmit">提交代码</n-button>
				<n-button secondary @click="router.push({ name: 'question-detail', params: { id: questionId } })">
					返回题目
				</n-button>
			</div>
		</n-card>
	</div>
</template>
