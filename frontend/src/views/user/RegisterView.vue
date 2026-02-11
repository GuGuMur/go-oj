<script setup lang="ts">
import { computed, ref } from 'vue'
import { RouterLink, useRouter } from 'vue-router'
import type { FormInst, FormRules } from 'naive-ui'
import { NButton, NCard, NForm, NFormItem, NInput, useMessage } from 'naive-ui'
import { postUserRegister } from '@/client'

const message = useMessage()
const router = useRouter()

const formRef = ref<FormInst | null>(null)
const model = ref({
  account: '',
  password: '',
  confirmPassword: '',
})

const rules: FormRules = {
  account: {
    required: true,
    message: '请输入账号',
    trigger: ['input', 'blur'],
  },
  // email: [
  //   {
  //     required: true,
  //     message: '请输入邮箱',
  //     trigger: ['input', 'blur'],
  //   },
  //   {
  //     pattern: /^[^\s@]+@[^\s@]+\.[^\s@]+$/,
  //     message: '请输入有效的邮箱格式',
  //     trigger: ['input', 'blur'],
  //   },
  // ],
  password: {
    required: true,
    message: '请输入密码',
    trigger: ['input', 'blur'],
  },
  confirmPassword: {
    required: true,
    validator: (_rule, value) => value === model.value.password,
    message: '两次输入的密码不一致',
    trigger: ['input', 'blur'],
  },
}

const canSubmit = computed(() =>
  Boolean(model.value.account && model.value.password && model.value.confirmPassword)
)

const handleSubmit = () => {
  formRef.value?.validate(async (errors) => {
    if (!errors) {
      const res = await postUserRegister({
        body: {
          userAccount: model.value.account,
          userPassword: model.value.password,
          checkPassword: model.value.confirmPassword,
        },
      })
      if (res.data?.code !== 0) {
        message.warning(res.data?.message || '注册失败')
        return
      }
      message.success('注册成功，请登录')
      router.push({ name: 'login' })
    }
  })
}
</script>

<template>
  <div class="flex min-h-[50vh] items-center justify-center">
    <n-card class="w-full max-w-md" title="注册" bordered>
      <n-form ref="formRef" :model="model" :rules="rules" label-width="80">
        <n-form-item label="账号" path="account">
          <n-input v-model:value="model.account" placeholder="请输入账号" />
        </n-form-item>
        <!-- <n-form-item label="邮箱" path="email">
          <n-input v-model:value="model.email" placeholder="name@example.com" />
        </n-form-item> -->
        <n-form-item label="密码" path="password">
          <n-input
            v-model:value="model.password"
            type="password"
            show-password-on="click"
            placeholder="请输入密码"
          />
        </n-form-item>
        <n-form-item label="确认" path="confirmPassword">
          <n-input
            v-model:value="model.confirmPassword"
            type="password"
            show-password-on="click"
            placeholder="请再次输入密码"
          />
        </n-form-item>
        <n-form-item>
          <n-button type="primary" block :disabled="!canSubmit" @click="handleSubmit">注册</n-button>
        </n-form-item>
      </n-form>

      <div class="flex items-center justify-between text-sm text-gray-500">
        <span>已有账号？</span>
        <RouterLink to="/user/login" class="text-blue-600 hover:text-blue-700">去登录</RouterLink>
      </div>
    </n-card>
  </div>
</template>
