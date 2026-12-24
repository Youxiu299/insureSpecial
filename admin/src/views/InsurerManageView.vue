<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { api, type InsurerConfig, type IntegrationLog } from '../api'
import { insurerCatalog, loadInsurers, reservations } from '../stores/admin'
import { downloadCsv } from '../utils/csv'

const logs = ref<IntegrationLog[]>([])
const loading = ref(false)
const saving = ref(false)
const message = ref('')
const error = ref('')
const dialogVisible = ref(false)
const editingCode = ref('')
const form = ref({ name: '', code: '', enabled: true })
const keyword = ref('')
const statusFilter = ref('全部状态')

const enabledInsurers = computed(() => insurerCatalog.value.filter(item => item.enabled))
const dialogTitle = computed(() => editingCode.value ? '编辑保险公司' : '新增保险公司')
const filteredInsurers = computed(() => insurerCatalog.value.filter(item => {
  if (statusFilter.value === '启用' && !item.enabled) return false
  if (statusFilter.value === '停用' && item.enabled) return false
  const query = keyword.value.trim()
  return !query || `${item.name}${item.code}`.includes(query)
}))

function exportInsurers() {
  const header = ['公司名称', '公司编码', '状态', '关联工单', '创建时间', '更新时间']
  const rows = filteredInsurers.value.map(item => [item.name, item.code, item.enabled ? '启用' : '停用', reservations.value.filter(reservation => reservation.insurer === item.name).length, item.createdAt, item.updatedAt])
  downloadCsv(`保险公司列表-${new Date().toISOString().slice(0, 10)}.csv`, header, rows)
}

function resetForm() {
  editingCode.value = ''
  form.value = { name: '', code: '', enabled: true }
}

function startCreate() {
  resetForm()
  message.value = ''
  error.value = ''
  dialogVisible.value = true
}

function startEdit(item: InsurerConfig) {
  editingCode.value = item.code
  form.value = { name: item.name, code: item.code, enabled: item.enabled }
  message.value = ''
  error.value = ''
  dialogVisible.value = true
}

function closeDialog() {
  if (!saving.value) dialogVisible.value = false
}

async function loadPage() {
  loading.value = true
  error.value = ''
  try {
    const [insurerResult, logResult, reservationResult] = await Promise.all([
      loadInsurers(),
      api.get<IntegrationLog[]>('/integrations/logs'),
      api.get('/reservations', { params: { status: '全部状态', insurer: '全部保险公司', keyword: '' } }),
    ])
    insurerCatalog.value = insurerResult
    logs.value = logResult.data.slice(0, 8)
    reservations.value = reservationResult.data
  } catch (reason: any) {
    error.value = reason?.response?.data?.error || '保险公司数据加载失败'
  } finally {
    loading.value = false
  }
}

async function saveInsurer() {
  message.value = ''
  error.value = ''
  if (!form.value.name.trim() || (!editingCode.value && !form.value.code.trim())) {
    error.value = '请填写保险公司名称和编码'
    return
  }
  saving.value = true
  try {
    if (editingCode.value) {
      await api.patch(`/insurers/${encodeURIComponent(editingCode.value)}`, {
        name: form.value.name.trim(),
        enabled: form.value.enabled,
      })
      message.value = '保险公司信息已保存'
    } else {
      await api.post('/insurers', { name: form.value.name.trim(), code: form.value.code.trim().toUpperCase() })
      message.value = '保险公司已新增'
    }
    dialogVisible.value = false
    resetForm()
    await loadPage()
  } catch (reason: any) {
    error.value = reason?.response?.data?.error || '保险公司保存失败'
  } finally {
    saving.value = false
  }
}

async function toggle(item: InsurerConfig) {
  message.value = ''
  error.value = ''
  try {
    await api.patch(`/insurers/${encodeURIComponent(item.code)}`, { name: item.name, enabled: !item.enabled })
    message.value = `${item.name} 已${item.enabled ? '停用' : '启用'}`
    await loadPage()
  } catch (reason: any) {
    error.value = reason?.response?.data?.error || '保险公司状态更新失败'
  }
}

onMounted(loadPage)
</script>

<template>
  <section class="page-section-head">
    <div>
      <h2>保险公司管理</h2>
      <p>维护可分派的保险公司。启用后可用于工单分派、账号所属公司和业务筛选。</p>
    </div>
    <div class="head-actions">
      <button class="refresh-button" @click="loadPage">刷新数据</button>
      <button class="primary-button" @click="startCreate">新增公司</button>
    </div>
  </section>

  <div v-if="message" class="notice-bar">{{ message }}</div>
  <div v-if="error" class="notice-bar error-notice">{{ error }}</div>

  <section class="card table-card">
    <div class="table-head">
      <div>
        <h2>保险公司列表</h2>
        <p>{{ loading ? '正在加载…' : `已启用 ${enabledInsurers.length} 家，共 ${insurerCatalog.length} 家` }}</p>
      </div>
      <span class="table-helper">停用只影响后续分派，历史记录会保留</span>
    </div>
    <div class="filters insurer-filters"><input v-model="keyword" placeholder="公司名称或编码" /><select v-model="statusFilter"><option>全部状态</option><option>启用</option><option>停用</option></select><button class="export-button" :disabled="!filteredInsurers.length" @click="exportInsurers">导出当前结果</button></div>
    <div class="table-wrap">
      <table>
        <thead><tr><th>公司名称</th><th>编码</th><th>关联工单</th><th>状态</th><th>操作</th></tr></thead>
        <tbody>
          <tr v-for="item in filteredInsurers" :key="item.code">
            <td><strong>{{ item.name }}</strong><small>{{ item.updatedAt }}</small></td>
            <td><code class="code-chip">{{ item.code }}</code></td>
            <td>{{ reservations.filter(reservation => reservation.insurer === item.name).length }}</td>
            <td><span class="status" :class="item.enabled ? 'success' : 'pending'">{{ item.enabled ? '启用' : '停用' }}</span></td>
            <td><button class="link" @click="startEdit(item)">编辑</button><button class="link danger-link" @click="toggle(item)">{{ item.enabled ? '停用' : '启用' }}</button></td>
          </tr>
          <tr v-if="!filteredInsurers.length"><td colspan="5" class="empty">暂无符合条件的保险公司</td></tr>
        </tbody>
      </table>
    </div>
  </section>

  <section class="card manage-note">
    <h2>人工协同记录</h2>
    <p>协会分派后，保险公司经办人从独立后台查看材料、更新处理状态并回传承保结果。系统保留接口日志模块，当前不会主动调用外部保险公司系统。</p>
    <div v-if="loading" class="empty">正在加载协同记录…</div>
    <div v-else-if="!logs.length" class="empty">暂无协同记录</div>
    <div v-else class="timeline-mini"><div v-for="item in logs" :key="item.id"><b>{{ item.insurer }} · {{ item.event }} · {{ item.status }}</b><span>{{ item.createdAt }} · {{ item.reservationId }}</span><p>{{ item.detail }}</p></div></div>
  </section>

  <el-dialog v-model="dialogVisible" :title="dialogTitle" width="520px" :close-on-click-modal="false">
    <el-form :model="form" label-position="top" class="insurer-form" @submit.prevent="saveInsurer">
      <el-form-item label="公司名称" required>
        <el-input v-model="form.name" size="large" placeholder="例如 中华联合财产保险" clearable />
      </el-form-item>
      <el-form-item label="公司编码" required>
        <el-input v-model="form.code" size="large" :disabled="Boolean(editingCode)" placeholder="例如 CICP" clearable />
        <span class="field-help">编码用于账号归属、分派筛选和数据识别，建议使用大写字母。</span>
      </el-form-item>
      <el-form-item v-if="editingCode" label="公司状态">
        <el-switch v-model="form.enabled" active-text="启用" inactive-text="停用" />
      </el-form-item>
    </el-form>
    <template #footer>
      <div class="dialog-footer">
        <el-button size="large" @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" size="large" :loading="saving" @click="saveInsurer">{{ saving ? '保存中…' : '保存公司' }}</el-button>
      </div>
    </template>
  </el-dialog>
</template>
