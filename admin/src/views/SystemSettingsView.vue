<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { api, storedUser, type SystemConfig } from '../api'

type OptionKey = 'vehicleTypes' | 'vehicleUses' | 'holderTypes' | 'plateTypes' | 'sources'
type OptionGroup = { key: OptionKey; label: string; hint: string }

const defaults: SystemConfig = {
  cutoffTime: '16:00',
  annualLimit: 3,
  queryAfterWorkdays: 2,
  vehicleTypes: ['客车', '货车', '摩托车', '其他类型'],
  vehicleUses: ['营运车辆', '非营运车辆'],
  holderTypes: ['个人投保', '单位投保'],
  plateTypes: ['粤T', '非粤T'],
  sources: ['保险公司门店工作人员引导', '中山市保险行业协会宣传材料', '中山市保险行业协会公众号', '亲友或同行推荐介绍', '其他'],
}

const config = ref<SystemConfig>({ ...defaults })
const message = ref('')
const saving = ref(false)
const error = ref('')
const isAdmin = storedUser()?.role === 'admin'
const restoreFile = ref<File | null>(null)
const optionDialogVisible = ref(false)
const editingOptionKey = ref<OptionKey>('vehicleTypes')
const editingOptionIndex = ref(-1)
const optionDraft = ref('')

const optionGroups: OptionGroup[] = [
  { key: 'vehicleTypes', label: '车辆类型', hint: '投保人提交预约时选择的车型分类' },
  { key: 'vehicleUses', label: '车辆使用性质', hint: '营运车辆和非营运车辆等选项' },
  { key: 'holderTypes', label: '投保人类型', hint: '个人投保或单位投保等选项' },
  { key: 'plateTypes', label: '号牌类型', hint: '用于判断属地证明材料要求' },
  { key: 'sources', label: '了解渠道', hint: '统计投保人从哪里了解预约服务' },
]

const optionDialogTitle = computed(() => editingOptionIndex.value < 0 ? `新增${optionGroups.find(item => item.key === editingOptionKey.value)?.label || '选项'}` : `编辑${optionGroups.find(item => item.key === editingOptionKey.value)?.label || '选项'}`)

function normalizeConfig(value: Partial<SystemConfig>): SystemConfig {
  return {
    ...defaults,
    ...value,
    vehicleTypes: value.vehicleTypes?.length ? value.vehicleTypes : defaults.vehicleTypes,
    vehicleUses: value.vehicleUses?.length ? value.vehicleUses : defaults.vehicleUses,
    holderTypes: value.holderTypes?.length ? value.holderTypes : defaults.holderTypes,
    plateTypes: value.plateTypes?.length ? value.plateTypes : defaults.plateTypes,
    sources: value.sources?.length ? value.sources : defaults.sources,
  }
}

function listFor(key: OptionKey) {
  return config.value[key]
}

async function load() {
  try {
    config.value = normalizeConfig((await api.get<SystemConfig>('/config')).data)
  } catch (reason: any) {
    error.value = reason?.response?.data?.error || '系统规则加载失败'
  }
}

async function save() {
  saving.value = true
  message.value = ''
  error.value = ''
  try {
    config.value = normalizeConfig((await api.patch<SystemConfig>('/config', config.value)).data)
    message.value = '系统规则和投保人端选项已保存。'
  } catch (reason: any) {
    error.value = reason?.response?.data?.error || '系统规则保存失败'
  } finally {
    saving.value = false
  }
}

function openAdd(key: OptionKey) {
  editingOptionKey.value = key
  editingOptionIndex.value = -1
  optionDraft.value = ''
  optionDialogVisible.value = true
}

function openEdit(key: OptionKey, index: number) {
  editingOptionKey.value = key
  editingOptionIndex.value = index
  optionDraft.value = listFor(key)[index]
  optionDialogVisible.value = true
}

function closeOptionDialog() {
  optionDialogVisible.value = false
}

function saveOption() {
  const value = optionDraft.value.trim()
  if (!value) {
    error.value = '选项内容不能为空'
    return
  }
  const current = listFor(editingOptionKey.value)
  const duplicateIndex = current.findIndex((item, index) => item === value && index !== editingOptionIndex.value)
  if (duplicateIndex >= 0) {
    error.value = '同一组选项不能重复'
    return
  }
  const next = [...current]
  if (editingOptionIndex.value < 0) next.push(value)
  else next[editingOptionIndex.value] = value
  config.value = { ...config.value, [editingOptionKey.value]: next }
  message.value = '选项已修改，请点击“保存全部配置”后生效。'
  optionDialogVisible.value = false
  error.value = ''
}

function removeOption(key: OptionKey, index: number) {
  const current = listFor(key)
  if (current.length <= 1) {
    error.value = '每组选项至少保留一项'
    return
  }
  if (!window.confirm(`确定删除“${current[index]}”吗？`)) return
  config.value = { ...config.value, [key]: current.filter((_, itemIndex) => itemIndex !== index) }
  message.value = '选项已删除，请点击“保存全部配置”后生效。'
}

async function exportBackup() {
  try {
    const result = await api.get('/system/backup', { responseType: 'blob' })
    const url = URL.createObjectURL(result.data)
    const link = document.createElement('a')
    link.href = url
    link.download = `toubao-backup-${new Date().toISOString().slice(0, 10)}.json`
    link.click()
    URL.revokeObjectURL(url)
    message.value = '系统备份已导出。'
  } catch (reason: any) {
    error.value = reason?.response?.data?.error || '系统备份导出失败'
  }
}

function chooseRestore(event: Event) {
  restoreFile.value = (event.target as HTMLInputElement).files?.[0] || null
}

async function restoreBackup() {
  if (!restoreFile.value || !window.confirm('恢复备份会覆盖当前业务数据，确定继续吗？')) return
  try {
    const payload = await restoreFile.value.text()
    await api.post('/system/restore', payload, { headers: { 'Content-Type': 'application/json', 'X-Restore-Confirm': 'true' } })
    message.value = '系统备份已恢复，请重新登录并刷新页面。'
  } catch (reason: any) {
    error.value = reason?.response?.data?.error || '系统备份恢复失败'
  }
}

onMounted(load)
</script>

<template>
  <section class="page-section-head">
    <div>
      <h2>系统规则</h2>
      <p>维护预约受理规则和投保人端的基础选项。修改会影响后续新提交的预约。</p>
    </div>
    <div class="head-actions">
      <button v-if="isAdmin" class="export-button" @click="exportBackup">导出系统备份</button>
      <button v-if="isAdmin" class="primary-button" :disabled="saving" @click="save">{{ saving ? '保存中…' : '保存全部配置' }}</button>
    </div>
  </section>

  <div v-if="message" class="notice-bar">{{ message }}</div>
  <div v-if="error" class="notice-bar error-notice">{{ error }}</div>

  <section class="settings-layout">
    <div class="card settings-card">
      <div class="settings-section">
        <h3>预约规则</h3>
        <p>用于计算受理日期和限制同一投保人的年度预约次数。</p>
        <label>每日预约截止时间<input v-model="config.cutoffTime" type="time" :disabled="!isAdmin" /></label>
        <label>年度预约上限<input v-model.number="config.annualLimit" type="number" min="1" max="20" :disabled="!isAdmin" /><small>建议范围为 1 至 20 次</small></label>
        <label>查询等待工作日<input v-model.number="config.queryAfterWorkdays" type="number" min="0" max="30" :disabled="!isAdmin" /><small>用于展示投保人预计查询时间</small></label>
      </div>

      <div class="settings-section option-settings">
        <div class="section-heading-row">
          <div>
            <h3>投保人端选项</h3>
            <p>这里维护投保人填写预约时看到的选择内容，保存后立即用于新预约。</p>
          </div>
          <span class="table-helper">已有预约记录不会被修改</span>
        </div>
        <div class="option-groups">
          <section v-for="group in optionGroups" :key="group.key" class="option-group">
            <div class="option-group-head">
              <div><h4>{{ group.label }}</h4><p>{{ group.hint }}</p></div>
              <button v-if="isAdmin" class="secondary-button compact-button" @click="openAdd(group.key)">新增</button>
            </div>
            <div class="option-list">
              <div v-for="(item, index) in listFor(group.key)" :key="`${group.key}-${item}`" class="option-row">
                <span>{{ item }}</span>
                <div v-if="isAdmin" class="option-row-actions"><button class="link" @click="openEdit(group.key, index)">编辑</button><button class="link danger-link" @click="removeOption(group.key, index)">删除</button></div>
              </div>
            </div>
          </section>
        </div>
      </div>

      <button v-if="isAdmin" class="primary-button" :disabled="saving" @click="save">{{ saving ? '保存中…' : '保存全部配置' }}</button>
      <p v-else class="muted">当前账号只有管理员可以修改系统规则和投保人端选项。</p>
    </div>

    <aside class="settings-side">
      <section class="card info-card">
        <h3>当前系统范围</h3>
        <div><span>车辆类型</span><strong>{{ config.vehicleTypes.join('、') }}</strong></div>
        <div><span>保险公司</span><strong>{{ config.insurers?.length || 3 }} 家</strong></div>
        <div><span>通知方式</span><strong>站内待办</strong></div>
      </section>

      <section v-if="isAdmin" class="card info-card settings-note">
        <h3>备份恢复</h3>
        <p>导入此前导出的 JSON 备份会覆盖当前业务数据。</p>
        <label class="file-picker"><span>{{ restoreFile?.name || '选择 JSON 备份文件' }}</span><input type="file" accept="application/json,.json" @change="chooseRestore" /></label>
        <button class="secondary-button full-button" :disabled="!restoreFile" @click="restoreBackup">恢复备份</button>
      </section>

      <section class="card info-card settings-note">
        <h3>配置边界</h3>
        <p>当前配置和业务数据支持管理员导出 JSON 备份。正式部署时仍建议配合服务器级定时备份。</p>
      </section>
    </aside>
  </section>

  <el-dialog v-model="optionDialogVisible" :title="optionDialogTitle" width="460px" :close-on-click-modal="false">
    <el-form label-position="top" @submit.prevent="saveOption">
      <el-form-item label="选项名称" required>
        <el-input v-model="optionDraft" size="large" placeholder="请输入投保人端显示的选项" clearable @keyup.enter="saveOption" />
      </el-form-item>
    </el-form>
    <template #footer>
      <div class="dialog-footer">
        <el-button size="large" @click="closeOptionDialog">取消</el-button>
        <el-button type="primary" size="large" @click="saveOption">保存选项</el-button>
      </div>
    </template>
  </el-dialog>
</template>
