<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import {
  NButton,
  NCard,
  NDataTable,
  NForm,
  NFormItem,
  NInput,
  NPagination,
  NTag,
  useMessage,
} from 'naive-ui'
import { postQuestionListPageVo, type HandlersQuestionVo } from '@/client'
import { useDebounceFn, useLocalStorage, useTimeAgo } from '@vueuse/core'
import { h } from 'vue'

const router = useRouter()
const message = useMessage()

const loading = ref(false)
const page = ref(1)
const pageSize = useLocalStorage('oj-question-page-size', 10)
const total = ref(0)
const searchText = ref('')

const data = ref<HandlersQuestionVo[]>([])

const fetchList = async () => {
  loading.value = true
  try {
    const res = await postQuestionListPageVo({
      body: {
        current: page.value,
        pageSize: pageSize.value,
        searchText: searchText.value || undefined,
      },
    })
    if (res.data?.code !== 0) {
      message.warning(res.data?.message || '获取题目失败')
      return
    }
    data.value = res.data?.data?.records ?? []
    total.value = res.data?.data?.total ?? 0
  } catch (error) {
    message.error('获取题目失败')
  } finally {
    loading.value = false
  }
}

const handleSearch = useDebounceFn(() => {
  page.value = 1
  fetchList()
}, 400)

const goToDetail = (row: HandlersQuestionVo) => {
  if (!row.id) return
  router.push({ name: 'question-detail', params: { id: row.id } })
}

const columns = computed(() => [
  {
    title: '题目',
    key: 'title',
    render: (row: HandlersQuestionVo) =>
      h(
        'div',
        {
          class: 'flex flex-col cursor-pointer',
          onClick: () => goToDetail(row),
        },
        [
          h('div', { class: 'font-medium text-gray-900' }, row.title || '未命名题目'),
          h('div', { class: 'text-xs text-gray-500 line-clamp-1' }, row.content || '暂无描述'),
        ]
      ),
  },
  {
    title: '标签',
    key: 'tags',
    render: (row: HandlersQuestionVo) =>
      h(
        'div',
        { class: 'flex flex-wrap gap-1' },
        (row.tags || []).map((tag) =>
          h(NTag, { size: 'small', type: 'info' }, { default: () => tag })
        )
      ),
  },
  {
    title: '提交',
    key: 'submitNum',
    width: 100,
  },
  {
    title: '通过',
    key: 'acceptedNum',
    width: 100,
  },
  {
    title: '更新时间',
    key: 'createTime',
    width: 140,
    render: (row: HandlersQuestionVo) => (row.createTime ? useTimeAgo(row.createTime).value : '-'),
  },
])

onMounted(fetchList)
</script>

<template>
  <div class="flex flex-col gap-6">
    <n-card bordered>
      <n-form inline label-width="80">
        <n-form-item label="搜索">
          <n-input v-model:value="searchText" placeholder="题目关键词" @input="handleSearch" />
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
