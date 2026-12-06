<template>
  <div class="page-card">
    <div class="toolbar">
      <el-input v-model="query.name" placeholder="进程名称" clearable style="width: 180px" @keyup.enter="load" />
      <el-button type="primary" @click="load">查询</el-button>
      <div class="spacer" />
      <el-button type="primary" @click="openCreate">新增进程</el-button>
    </div>

    <el-table v-loading="loading" :data="rows" border>
      <el-table-column prop="id" label="ID" width="70" />
      <el-table-column prop="name" label="进程名称" min-width="140" />
      <el-table-column prop="command" label="命令" min-width="220" show-overflow-tooltip />
      <el-table-column label="Worker" width="120">
        <template #default="{ row }">
          <el-tag>{{ runningWorkers(row) }} / {{ row.workers?.length || 0 }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column label="状态" width="100">
        <template #default="{ row }">
          <el-tag :type="row.status === 1 ? 'success' : 'info'">
            {{ row.status === 1 ? '运行中' : '已停止' }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column label="启用" width="90">
        <template #default="{ row }">
          <el-tag :type="row.enable === 1 ? 'success' : 'info'">
            {{ row.enable === 1 ? '启用' : '禁用' }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column label="操作" width="300" fixed="right">
        <template #default="{ row }">
          <el-button link type="success" @click="start(row)">启动</el-button>
          <el-button link type="warning" @click="stop(row)">停止</el-button>
          <el-button link type="primary" @click="restart(row)">重启</el-button>
          <el-button link type="primary" @click="openEdit(row)">编辑</el-button>
          <el-button link :type="row.enable === 1 ? 'warning' : 'success'" @click="toggle(row)">
            {{ row.enable === 1 ? '禁用' : '启用' }}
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

    <el-dialog v-model="dialog" :title="form.id ? '编辑进程' : '新增进程'" width="560px">
      <el-form :model="form" label-width="100px">
        <el-form-item label="进程名称" required>
          <el-input v-model="form.name" />
        </el-form-item>
        <el-form-item label="启动命令" required>
          <el-input v-model="form.command" type="textarea" :rows="2" />
        </el-form-item>
        <el-form-item label="项目">
          <el-select v-model="form.project_id" clearable placeholder="不关联项目" style="width: 100%">
            <el-option v-for="p in projects" :key="p.id" :label="p.name" :value="p.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="执行节点">
          <el-select v-model="form.hostIds" multiple clearable style="width: 100%">
            <el-option v-for="h in hosts" :key="h.id" :label="`${h.alias} - ${h.name}:${h.port}`" :value="h.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="Worker 数">
          <el-input-number v-model="form.num_proc" :min="1" :max="100" />
        </el-form-item>
        <el-form-item label="日志文件">
          <el-input v-model="form.log_file" placeholder="节点上的日志路径" />
        </el-form-item>
        <el-form-item label="标签">
          <el-input v-model="form.tag" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialog = false">取消</el-button>
        <el-button type="primary" :loading="saving" @click="save">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { hostApi, processApi, projectApi } from '@/api'
import type { Host, Process, Project } from '@/api/types'

const rows = ref<Process[]>([])
const hosts = ref<Host[]>([])
const projects = ref<Project[]>([])
const total = ref(0)
const loading = ref(false)
const saving = ref(false)
const dialog = ref(false)
const query = reactive({ page: 1, page_size: 20, name: '' })
const form = reactive({
  id: 0,
  name: '',
  command: '',
  tag: '',
  project_id: undefined as number | undefined,
  num_proc: 1,
  log_file: '',
  hostIds: [] as number[],
})

function runningWorkers(row: Process) {
  return (row.workers || []).filter((w) => w.state === 1).length
}

async function load() {
  loading.value = true
  try {
    const result = await processApi.list(query)
    rows.value = result.data || []
    total.value = result.total || 0
  } finally {
    loading.value = false
  }
}

function openCreate() {
  Object.assign(form, {
    id: 0,
    name: '',
    command: '',
    tag: '',
    project_id: undefined,
    num_proc: 1,
    log_file: '',
    hostIds: [],
  })
  dialog.value = true
}

function openEdit(row: Process) {
  Object.assign(form, {
    id: row.id,
    name: row.name,
    command: row.command,
    tag: row.tag,
    project_id: row.project_id || undefined,
    num_proc: row.num_proc,
    log_file: row.log_file,
    hostIds: (row.hosts || []).map((h) => h.id),
  })
  dialog.value = true
}

async function save() {
  if (!form.name || !form.command) {
    ElMessage.warning('进程名称和命令不能为空')
    return
  }
  saving.value = true
  try {
    await processApi.store({
      id: form.id,
      name: form.name,
      command: form.command,
      tag: form.tag,
      project_id: form.project_id || 0,
      num_proc: form.num_proc,
      log_file: form.log_file,
      host_ids: form.hostIds.join(','),
    })
    ElMessage.success('保存成功')
    dialog.value = false
    load()
  } finally {
    saving.value = false
  }
}

async function start(row: Process) {
  await processApi.start(row.id)
  ElMessage.success('已发送启动指令，30 秒内会自动拉起 Worker')
  load()
}

async function stop(row: Process) {
  await ElMessageBox.confirm(`确定停止进程「${row.name}」?`, '提示', { type: 'warning' })
  await processApi.stop(row.id)
  ElMessage.success('已停止')
  load()
}

async function restart(row: Process) {
  await processApi.restart(row.id)
  ElMessage.success('已发送重启指令')
  load()
}

async function toggle(row: Process) {
  if (row.enable === 1) {
    await processApi.disable(row.id)
  } else {
    await processApi.enable(row.id)
  }
  load()
}

onMounted(async () => {
  const [hostResult, projectResult] = await Promise.all([hostApi.all(), projectApi.all()])
  hosts.value = hostResult || []
  projects.value = projectResult.projects || []
  load()
})
</script>
