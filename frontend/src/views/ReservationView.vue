<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { api, uploadDocuments, type Reservation, type SystemConfig } from '../api'

const router = useRouter()
const form = ref({ applicant: '', phone: '', vehicleUse: '非营运车辆', vehicleType: '客车', holderType: '个人投保', source: '保险公司门店工作人员引导', registered: true, plateType: '粤T', plateNo: '', consent: false, documents: [] as Array<{ name: string; kind: string; uploadedAt: string }> })
const message = ref('')
const success = ref(false)
const uploading = ref(false)
const draftAvailable = ref(false)
const privacyVisible = ref(false)
const optionDefaults: SystemConfig = {
  cutoffTime: '16:00',
  annualLimit: 3,
  queryAfterWorkdays: 2,
  vehicleTypes: ['客车', '货车', '摩托车', '其他类型'],
  vehicleUses: ['营运车辆', '非营运车辆'],
  holderTypes: ['个人投保', '单位投保'],
  plateTypes: ['粤T', '非粤T'],
  sources: ['保险公司门店工作人员引导', '中山市保险行业协会宣传材料', '中山市保险行业协会公众号', '亲友或同行推荐介绍', '其他'],
}
const options = ref<SystemConfig>({ ...optionDefaults })
const localPlateType = computed(() => options.value.plateTypes[0] || '粤T')
const nonYueT = computed(() => form.value.registered && form.value.plateType !== localPlateType.value)

function resetDraft() {
  form.value = { applicant: '', phone: '', vehicleUse: '非营运车辆', vehicleType: '客车', holderType: '个人投保', source: '保险公司门店工作人员引导', registered: true, plateType: '粤T', plateNo: '', consent: false, documents: [] }
  localStorage.removeItem('toubao-reservation-draft')
  draftAvailable.value = false
}

function restoreDraft() {
  const raw = localStorage.getItem('toubao-reservation-draft')
  if (!raw) return
  try {
    form.value = { ...form.value, ...JSON.parse(raw) }
    draftAvailable.value = false
    message.value = '已恢复上次未提交的预约草稿'
    success.value = true
  } catch {
    localStorage.removeItem('toubao-reservation-draft')
  }
}

async function onFiles(event: Event) {
  const files = Array.from((event.target as HTMLInputElement).files || [])
  if (!files.length) return
  uploading.value = true
  message.value = ''
  try {
    form.value.documents = await uploadDocuments(files, nonYueT.value ? '中山属地证明' : '上一年度保单或属地证明')
    message.value = `已上传 ${form.value.documents.length} 份材料`
    success.value = true
  } catch (error: any) {
    message.value = error?.response?.data?.error || '材料上传失败，请重试'
    success.value = false
  } finally {
    uploading.value = false
    ;(event.target as HTMLInputElement).value = ''
  }
}

async function submit() {
  try {
    const result = (await api.post<Reservation>('/reservations', form.value)).data
    localStorage.removeItem('toubao-reservation-draft')
    localStorage.setItem('toubao-last-reservation-id', result.id)
    draftAvailable.value = false
    router.push({ name: 'reservation-detail', params: { id: result.id }, query: { submitted: '1' } })
  } catch (error: any) {
    message.value = error?.response?.data?.error || '提交失败，请检查填写内容'
    success.value = false
  }
}

watch(form, value => {
  localStorage.setItem('toubao-reservation-draft', JSON.stringify(value))
  draftAvailable.value = true
}, { deep: true })

onMounted(() => {
  draftAvailable.value = Boolean(localStorage.getItem('toubao-reservation-draft'))
  api.get<SystemConfig>('/config').then(result => {
    options.value = {
      ...optionDefaults,
      ...result.data,
      vehicleTypes: result.data.vehicleTypes?.length ? result.data.vehicleTypes : optionDefaults.vehicleTypes,
      vehicleUses: result.data.vehicleUses?.length ? result.data.vehicleUses : optionDefaults.vehicleUses,
      holderTypes: result.data.holderTypes?.length ? result.data.holderTypes : optionDefaults.holderTypes,
      plateTypes: result.data.plateTypes?.length ? result.data.plateTypes : optionDefaults.plateTypes,
      sources: result.data.sources?.length ? result.data.sources : optionDefaults.sources,
    }
    if (!options.value.vehicleTypes.includes(form.value.vehicleType)) form.value.vehicleType = options.value.vehicleTypes[0]
    if (!options.value.vehicleUses.includes(form.value.vehicleUse)) form.value.vehicleUse = options.value.vehicleUses[0]
    if (!options.value.holderTypes.includes(form.value.holderType)) form.value.holderType = options.value.holderTypes[0]
    if (!options.value.plateTypes.includes(form.value.plateType)) form.value.plateType = options.value.plateTypes[0]
    if (!options.value.sources.includes(form.value.source)) form.value.source = options.value.sources[0]
  }).catch(() => {
    options.value = { ...optionDefaults }
  })
})
</script>

<template>
  <section class="hero">
    <div class="eyebrow">SPECIAL VEHICLE INSURANCE</div>
    <h1>投保预约，先把资料准备好</h1>
    <p>面向中山市属地车辆的交强险预约入口，提交后可查询审核、分派和承保进度。</p>
  </section>
  <div v-if="message" class="message" :class="{ success }">{{ message }}</div>
  <div class="grid">
    <section class="card form-card">
      <div class="card-title"><div><h2>预约信息填写</h2><p>带红色星号的项目为必填项。</p></div><span>在线预约</span></div>
      <div class="section-title">投保人信息</div>
      <div class="fields">
        <label>投保人姓名或单位名称<span>*</span><input v-model="form.applicant" placeholder="请输入姓名或单位名称" /></label>
        <label>手机号码<span>*</span><input v-model="form.phone" placeholder="请输入大陆地区手机号" /></label>
        <label>车辆使用性质<div class="choices"><button v-for="item in options.vehicleUses" :key="item" :class="{ selected: form.vehicleUse === item }" @click="form.vehicleUse = item">{{ item }}</button></div></label>
        <label>投保人类型<div class="choices"><button v-for="item in options.holderTypes" :key="item" :class="{ selected: form.holderType === item }" @click="form.holderType = item">{{ item }}</button></div></label>
      </div>
      <div class="section-title">车辆信息</div>
      <div class="fields">
        <label>车辆类型<select v-model="form.vehicleType"><option v-for="item in options.vehicleTypes" :key="item" :value="item">{{ item }}</option></select></label>
        <label>车辆状态<div class="choices"><button :class="{ selected: form.registered }" @click="form.registered = true">已注册车辆</button><button :class="{ selected: !form.registered }" @click="form.registered = false">新车未注册</button></div></label>
        <label v-if="form.registered">号牌类型<select v-model="form.plateType"><option v-for="item in options.plateTypes" :key="item" :value="item">{{ item }}</option></select></label>
        <label v-if="form.registered">车牌号码<input v-model="form.plateNo" placeholder="例如 粤T12345" /></label>
        <label class="full">了解渠道<select v-model="form.source"><option v-for="item in options.sources" :key="item" :value="item">{{ item }}</option></select></label>
        <label class="full">{{ nonYueT ? '中山属地证明' : '上一年度保单或属地证明' }}<span v-if="nonYueT">*</span>
          <div class="upload" :aria-busy="uploading"><div><strong>{{ nonYueT ? '上传身份证、居住证等有效证明' : '上传交强险、商业险保单或属地证明' }}</strong><small>支持 JPG、PNG、PDF，单个文件不超过 10MB</small><em v-if="uploading">正在上传材料…</em><em v-else-if="form.documents.length">{{ form.documents.map(file => file.name).join('、') }}</em></div><label class="upload-button">{{ uploading ? '上传中…' : '选择文件' }}<input type="file" multiple :disabled="uploading" @change="onFiles" /></label></div>
        </label>
      </div>
      <div class="consent"><input v-model="form.consent" type="checkbox" /><span>我已阅读并同意<button type="button" class="consent-link" @click="privacyVisible = true">《个人信息收集告知书》</button>，确认所填信息真实、准确。</span></div>
      <div class="form-actions"><button v-if="draftAvailable" class="secondary-button" @click="restoreDraft">恢复草稿</button><button class="primary-button submit" :disabled="uploading" @click="submit">提交预约</button></div>
    </section>
    <aside class="side-stack">
      <section class="card info-card"><h3>办理规则</h3><div><span>预约截止</span><strong>每日 {{ options.cutoffTime }}</strong></div><div><span>年度上限</span><strong>每位投保人 {{ options.annualLimit }} 次</strong></div><div><span>查询时间</span><strong>提交后 {{ options.queryAfterWorkdays }} 个工作日</strong></div><div><span>承保范围</span><strong>中山市属地车辆交强险</strong></div></section>
      <section class="card info-card quick-entry"><h3>已有预约记录？</h3><p>提交后使用预约编号和手机号，在进度查询页面查看处理状态。</p><RouterLink class="secondary-button full-button" to="/query">去查询进度</RouterLink></section>
    </aside>
  </div>

  <div v-if="privacyVisible" class="privacy-modal" role="dialog" aria-modal="true" aria-labelledby="privacy-title" @click.self="privacyVisible = false">
    <section class="privacy-dialog">
      <div class="privacy-dialog-head"><div><span class="privacy-eyebrow">PRIVACY NOTICE</span><h2 id="privacy-title">个人信息收集告知书</h2></div><button type="button" class="privacy-close" aria-label="关闭告知书" @click="privacyVisible = false">×</button></div>
      <div class="privacy-dialog-body">
        <p>为办理特殊车辆投保预约、材料审核、保险公司分派和进度查询，中山市保险行业协会需要收集并使用您主动填写或上传的信息。</p>
        <h3>一、收集的信息</h3>
        <p>包括投保人姓名或单位名称、手机号码、车辆类型、车辆使用性质、投保人类型、号牌信息、了解渠道，以及您上传的保单或属地证明材料。</p>
        <h3>二、使用目的</h3>
        <p>用于预约受理、资料核验、工单分派、承保沟通、进度通知、业务统计和审计留痕。相关信息只用于本次投保预约及其后续服务。</p>
        <h3>三、信息保护</h3>
        <p>平台会按照业务需要保存和处理信息，并通过权限控制、操作记录等措施保护信息安全。参与办理的协会工作人员和承保保险公司经办人员仅能查看履职所需的信息。</p>
        <h3>四、您的确认</h3>
        <p>请确认所填写的信息真实、准确、完整。提交预约即表示您已阅读并同意本告知书内容。如需更正或咨询，可通过预约页面公布的服务渠道联系工作人员。</p>
      </div>
      <div class="privacy-dialog-footer"><button type="button" class="primary-button" @click="privacyVisible = false">我已阅读</button></div>
    </section>
  </div>
</template>
