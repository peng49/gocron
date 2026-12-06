<template>
  <div class="page-card">
    <div class="toolbar">
      <el-input v-model="query.name" placeholder="项目名称" clearable style="width: 180px" @keyup.enter="load" />
      <el-button type="primary" @click="load">查询</el-button>
      <div class="spacer" />
      <el-button type="primary" @click="openCreate">新增项目</el-button>
    </div>

    <el-table v-loading="loading" :data="rows" border>
      <el-table-column prop="id" label="ID" width="70" />
      <el-table-column prop="name" label="项目名称" min-width="160" />
      <el-table-column prop="code" label="编码" width="140" />
      <el-table-column label="关联节点" min-width="220">
        <template #default="{ row }">
          <el-tag v-for="h in row.hosts" :key="h.id" style="margin-right: 6px">
            {{ h.alias }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="remark" label="备注" min-width="180" />
      <el-table-column label="操作" width="110" fixed="right">
        <template #default="{ row }">
          <el-button link type="primary" @click="openEdit(row)">编辑</el-button>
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

    <el-dialog v-model="dialog" :title="form.id ? '编辑项目' : '新增项目'" width="520px">
      <el-form :model="form" label-width="90px">
        <el-form-item label="项目名称" required>
          <el-input v-model="form.name" />
        </el-form-item>
        <el-form-item label="编码" required>
          <el-input v-model="form.code" />
        </el-form-item>
        <el-form-item label="关联节点">
          <el-select v-model="form.hostIds" multiple style="width: 100%">
            <el-option v-for="h in hosts" :key="h.id" :label="`${h.alias} - ${h.name}`" :value="h.id" />
          </el-select>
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
import { ElMessage } from 'element-plus'
import { hostApi, projectApi } from '@/api'
import type { Host, Project } from '@/api/types'

const rows = ref<Project[]>([])
const hosts = ref<Host[]>([])
const total = ref(0)
const loading = ref(false)
const saving = ref(false)
const dialog = ref(false)
const query = reactive({ page: 1, page_size: 20, name: '' })
const form = reactive({ id: 0, name: '', code: '', remark: '', hostIds: [] as number[] })

async function load() {
  loading.value = true
  try {
    const result = await projectApi.list(query)
    rows.value = result.projects || []
    total.value = result.total || 0
  } finally {
    loading.value = false
  }
}

function openCreate() {
  Object.assign(form, { id: 0, name: '', code: '', remark: '', hostIds: [] })
  dialog.value = true
}

function openEdit(row: Project) {
  Object.assign(form, {
    id: row.id,
    name: row.name,
    code: row.code,
    remark: row.remark,
    hostIds: (row.hosts || []).map((h) => h.id),
  })
  dialog.value = true
}

async function save() {
  if (!form.name || !form.code) {
    ElMessage.warning('项目名称和编码不能为空')
    return
  }
  saving.value = true
  try {
    await projectApi.store({
      id: form.id,
      name: form.name,
      code: form.code,
      remark: form.remark,
      host_ids: form.hostIds.join(','),
    })
    ElMessage.success('保存成功')
    dialog.value = false
    load()
  } finally {
    saving.value = false
  }
}

onMounted(async () => {
  hosts.value = (await hostApi.all()) || []
  load()
})
</script>
