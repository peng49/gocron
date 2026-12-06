<template>
  <div class="page-card">
    <div class="toolbar">
      <el-input v-model="query.name" placeholder="主机名" clearable style="width: 180px" @keyup.enter="load" />
      <el-button type="primary" @click="load">查询</el-button>
      <div class="spacer" />
      <el-button type="primary" @click="openCreate">新增节点</el-button>
    </div>

    <el-table v-loading="loading" :data="rows" border>
      <el-table-column prop="id" label="ID" width="70" />
      <el-table-column prop="name" label="主机名 / IP" min-width="160" />
      <el-table-column prop="alias" label="别名" min-width="120" />
      <el-table-column prop="port" label="端口" width="90" />
      <el-table-column prop="remark" label="备注" min-width="180" />
      <el-table-column label="操作" width="220" fixed="right">
        <template #default="{ row }">
          <el-button link type="success" @click="ping(row)">测试连接</el-button>
          <el-button link type="primary" @click="openEdit(row)">编辑</el-button>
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

    <el-dialog v-model="dialog" :title="form.id ? '编辑节点' : '新增节点'" width="460px">
      <el-form :model="form" label-width="90px">
        <el-form-item label="主机名" required>
          <el-input v-model="form.name" placeholder="IP 或域名" />
        </el-form-item>
        <el-form-item label="别名" required>
          <el-input v-model="form.alias" />
        </el-form-item>
        <el-form-item label="端口" required>
          <el-input-number v-model="form.port" :min="1" :max="65535" />
        </el-form-item>
        <el-form-item label="备注">
          <el-input v-model="form.remark" />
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
import { hostApi } from '@/api'
import type { Host } from '@/api/types'

const rows = ref<Host[]>([])
const total = ref(0)
const loading = ref(false)
const saving = ref(false)
const dialog = ref(false)
const query = reactive({ page: 1, page_size: 20, name: '' })
const form = reactive({ id: 0, name: '', alias: '', port: 5921, remark: '' })

async function load() {
  loading.value = true
  try {
    const result = await hostApi.list(query)
    rows.value = result.data || []
    total.value = result.total || 0
  } finally {
    loading.value = false
  }
}

function openCreate() {
  Object.assign(form, { id: 0, name: '', alias: '', port: 5921, remark: '' })
  dialog.value = true
}

function openEdit(row: Host) {
  Object.assign(form, row)
  dialog.value = true
}

async function save() {
  if (!form.name || !form.alias) {
    ElMessage.warning('主机名和别名不能为空')
    return
  }
  saving.value = true
  try {
    await hostApi.store(form)
    ElMessage.success('保存成功')
    dialog.value = false
    load()
  } finally {
    saving.value = false
  }
}

async function ping(row: Host) {
  await hostApi.ping(row.id)
  ElMessage.success('连接成功')
}

async function remove(row: Host) {
  await ElMessageBox.confirm(`确定删除节点「${row.alias}」?`, '提示', { type: 'warning' })
  await hostApi.remove(row.id)
  ElMessage.success('删除成功')
  load()
}

onMounted(load)
</script>
