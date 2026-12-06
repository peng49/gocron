<template>
  <div class="page-card">
    <div class="toolbar">
      <el-input v-model="query.task_id" placeholder="任务 ID" clearable style="width: 130px" />
      <el-select v-model="query.status" placeholder="状态" clearable style="width: 130px">
        <el-option label="失败" :value="1" />
        <el-option label="执行中" :value="2" />
        <el-option label="已完成" :value="3" />
        <el-option label="已取消" :value="4" />
      </el-select>
      <el-button type="primary" @click="load">查询</el-button>
      <div class="spacer" />
      <el-button type="danger" plain @click="clear">清空日志</el-button>
    </div>

    <el-table v-loading="loading" :data="rows" border>
      <el-table-column type="expand">
        <template #default="{ row }">
          <pre class="result">{{ row.result || '(无输出)' }}</pre>
        </template>
      </el-table-column>
      <el-table-column prop="id" label="ID" width="80" />
      <el-table-column prop="task_id" label="任务ID" width="90" />
      <el-table-column prop="name" label="任务名称" min-width="140" />
      <el-table-column label="状态" width="100">
        <template #default="{ row }">
          <el-tag :type="statusType(row.status)">{{ statusText(row.status) }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column label="开始时间" width="180">
        <template #default="{ row }">{{ formatDate(row.start_time) }}</template>
      </el-table-column>
      <el-table-column label="耗时" width="90">
        <template #default="{ row }">{{ row.total_time }}s</template>
      </el-table-column>
      <el-table-column prop="hostname" label="节点" min-width="140" show-overflow-tooltip />
      <el-table-column label="操作" width="100" fixed="right">
        <template #default="{ row }">
          <el-button
            v-if="row.status === 1 && row.protocol === 2"
            link
            type="danger"
            @click="stop(row)"
          >
            停止
          </el-button>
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
import type { TaskLog } from '@/api/types'

const rows = ref<TaskLog[]>([])
const total = ref(0)
const loading = ref(false)
const query = reactive({ page: 1, page_size: 20, task_id: '', status: undefined })

async function load() {
  loading.value = true
  try {
    const result = await taskApi.logs(query)
    rows.value = result.data || []
    total.value = result.total || 0
  } finally {
    loading.value = false
  }
}

async function stop(row: TaskLog) {
  await ElMessageBox.confirm('确定停止该任务?', '提示', { type: 'warning' })
  await taskApi.stopLog(row.id, row.task_id)
  ElMessage.success('已发送停止指令')
}

async function clear() {
  await ElMessageBox.confirm('确定清空当前筛选条件下的日志?', '提示', { type: 'warning' })
  await taskApi.clearLogs({ task_id: query.task_id, status: query.status || '' })
  ElMessage.success('已清空')
  load()
}

function statusText(status: number) {
  return { 0: '失败', 1: '执行中', 2: '已完成', 3: '已取消' }[status] || '未知'
}

function statusType(status: number) {
  return { 0: 'danger', 1: 'warning', 2: 'success', 3: 'info' }[status] || 'info'
}

function formatDate(value: string) {
  if (!value || value.startsWith('0001-')) return '-'
  return value.replace('T', ' ').slice(0, 19)
}

onMounted(load)
</script>

<style scoped>
.result {
  white-space: pre-wrap;
  word-break: break-all;
  background: #0f1720;
  color: #d7e2ec;
  padding: 12px;
  border-radius: 6px;
  max-height: 320px;
  overflow: auto;
}
</style>
