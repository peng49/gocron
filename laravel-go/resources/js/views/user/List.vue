<template>
  <div class="page-card">
    <div class="toolbar">
      <div class="spacer" />
      <el-button type="primary" @click="openCreate">新增用户</el-button>
    </div>

    <el-table v-loading="loading" :data="rows" border>
      <el-table-column prop="id" label="ID" width="70" />
      <el-table-column prop="name" label="用户名" min-width="140" />
      <el-table-column prop="email" label="邮箱" min-width="200" />
      <el-table-column label="角色" width="100">
        <template #default="{ row }">
          <el-tag :type="row.is_admin === 1 ? 'danger' : 'info'">
            {{ row.is_admin === 1 ? '管理员' : '普通用户' }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column label="状态" width="90">
        <template #default="{ row }">
          <el-tag :type="row.status === 1 ? 'success' : 'info'">
            {{ row.status === 1 ? '正常' : '禁用' }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column label="操作" width="300" fixed="right">
        <template #default="{ row }">
          <el-button link type="primary" @click="openEdit(row)">编辑</el-button>
          <el-button link type="warning" @click="resetPassword(row)">重置密码</el-button>
          <el-button link :type="row.status === 1 ? 'warning' : 'success'" @click="toggle(row)">
            {{ row.status === 1 ? '禁用' : '启用' }}
          </el-button>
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

    <el-dialog v-model="dialog" :title="form.id ? '编辑用户' : '新增用户'" width="480px">
      <el-form :model="form" label-width="90px">
        <el-form-item label="用户名" required>
          <el-input v-model="form.name" />
        </el-form-item>
        <el-form-item label="邮箱" required>
          <el-input v-model="form.email" />
        </el-form-item>
        <template v-if="!form.id">
          <el-form-item label="密码" required>
            <el-input v-model="form.password" type="password" show-password />
          </el-form-item>
          <el-form-item label="确认密码" required>
            <el-input v-model="form.confirm_password" type="password" show-password />
          </el-form-item>
        </template>
        <el-form-item label="管理员">
          <el-switch v-model="form.is_admin" :active-value="1" :inactive-value="0" />
        </el-form-item>
        <el-form-item label="状态">
          <el-switch v-model="form.status" :active-value="1" :inactive-value="0" />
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
import { userApi } from '@/api'
import type { User } from '@/api/types'

const rows = ref<User[]>([])
const total = ref(0)
const loading = ref(false)
const saving = ref(false)
const dialog = ref(false)
const query = reactive({ page: 1, page_size: 20 })
const form = reactive({
  id: 0,
  name: '',
  email: '',
  password: '',
  confirm_password: '',
  is_admin: 0,
  status: 1,
})

async function load() {
  loading.value = true
  try {
    const result = await userApi.list(query)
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
    email: '',
    password: '',
    confirm_password: '',
    is_admin: 0,
    status: 1,
  })
  dialog.value = true
}

function openEdit(row: User) {
  Object.assign(form, {
    id: row.id,
    name: row.name,
    email: row.email,
    password: '',
    confirm_password: '',
    is_admin: row.is_admin,
    status: row.status,
  })
  dialog.value = true
}

async function save() {
  if (!form.name || !form.email) {
    ElMessage.warning('用户名和邮箱不能为空')
    return
  }
  saving.value = true
  try {
    await userApi.store(form)
    ElMessage.success('保存成功')
    dialog.value = false
    load()
  } finally {
    saving.value = false
  }
}

async function toggle(row: User) {
  if (row.status === 1) {
    await userApi.disable(row.id)
  } else {
    await userApi.enable(row.id)
  }
  load()
}

async function remove(row: User) {
  await ElMessageBox.confirm(`确定删除用户「${row.name}」?`, '提示', { type: 'warning' })
  await userApi.remove(row.id)
  ElMessage.success('删除成功')
  load()
}

async function resetPassword(row: User) {
  const result = await ElMessageBox.prompt('请输入新密码', `重置 ${row.name} 的密码`, {
    inputType: 'password',
    inputPattern: /.{6,}/,
    inputErrorMessage: '密码至少 6 位',
  })
  await userApi.editPassword(row.id, {
    new_password: result.value,
    confirm_new_password: result.value,
  })
  ElMessage.success('密码已重置')
}

onMounted(load)
</script>
