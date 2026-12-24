<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { api, type AccessControlConfig, type Account } from '../api'
import { insurerCatalog, loadInsurers } from '../stores/admin'
import { downloadCsv } from '../utils/csv'

const accounts = ref<Account[]>([])
const access = ref<AccessControlConfig>({ menus: [], roles: [] })
const loading = ref(false)
const saving = ref(false)
const message = ref('')
const error = ref('')
const editingUsername = ref('')
const accountDialogVisible = ref(false)
const form = ref({ username: '', displayName: '', role: 'reviewer', insurer: '', password: '', active: true })
const accountKeyword = ref('')
const accountRole = ref('全部角色')
const accountStatus = ref('全部状态')
const filteredAccounts = computed(() => accounts.value.filter(account => {
  if (accountRole.value !== '全部角色' && account.role !== accountRole.value) return false
  if (accountStatus.value === '启用' && !account.active) return false
  if (accountStatus.value === '停用' && account.active) return false
  const query = accountKeyword.value.trim()
  return !query || `${account.username}${account.displayName}${account.insurer || ''}`.includes(query)
}))

const roles = [
  { key: 'admin', label: '协会管理员' },
  { key: 'reviewer', label: '协会审核员' },
  { key: 'dispatcher', label: '协会调度员' },
  { key: 'insurer', label: '保险公司经办人' },
]

function exportAccounts() {
  const header = ['账号', '显示名称', '角色', '保险公司', '状态', '创建时间', '更新时间']
  const rows = filteredAccounts.value.map(account => [account.username, account.displayName, roles.find(item => item.key === account.role)?.label || account.role, account.insurer || '协会', account.active ? '启用' : '停用', account.createdAt, account.updatedAt])
  downloadCsv(`后台账号-${new Date().toISOString().slice(0, 10)}.csv`, header, rows)
}

function clearNotice() {
  message.value = ''
  error.value = ''
}

async function load() {
  loading.value = true
  clearNotice()
  try {
    const [accountResult, accessResult] = await Promise.all([
      api.get<Account[]>('/accounts'),
      api.get<AccessControlConfig>('/access-control'),
    ])
    accounts.value = accountResult.data
    access.value = accessResult.data
  } catch (reason: any) {
    error.value = reason?.response?.data?.error || '账号与权限加载失败'
  } finally {
    loading.value = false
  }
}

function startCreate() {
  editingUsername.value = ''
  form.value = { username: '', displayName: '', role: 'reviewer', insurer: '', password: '', active: true }
  clearNotice()
  accountDialogVisible.value = true
}

function startEdit(account: Account) {
  editingUsername.value = account.username
  form.value = { username: account.username, displayName: account.displayName, role: account.role, insurer: account.insurer || '', password: '', active: account.active }
  clearNotice()
  accountDialogVisible.value = true
}

function closeAccountDialog() {
  if (!saving.value) accountDialogVisible.value = false
}

async function saveAccount() {
  clearNotice()
  if (!form.value.displayName.trim() || (!editingUsername.value && (!form.value.username.trim() || form.value.password.length < 8))) {
    error.value = '请填写完整账号信息，新账号密码至少需要8位'
    return
  }
  saving.value = true
  try {
    if (editingUsername.value) {
      await api.patch(`/accounts/${encodeURIComponent(editingUsername.value)}`, { displayName: form.value.displayName, role: form.value.role, insurer: form.value.insurer, active: form.value.active })
      if (form.value.password) {
        if (form.value.password.length < 8) throw new Error('新密码至少需要8位')
        await api.post(`/accounts/${encodeURIComponent(editingUsername.value)}/password`, { password: form.value.password })
      }
      message.value = '账号信息已保存'
    } else {
      await api.post('/accounts', form.value)
      message.value = '账号已创建'
    }
    await load()
    accountDialogVisible.value = false
    editingUsername.value = ''
    form.value = { username: '', displayName: '', role: 'reviewer', insurer: '', password: '', active: true }
  } catch (reason: any) {
    error.value = reason?.response?.data?.error || reason?.message || '账号保存失败'
  } finally {
    saving.value = false
  }
}

async function resetPassword(account: Account) {
  const password = window.prompt(`请输入 ${account.username} 的新密码（至少8位）`)
  if (!password) return
  if (password.length < 8) {
    error.value = '新密码至少需要8位'
    return
  }
  try {
    await api.post(`/accounts/${encodeURIComponent(account.username)}/password`, { password })
    message.value = `${account.username} 的密码已重置`
  } catch (reason: any) {
    error.value = reason?.response?.data?.error || '密码重置失败'
  }
}

function hasPermission(roleKey: string, menuKey: string) {
  return access.value.roles.find(role => role.key === roleKey)?.permissions.includes(menuKey) || false
}

function togglePermission(roleKey: string, menuKey: string) {
  const role = access.value.roles.find(item => item.key === roleKey)
  if (!role) return
  role.permissions = role.permissions.includes(menuKey)
    ? role.permissions.filter(item => item !== menuKey)
    : [...role.permissions, menuKey]
}

async function saveAccess() {
  clearNotice()
  try {
    access.value = (await api.patch<AccessControlConfig>('/access-control', access.value)).data
    message.value = '菜单和角色权限已保存，刷新后台页面后生效'
  } catch (reason: any) {
    error.value = reason?.response?.data?.error || '访问控制保存失败'
  }
}

onMounted(() => {
  form.value = { username: '', displayName: '', role: 'reviewer', insurer: '', password: '', active: true }
  loadInsurers()
  load()
})
</script>

<template>
  <section class="page-section-head"><div><h2>账号与权限管理</h2><p>管理后台账号、角色权限和左侧菜单。权限修改由后端再次校验，保存后刷新后台页面生效。</p></div><button class="refresh-button" @click="load">刷新数据</button></section>
  <div v-if="message" class="notice-bar">{{ message }}</div>
  <div v-if="error" class="notice-bar error-notice">{{ error }}</div>

  <section class="settings-layout">
    <div class="card table-card">
      <div class="table-head"><div><h2>后台账号</h2><p>{{ loading ? '正在加载…' : `当前显示 ${filteredAccounts.length} 个，共 ${accounts.length} 个账号` }}</p></div><div class="head-actions"><button class="export-button" :disabled="!filteredAccounts.length" @click="exportAccounts">导出当前结果</button><button class="primary-button" @click="startCreate">新建账号</button></div></div>
      <div class="filters account-filters"><input v-model="accountKeyword" placeholder="账号、名称或保险公司" /><select v-model="accountRole"><option>全部角色</option><option v-for="role in roles" :key="role.key" :value="role.key">{{ role.label }}</option></select><select v-model="accountStatus"><option>全部状态</option><option>启用</option><option>停用</option></select></div><div class="table-wrap"><table><thead><tr><th>账号</th><th>显示名称</th><th>角色</th><th>保险公司</th><th>状态</th><th>操作</th></tr></thead><tbody><tr v-for="account in filteredAccounts" :key="account.username"><td><strong>{{ account.username }}</strong><small>{{ account.updatedAt }}</small></td><td>{{ account.displayName }}</td><td>{{ roles.find(item => item.key === account.role)?.label || account.role }}</td><td>{{ account.insurer || '协会' }}</td><td><span class="status" :class="account.active ? 'success' : 'pending'">{{ account.active ? '启用' : '停用' }}</span></td><td><button class="link" @click="startEdit(account)">编辑</button><button class="link" @click="resetPassword(account)">重置密码</button></td></tr><tr v-if="!filteredAccounts.length"><td colspan="6" class="empty">暂无符合条件的账号</td></tr></tbody></table></div>
    </div>
  </section>

  <el-dialog v-model="accountDialogVisible" :title="editingUsername ? '编辑账号' : '新建账号'" width="520px" :close-on-click-modal="false" @closed="clearNotice">
    <div class="account-dialog-intro">停用账号后无法登录，历史工单和审计记录会保留。</div>
    <el-form label-position="top" class="account-form">
      <el-form-item v-if="!editingUsername" label="登录账号">
        <el-input v-model="form.username" placeholder="例如 reviewer2" autocomplete="off" />
      </el-form-item>
      <el-form-item label="显示名称">
        <el-input v-model="form.displayName" placeholder="例如 资料审核员" />
      </el-form-item>
      <el-form-item label="角色">
        <select v-model="form.role" class="dialog-select">
          <option v-for="role in roles" :key="role.key" :value="role.key">{{ role.label }}</option>
        </select>
      </el-form-item>
      <el-form-item v-if="form.role === 'insurer'" label="所属保险公司">
        <select v-model="form.insurer" class="dialog-select">
          <option value="">请选择保险公司</option>
          <option v-for="item in insurerCatalog.filter(item => item.enabled)" :key="item.code" :value="item.name">{{ item.name }}</option>
        </select>
      </el-form-item>
      <el-form-item :label="`密码${editingUsername ? '（留空表示不修改）' : ''}`">
        <el-input v-model="form.password" type="password" placeholder="至少8位" show-password autocomplete="new-password" />
      </el-form-item>
      <label v-if="editingUsername" class="dialog-checkbox"><input v-model="form.active" type="checkbox" />启用账号</label>
    </el-form>
    <template #footer>
      <div class="dialog-footer">
        <el-button class="dialog-cancel" @click="closeAccountDialog">取消</el-button>
        <el-button class="dialog-submit" type="primary" :loading="saving" @click="saveAccount">{{ saving ? '保存中…' : '保存账号' }}</el-button>
      </div>
    </template>
  </el-dialog>

  <section class="card settings-card access-card"><div class="settings-section"><div class="page-section-head"><div><h3>菜单管理</h3><p>关闭菜单后，后台左侧导航不再显示该功能。</p></div><button class="primary-button" @click="saveAccess">保存访问控制</button></div><div class="menu-grid"><label v-for="menu in access.menus" :key="menu.key" class="inline-check"><input v-model="menu.enabled" type="checkbox" />{{ menu.label }}<small>{{ menu.path }}</small></label></div></div></section>

  <section class="card settings-card access-card"><div class="settings-section"><h3>角色菜单权限</h3><p>勾选角色可访问的后台菜单。管理员默认拥有全部权限。</p><div class="role-permission-grid"><div v-for="role in access.roles" :key="role.key" class="role-permission"><strong>{{ role.label }}</strong><label v-for="menu in access.menus" :key="`${role.key}-${menu.key}`" class="inline-check"><input type="checkbox" :checked="hasPermission(role.key, menu.key)" @change="togglePermission(role.key, menu.key)" />{{ menu.label }}</label></div></div><button class="primary-button" @click="saveAccess">保存角色权限</button></div></section>
</template>
