<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { NButton, NCard, NGrid, NGridItem, NStatistic, NTag, useMessage } from 'naive-ui'
import { get as getHealth, postQuestionListPageVo, postUserListPage } from '@/client'

const message = useMessage()
const loading = ref(true)
const healthStatus = ref<'checking' | 'ok' | 'error'>('checking')
const stats = ref({
	questions: 0,
	users: 0,
})

const refresh = async () => {
	loading.value = true
	healthStatus.value = 'checking'
	try {
		const [healthRes, questionRes, userRes] = await Promise.all([
			getHealth(),
			postQuestionListPageVo({ body: { current: 1, pageSize: 1 } }),
			postUserListPage({ body: { current: 1, pageSize: 1 } }),
		])

		healthStatus.value = healthRes.data?.code === 0 ? 'ok' : 'error'
		stats.value.questions = questionRes.data?.data?.total ?? 0
		stats.value.users = userRes.data?.data?.total ?? 0
	} catch (error) {
		healthStatus.value = 'error'
		message.error('获取站点信息失败')
	} finally {
		loading.value = false
	}
}

onMounted(refresh)
</script>

<template>
	<div class="flex flex-col gap-6">
		<n-card bordered>
			<div class="flex flex-wrap items-center justify-between gap-4">
				<div>
					<div class="text-lg font-semibold text-gray-900">服务状态</div>
					<div class="mt-2 text-sm text-gray-600">实时查看接口健康状态与数据统计。</div>
				</div>
				<n-button type="primary" secondary :loading="loading" @click="refresh">刷新</n-button>
			</div>
			<div class="mt-4">
				<n-tag v-if="healthStatus === 'checking'" type="warning" size="large">检测中</n-tag>
				<n-tag v-else-if="healthStatus === 'ok'" type="success" size="large">运行正常</n-tag>
				<n-tag v-else type="error" size="large">异常</n-tag>
			</div>
		</n-card>

		<n-grid :cols="1" :x-gap="16" :y-gap="16" responsive="screen" class="!grid md:!grid-cols-2">
			<n-grid-item>
				<n-card bordered>
					<n-statistic label="题目数量" :value="stats.questions" />
				</n-card>
			</n-grid-item>
			<n-grid-item>
				<n-card bordered>
					<n-statistic label="用户数量" :value="stats.users" />
				</n-card>
			</n-grid-item>
		</n-grid>
	</div>
</template>
