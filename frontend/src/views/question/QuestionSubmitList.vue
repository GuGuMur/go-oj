<script setup lang="ts">
import { computed, onMounted, ref, h } from 'vue'
import { useRouter } from 'vue-router'
import {
	NButton,
	NCard,
	NDataTable,
	NForm,
	NFormItem,
	NInputNumber,
	NPagination,
	NTag,
	useMessage,
} from 'naive-ui'
import { postQuestionSubmitListPage, type HandlersQuestionSubmitVo } from '@/client'
import { useDebounceFn, useTimeAgo } from '@vueuse/core'

const router = useRouter()
const message = useMessage()

const loading = ref(false)
const page = ref(1)
const pageSize = ref(10)
const total = ref(0)
const questionId = ref<number | null>(null)

const data = ref<HandlersQuestionSubmitVo[]>([])

const statusMap: Record<number, { label: string; type: 'default' | 'success' | 'warning' | 'error' }> = {
	0: { label: '等待中', type: 'default' },
	1: { label: '判题中', type: 'warning' },
	2: { label: '通过', type: 'success' },
	3: { label: '失败', type: 'error' },
  4: { label: '编译错误', type: 'error' },
  5: { label: '运行时错误', type: 'error' }
}

const fetchList = async () => {
	loading.value = true
	try {
		const res = await postQuestionSubmitListPage({
			body: {
				current: page.value,
				pageSize: pageSize.value,
				questionId: questionId.value || undefined,
			},
		})
		if (res.data?.code !== 0) {
			message.warning(res.data?.message || '获取提交记录失败')
			return
		}
		data.value = res.data?.data?.records ?? []
		total.value = res.data?.data?.total ?? 0
	} catch (error) {
		message.error('获取提交记录失败')
	} finally {
		loading.value = false
	}
}

const handleSearch = useDebounceFn(() => {
	page.value = 1
	fetchList()
}, 400)

const columns = computed(() => [
	{
		title: '提交ID',
		key: 'id',
		width: 90,
	},
	{
		title: '题目ID',
		key: 'questionId',
		width: 100,
		render: (row: HandlersQuestionSubmitVo) =>
			h(
				NButton,
				{
					quaternary: true,
					type: 'primary',
					onClick: () =>
						row.questionId && router.push({ name: 'question-detail', params: { id: row.questionId } }),
				},
				{ default: () => row.questionId }
			),
	},
	{
		title: '语言',
		key: 'language',
		width: 120,
	},
	{
		title: '状态',
		key: 'status',
		width: 120,
		render: (row: HandlersQuestionSubmitVo) => {
			const status = statusMap[row.status ?? 0] || { label: '未知', type: 'default' }
			return h(NTag, { size: 'small', type: status.type }, { default: () => status.label })
		},
	},
	{
		title: '提交时间',
		key: 'createTime',
		render: (row: HandlersQuestionSubmitVo) => (row.createTime ? useTimeAgo(row.createTime).value : '-'),
	},
])

onMounted(fetchList)
</script>

<template>
	<div class="flex flex-col gap-6">
		<n-card bordered>
			<n-form inline label-width="80">
				<n-form-item label="题目ID">
					<n-input-number v-model:value="questionId" :min="1" placeholder="筛选题目" @update:value="handleSearch" />
				</n-form-item>
				<n-form-item>
					<n-button type="primary" @click="fetchList">查询</n-button>
				</n-form-item>
			</n-form>
		</n-card>

		<n-card bordered>
			<n-data-table :columns="columns" :data="data" :loading="loading" />
			<div class="mt-4 flex justify-end">
				<n-pagination
					v-model:page="page"
					v-model:page-size="pageSize"
					:item-count="total"
					show-size-picker
					:page-sizes="[10, 20, 50]"
					@update:page="fetchList"
					@update:page-size="fetchList"
				/>
			</div>
		</n-card>
	</div>
</template>
