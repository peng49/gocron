<template>
  <div class="page-card">
    <el-table v-loading="loading" :data="rows" border>
      <el-table-column prop="id" label="ID" width="80" />
      <el-table-column prop="username" label="用户名" min-width="160" />
      <el-table-column prop="ip" label="IP" min-width="160" />
      <el-table-column label="登录时间" min-width="180">
        <template #default="{ row }">{{ formatDate(row.created) }}</template>
      </el-table-column>
    </el-table>
    <el-pagination
      v-model:current-page="query.page"
      v-model:page-size="query.page_size"
      :total="total"
      :page-sizes="[10, 20, 50, 100]"
      layout="total, sizes, prev, pager, next"
      @change="load"
    />
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { systemApi } from '@/api'

const rows = ref<any[]>([])
const total = ref(0)
const loading = ref(false)
const query = reactive({ page: 1, page_size: 20 })

async function load() {
  loading.value = true
  try {
    const result = await systemApi.loginLogs(query)
    rows.value = result.data || []
    total.value = result.total || 0
  } finally {
    loading.value = false
  }
}

function formatDate(value: string) {
  if (!value || value.startsWith('0001-')) return '-'
  return value.replace('T', ' ').slice(0, 19)
}

onMounted(load)
</script>
