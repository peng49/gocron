<template>
  <div class="page-card">
    <el-page-header @back="$router.push('/task/index')" :content="id ? '编辑任务' : '新建任务'" />

    <el-form :model="form" label-width="120px" style="max-width: 860px; margin-top: 18px">
      <el-form-item label="任务名称" required>
        <el-input v-model="form.name" maxlength="32" />
      </el-form-item>
      <el-form-item label="任务类型" required>
        <el-radio-group v-model="form.level">
          <el-radio :value="1">主任务</el-radio>
          <el-radio :value="2">依赖任务</el-radio>
        </el-radio-group>
      </el-form-item>
      <el-form-item label="项目">
        <el-select v-model="form.project_id" clearable placeholder="不关联项目" style="width: 100%">
          <el-option v-for="p in projects" :key="p.id" :label="p.name" :value="p.id" />
        </el-select>
      </el-form-item>
      <el-form-item label="Crontab" v-if="form.level === 1" required>
        <el-input v-model="form.spec" placeholder="例如 */5 * * * *" />
        <div class="muted" style="font-size: 12px">分 时 日 月 周，例如 <code>0 */2 * * *</code></div>
      </el-form-item>
      <el-form-item label="依赖任务" v-if="form.level === 1">
        <el-input v-model="form.dependency_task_id" placeholder="子任务 ID，多个用逗号分隔" />
      </el-form-item>
      <el-form-item label="依赖关系" v-if="form.level === 1">
        <el-radio-group v-model="form.dependency_status">
          <el-radio :value="1">强依赖（父成功才执行）</el-radio>
          <el-radio :value="2">弱依赖（总是执行）</el-radio>
        </el-radio-group>
      </el-form-item>

      <el-form-item label="执行方式" required>
        <el-radio-group v-model="form.protocol">
          <el-radio :value="1">HTTP</el-radio>
          <el-radio :value="2">SHELL</el-radio>
        </el-radio-group>
      </el-form-item>
      <el-form-item label="命令 / URL" required>
        <el-input v-model="form.command" type="textarea" :rows="3" maxlength="256" />
      </el-form-item>
      <el-form-item label="HTTP 方法" v-if="form.protocol === 1">
        <el-radio-group v-model="form.http_method">
          <el-radio :value="1">GET</el-radio>
          <el-radio :value="2">POST</el-radio>
        </el-radio-group>
      </el-form-item>
      <el-form-item label="执行节点" v-if="form.protocol === 2">
        <el-select v-model="hostIds" multiple clearable placeholder="选择节点（不选则使用项目节点）" style="width: 100%">
          <el-option v-for="h in hosts" :key="h.id" :label="`${h.alias} - ${h.name}:${h.port}`" :value="h.id" />
        </el-select>
      </el-form-item>
      <el-form-item label="超时(秒)">
        <el-input-number v-model="form.timeout" :min="0" :max="86400" />
        <span class="muted" style="margin-left: 8px">0 表示不限制；HTTP 最大 300</span>
      </el-form-item>
      <el-form-item label="允许多实例">
        <el-switch v-model="form.multi" :active-value="1" :inactive-value="0" />
      </el-form-item>
      <el-form-item label="重试次数">
        <el-input-number v-model="form.retry_times" :min="0" :max="10" />
      </el-form-item>
      <el-form-item label="重试间隔">
        <el-input-number v-model="form.retry_interval" :min="0" :max="3600" />
        <span class="muted" style="margin-left: 8px">秒</span>
      </el-form-item>
      <el-form-item label="标签">
        <el-input v-model="form.tag" maxlength="32" />
      </el-form-item>
      <el-form-item label="备注">
        <el-input v-model="form.remark" maxlength="100" />
      </el-form-item>
      <el-form-item>
        <el-button type="primary" :loading="saving" @click="save">保存</el-button>
        <el-button @click="$router.push('/task/index')">取消</el-button>
      </el-form-item>
    </el-form>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { hostApi, projectApi, taskApi } from '@/api'
import type { Host, Project } from '@/api/types'

const route = useRoute()
const router = useRouter()
const id = Number(route.params.id || 0)
const saving = ref(false)
const projects = ref<Project[]>([])
const hosts = ref<Host[]>([])
const hostIds = ref<number[]>([])

const form = reactive({
  id: 0,
  name: '',
  level: 1,
  dependency_task_id: '',
  dependency_status: 1,
  spec: '',
  protocol: 1,
  command: '',
  http_method: 1,
  timeout: 0,
  multi: 0,
  retry_times: 0,
  retry_interval: 0,
  notify_status: 0,
  notify_type: 0,
  notify_receiver_id: '',
  notify_keyword: '',
  project_id: undefined as number | undefined,
  tag: '',
  remark: '',
})

onMounted(async () => {
  const [projectResult, hostResult] = await Promise.all([projectApi.all(), hostApi.all()])
  projects.value = projectResult.projects || []
  hosts.value = hostResult || []

  if (id > 0) {
    const task = await taskApi.detail(id)
    if (task) {
      Object.assign(form, {
        id: task.id,
        name: task.name,
        level: task.level,
        dependency_task_id: task.dependency_task_id,
        dependency_status: task.dependency_status || 1,
        spec: task.spec,
        protocol: task.protocol,
        command: task.command,
        http_method: task.http_method || 1,
        timeout: task.timeout,
        multi: task.multi,
        retry_times: task.retry_times,
        retry_interval: task.retry_interval,
        notify_status: task.notify_status + 1,
        notify_type: task.notify_type + 1,
        notify_receiver_id: task.notify_receiver_id,
        notify_keyword: task.notify_keyword,
        project_id: task.project_id || undefined,
        tag: task.tag,
        remark: task.remark,
      })
      hostIds.value = (task.hosts || []).map((h) => h.id)
    }
  }
})

async function save() {
  if (!form.name || !form.command) {
    ElMessage.warning('任务名称和命令不能为空')
    return
  }
  if (form.level === 1 && !form.spec) {
    ElMessage.warning('请填写 Crontab 表达式')
    return
  }
  saving.value = true
  try {
    await taskApi.store({
      ...form,
      multi: form.multi === 1 ? 1 : 2,
      project_id: form.project_id || 0,
      host_id: hostIds.value.join(','),
    })
    ElMessage.success('保存成功')
    router.push('/task/index')
  } finally {
    saving.value = false
  }
}
</script>
