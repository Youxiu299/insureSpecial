<script setup lang="ts">
import { computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { load, reservations, statusClass } from '../stores/insurer'

const router = useRouter()
onMounted(load)
const pending = computed(() => reservations.value.filter(item => ['已分派待处理', '保险公司处理中'].includes(item.status)))
const success = computed(() => reservations.value.filter(item => item.status === '承保成功'))
const rejected = computed(() => reservations.value.filter(item => item.status === '不予承保'))
</script>

<template>
  <div class="flow"><div class="flow-step done"><b>1</b><span>投保人提交</span></div><i></i><div class="flow-step done"><b>2</b><span>协会审核</span></div><i></i><div class="flow-step active"><b>3</b><span>保险公司处理</span></div><i></i><div class="flow-step"><b>4</b><span>回传承保结果</span></div></div>
  <section class="insurer-metrics"><div class="card"><span>本公司工单</span><strong>{{ reservations.length }}</strong><small>全部关联预约</small></div><div class="card"><span>待处理</span><strong class="amber">{{ pending.length }}</strong><small>需要核验或回传</small></div><div class="card"><span>承保成功</span><strong class="green">{{ success.length }}</strong><small>已完成承保</small></div><div class="card"><span>不予承保</span><strong class="red">{{ rejected.length }}</strong><small>已回传原因</small></div></section>
  <section class="workspace home-workspace"><div class="card dashboard-intro"><span class="eyebrow">INSURER WORKBENCH</span><h2>处理协会分派的承保任务</h2><p>从工单列表打开详情，查看投保材料、填写经办信息，再回传处理中、承保成功或不予承保结果。</p><div class="quick-actions"><RouterLink to="/orders">查看本公司工单</RouterLink><RouterLink to="/history">查看承保记录</RouterLink></div></div><div class="card steps"><h2>处理节点</h2><div><b>接收任务</b><span>查看协会分派的材料</span></div><div><b>核验资料</b><span>补充处理备注和保单信息</span></div><div><b>回传结果</b><span>承保成功或不予承保</span></div></div></section>
  <section v-if="pending.length" class="card reminder-strip"><strong>有 {{ pending.length }} 笔工单待处理</strong><button class="secondary-button" @click="router.push('/orders')">立即查看</button></section>
</template>
