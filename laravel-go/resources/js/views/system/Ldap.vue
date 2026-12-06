<template>
  <div class="page-card" style="max-width: 760px">
    <el-alert
      type="info"
      :closable="false"
      show-icon
      title="LDAP 开启后，LDAP 用户只能通过 LDAP 密码登录；本地系统用户仍使用本地密码。"
      style="margin-bottom: 18px"
    />
    <el-form :model="form" label-width="150px">
      <el-form-item label="启用 LDAP">
        <el-switch v-model="form.enable" />
      </el-form-item>
      <el-form-item label="LDAP 地址">
        <el-input v-model="form.url" placeholder="ldap://127.0.0.1:389" />
      </el-form-item>
      <el-form-item label="Bind DN">
        <el-input v-model="form.bind_dn" placeholder="cn=admin,dc=example,dc=org" />
      </el-form-item>
      <el-form-item label="Bind 密码">
        <el-input v-model="form.bind_password" type="password" show-password />
      </el-form-item>
      <el-form-item label="Base DN">
        <el-input v-model="form.base_dn" placeholder="dc=example,dc=org" />
      </el-form-item>
      <el-form-item label="过滤规则">
        <el-input v-model="form.filter_rule" placeholder="(uid=%s)" />
        <div class="muted" style="font-size: 12px">使用 %s 占位登录名，例如 (uid=%s) 或 (mail=%s)</div>
      </el-form-item>
      <el-form-item label="邮箱属性">
        <el-input v-model="form.ldap_email_attribute" placeholder="mail" />
        <div class="muted" style="font-size: 12px">首次登录自动建用户时，用该属性作为邮箱；为空则使用 用户名@example.ldap</div>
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

const saving = ref(false)
const form = reactive({
  enable: false,
  url: '',
  bind_dn: '',
  bind_password: '',
  base_dn: '',
  filter_rule: '(uid=%s)',
  ldap_email_attribute: 'mail',
})

onMounted(async () => {
  const data = await systemApi.ldap()
  Object.assign(form, {
    enable: data.enable === '1',
    url: data.url || '',
    bind_dn: data.bind_dn || '',
    bind_password: data.bind_password || '',
    base_dn: data.base_dn || '',
    filter_rule: data.filter_rule || '(uid=%s)',
    ldap_email_attribute: data.ldap_email_attribute || 'mail',
  })
})

async function save() {
  saving.value = true
  try {
    await systemApi.updateLdap({
      enable: form.enable ? '1' : '0',
      url: form.url,
      bind_dn: form.bind_dn,
      bind_password: form.bind_password,
      base_dn: form.base_dn,
      filter_rule: form.filter_rule,
      ldap_email_attribute: form.ldap_email_attribute,
    })
    ElMessage.success('保存成功')
  } finally {
    saving.value = false
  }
}
</script>
