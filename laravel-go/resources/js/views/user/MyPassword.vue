<template>
  <div class="page-card" style="max-width: 520px">
    <el-form :model="form" label-width="100px">
      <el-form-item label="原密码" required>
        <el-input v-model="form.old_password" type="password" show-password />
      </el-form-item>
      <el-form-item label="新密码" required>
        <el-input v-model="form.new_password" type="password" show-password />
      </el-form-item>
      <el-form-item label="确认密码" required>
        <el-input v-model="form.confirm_new_password" type="password" show-password />
      </el-form-item>
      <el-form-item>
        <el-button type="primary" :loading="saving" @click="save">保存</el-button>
      </el-form-item>
    </el-form>
  </div>
</template>

<script setup lang="ts">
import { reactive, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { userApi } from '@/api'

const saving = ref(false)
const form = reactive({ old_password: '', new_password: '', confirm_new_password: '' })

async function save() {
  if (!form.old_password || !form.new_password) {
    ElMessage.warning('请填写完整')
    return
  }
  if (form.new_password !== form.confirm_new_password) {
    ElMessage.warning('两次密码不一致')
    return
  }
  saving.value = true
  try {
    await userApi.editMyPassword(form)
    ElMessage.success('修改成功')
    Object.assign(form, { old_password: '', new_password: '', confirm_new_password: '' })
  } finally {
    saving.value = false
  }
}
</script>
