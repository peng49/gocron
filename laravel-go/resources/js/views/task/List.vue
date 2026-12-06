<template>
  <div class="page-card">
    <div class="toolbar">
      <el-input v-model="query.name" placeholder="任务名称" clearable style="width: 180px" @keyup.enter="load" />
      <el-select v-model="query.status" placeholder="状态" clearable style="width: 120px">
        <el-option label="启用" :value="2" />
        <el-option label="禁用" :value="1" />
      </el-select>
      <el-select v-model="query.protocol" placeholder="类型" clearable style="width: 130px">
        <el-option label="HTTP" :value="1" />
        <el-option label="SHELL" :value="2" />
      </el-select>
      <el-button type="primary" @click="load">查询</el-button>
      <div class="spacer" />
      <el-button type="primary" @click="$router.push('/task/create')">新建任务</el-button>
    </div>

    <el-table v-loading="loading" :data="rows" border size="small">
      <el-table-column prop="id" label="ID" width="55" />
      <el-table-column prop="name" label="任务名称" min-width="140" show-overflow-tooltip />
      <el-table-column prop="spec" label="Crontab" min-width="140" show-overflow-tooltip />
      <el-table-column label="状态" width="70">
        <template #default="{ row }">
          <el-tag :type="row.status === 1 ? 'success' : 'info'">
            {{ row.status === 1 ? '启用' : '禁用' }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column label="操作" width="200">
        <template #default="{ row }">
          <el-button link type="primary" @click="run(row)">运行</el-button>
          <el-button link :type="row.status === 1 ? 'warning' : 'success'" @click="toggle(row)">
            {{ row.status === 1 ? '禁用' : '启用' }}
          </el-button>
          <el-button link type="primary" @click="$router.push(`/task/edit/${row.id}`)">编辑</el-button>
          <el-button link type="danger" @click="remove(row)">删除</el-button>
        </template>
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
import { ElMessage, ElMessageBox } from 'element-plus'
import { taskApi } from '@/api'
import type { Task } from '@/api/types'

const rows = ref<Task[]>([])
const total = ref(0)
const loading = ref(false)
const query = reactive({ page: 1, page_size: 20, name: '', status: undefined, protocol: undefined })

async function load() {
  loading.value = true
  try {
    const result = await taskApi.list(query)
    rows.value = result.data || []
    total.value = result.total || 0
  } finally {
    loading.value = false
  }
}

async function run(row: Task) {
  await taskApi.run(row.id)
  ElMessage.success('任务已开始运行，请到任务日志查看结果')
}

async function toggle(row: Task) {
  if (row.status === 1) {
    await taskApi.disable(row.id)
    ElMessage.success('已禁用')
  } else {
    await taskApi.enable(row.id)
    ElMessage.success('已启用')
  }
  load()
}

async function remove(row: Task) {
  await ElMessageBox.confirm(`确定删除任务「${row.name}」?`, '提示', { type: 'warning' })
  await taskApi.remove(row.id)
  ElMessage.success('删除成功')
  load()
}

function formatDate(value: string) {
  if (!value || value.startsWith('0001-')) return '-'
  return value.replace('T', ' ').slice(0, 19)
}

onMounted(load)
</script>
