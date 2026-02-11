<script setup lang="ts">
import { computed, onMounted, ref, h } from 'vue'
import { NButton, NCard, NDataTable, NForm, NFormItem, NInput, NPagination, NSelect, NTag, useMessage } from 'naive-ui'
import { postUserListPage, type ModelsUser } from '@/client'
import { useDebounceFn, useTimeAgo } from '@vueuse/core'

const message = useMessage()
const loading = ref(false)
const page = ref(1)
const pageSize = ref(10)
const total = ref(0)
const keyword = ref('')
const role = ref<string | null>(null)

const data = ref<ModelsUser[]>([])

const fetchList = async () => {
	loading.value = true
	try {
		const res = await postUserListPage({
			body: {
				current: page.value,
				pageSize: pageSize.value,
				userName: keyword.value || undefined,
				userAccount: keyword.value || undefined,
				userRole: role.value || undefined,
			},
		})
		if (res.data?.code !== 0) {
			message.warning(res.data?.message || '获取用户失败')
			return
		}
		data.value = res.data?.data?.records ?? []
		total.value = res.data?.data?.total ?? 0
	} catch (error) {
		message.error('获取用户失败')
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
		title: 'ID',
		key: 'id',
		width: 80,
	},
	{
		title: '账号',
		key: 'userAccount',
	},
	{
		title: '昵称',
		key: 'userName',
	},
	{
		title: '角色',
		key: 'userRole',
		render: (row: ModelsUser) => {
			const type = row.userRole === 'admin' ? 'error' : 'info'
			return h(
				NTag,
				{ type, size: 'small' },
				{ default: () => row.userRole || 'unknown' }
			)
		},
	},
	{
		title: '创建时间',
		key: 'createTime',
		render: (row: ModelsUser) => (row.createTime ? useTimeAgo(row.createTime).value : '-'),
	},
])

onMounted(fetchList)
</script>

<template>
	<div class="flex flex-col gap-6">
		<n-card bordered>
			<n-form inline label-width="80">
				<n-form-item label="关键词">
					<n-input v-model:value="keyword" placeholder="账号/昵称" @input="handleSearch" />
				</n-form-item>
				<n-form-item label="角色">
					<n-select
						v-model:value="role"
						clearable
						placeholder="全部"
						:options="[
							{ label: '管理员', value: 'admin' },
							{ label: '用户', value: 'user' },
						]"
						@update:value="handleSearch"
					/>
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
