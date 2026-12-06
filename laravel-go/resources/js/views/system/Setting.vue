<template>
  <div class="page-card" style="max-width: 640px">
    <el-form :model="form" label-width="100px">
      <el-form-item label="系统标题">
        <el-input v-model="form.title" />
      </el-form-item>
      <el-form-item label="Logo 地址">
        <el-input v-model="form.logo" placeholder="https://..." />
      </el-form-item>
      <el-form-item label="预览">
        <div class="preview">
          <img v-if="form.logo" :src="form.logo" alt="logo" />
          <span>{{ form.title || 'gocron' }}</span>
        </div>
      </el-form-item>
      <el-form-item>
        <el-button type="primary" :loading="saving" @click="save">保存</el-button>
      </el-form-item>
    </el-form>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { systemApi } from '@/api'
import { useAppStore } from '@/stores/app'

const app = useAppStore()
const saving = ref(false)
const form = reactive({ title: '', logo: '' })

onMounted(async () => {
  const settings = await systemApi.setting()
  form.title = settings.title || ''
  form.logo = settings.logo || ''
})

async function save() {
  saving.value = true
  try {
    await systemApi.updateSetting(form)
    ElMessage.success('保存成功')
    await app.loadSettings()
  } finally {
    saving.value = false
  }
}
</script>

<style scoped>
.preview {
  display: flex;
  align-items: center;
  gap: 10px;
}

.preview img {
  width: 40px;
  height: 40px;
  border-radius: 20px;
}
</style>
