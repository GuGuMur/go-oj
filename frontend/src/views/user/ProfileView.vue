<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { NButton, NCard, NForm, NFormItem, NInput, NSkeleton, useMessage } from 'naive-ui'
import { getUserGetLogin, postUserUpdateMy } from '@/client'
import { useClipboard } from '@vueuse/core'

const message = useMessage()
const loading = ref(false)
const saving = ref(false)

const profile = ref({
	userName: '',
	userAvatar: '',
	userProfile: '',
	userAccount: '',
	token: '',
})

const { copy, copied } = useClipboard()

const fetchProfile = async () => {
	loading.value = true
	try {
		const res = await getUserGetLogin()
		if (res.data?.code !== 0 || !res.data?.data) {
			message.warning(res.data?.message || '获取用户信息失败')
			return
		}
		const data = res.data.data
		profile.value = {
			userName: data.userName || '',
			userAvatar: data.userAvatar || '',
			userProfile: data.userProfile || '',
			userAccount: data.userAccount || '',
			token: data.token || '',
		}
	} catch (error) {
		message.error('获取用户信息失败')
	} finally {
		loading.value = false
	}
}

const handleSave = async () => {
	saving.value = true
	try {
		const res = await postUserUpdateMy({
			body: {
				userName: profile.value.userName,
				userAvatar: profile.value.userAvatar,
				userProfile: profile.value.userProfile,
			},
		})
		if (res.data?.code !== 0) {
			message.warning(res.data?.message || '更新失败')
			return
		}
		message.success('更新成功')
	} catch (error) {
		message.error('更新失败')
	} finally {
		saving.value = false
	}
}

const handleCopyToken = async () => {
	if (!profile.value.token) return
	await copy(profile.value.token)
	if (copied.value) {
		message.success('Token 已复制')
	}
}

onMounted(fetchProfile)
</script>

<template>
	<div class="flex flex-col gap-6">
		<n-card bordered>
			<div class="text-xl font-semibold text-gray-900">个人中心</div>
			<div class="mt-2 text-sm text-gray-600">管理你的个人信息与显示资料。</div>
		</n-card>

		<n-card bordered :loading="loading">
			<template v-if="loading">
				<n-skeleton text :repeat="4" />
			</template>
			<template v-else>
				<n-form label-width="90">
					<n-form-item label="账号">
						<n-input :value="profile.userAccount" disabled />
					</n-form-item>
					<n-form-item label="昵称">
						<n-input v-model:value="profile.userName" placeholder="请输入昵称" />
					</n-form-item>
					<n-form-item label="头像链接">
						<n-input v-model:value="profile.userAvatar" placeholder="https://" />
					</n-form-item>
					<n-form-item label="简介">
						<n-input v-model:value="profile.userProfile" type="textarea" :rows="3" placeholder="介绍一下自己" />
					</n-form-item>
					<n-form-item label="Token">
						<div class="flex w-full items-center gap-2">
							<n-input :value="profile.token" disabled />
							<n-button secondary @click="handleCopyToken">复制</n-button>
						</div>
					</n-form-item>
					<n-form-item>
						<n-button type="primary" :loading="saving" @click="handleSave">保存</n-button>
					</n-form-item>
				</n-form>
			</template>
		</n-card>
	</div>
</template>
