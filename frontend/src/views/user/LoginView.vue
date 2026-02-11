<script setup lang="ts">
import { ref } from 'vue'
import { RouterLink, useRoute, useRouter } from 'vue-router'
import type { FormInst, FormRules } from 'naive-ui'
import { NButton, NCard, NCheckbox, NForm, NFormItem, NInput, useMessage } from 'naive-ui'
import { postUserLogin } from '@/client'
import { useUserInfoStore } from '@/stores/userInfo'
import { useToken } from '@/composables/useStorage'
import { storeToRefs } from 'pinia'

const message = useMessage()
const route = useRoute()
const router = useRouter()
const userInfoStore = useUserInfoStore()
const { userInfo } = storeToRefs(userInfoStore)
const { setTokenValue } = useToken()

const formRef = ref<FormInst | null>(null)
const model = ref({
  account: '',
  password: '',
  remember: true,
})

const rules: FormRules = {
  account: {
    required: true,
    message: '请输入账号/邮箱',
    trigger: ['input', 'blur'],
  },
  password: {
    required: true,
    message: '请输入密码',
    trigger: ['input', 'blur'],
  },
}

const handleSubmit = () => {
  formRef.value?.validate(async (errors) => {
    if (!errors) {
      const response = await postUserLogin({
        body: {
          userAccount: model.value.account,
          userPassword: model.value.password,
          remember: model.value.remember,
        } as any
      })

      if (response.data?.code !== 0) {
        message.warning(response.data?.message || '登录失败')
        return
      }

      if (response.data?.data) {
        // 保存 token
        const token = response.data.data.token as string
        if (token) {
          setTokenValue(token)
        }

        // 保存用户信息
        userInfo.value = {
          id: response.data.data.id as number,
          userAccount: response.data.data.userAccount as string,
          userName: response.data.data.userName as string,
          role: response.data.data.userRole as string,
        }
        message.success('登录成功！')

        // 获取 redirect 参数，如果有则跳转到该页面，否则跳转到首页
        const redirect = route.query.redirect as string
        if (redirect) {
          router.push(redirect)
        } else {
          router.push('/')
        }
      } else {
        message.error('登录失败：未获取到用户信息')
      }
    }
  })
}
</script>

<template>
  <div class="flex min-h-[50vh] items-center justify-center">
    <n-card class="w-full max-w-md" title="登录" bordered>
      <n-form ref="formRef" :model="model" :rules="rules" label-width="80">
        <n-form-item label="账号" path="account">
          <n-input v-model:value="model.account" placeholder="用户名或邮箱" />
        </n-form-item>
        <n-form-item label="密码" path="password">
          <n-input v-model:value="model.password" type="password" show-password-on="click" placeholder="请输入密码" />
        </n-form-item>
        <n-form-item>
          <n-checkbox v-model:checked="model.remember">记住我</n-checkbox>
        </n-form-item>
        <n-form-item>
          <n-button type="primary" block @click="handleSubmit">登录</n-button>
        </n-form-item>
      </n-form>

      <div class="flex items-center justify-between text-sm text-gray-500">
        <span>还没有账号？</span>
        <RouterLink to="/user/register" class="text-blue-600 hover:text-blue-700">去注册</RouterLink>
      </div>
    </n-card>
  </div>
</template>
