<script setup lang="ts">
import { computed, onMounted } from 'vue'
import { load, notifications, stats } from '../stores/admin'

onMounted(load)
const unreadNotifications = computed(() => notifications.value.filter(item => !item.read))
</script>

<template>
  <section class="metrics"><div><span>今日新增</span><strong>{{ stats.today }}</strong><small>预约申请</small></div><div><span>待审核</span><strong class="amber">{{ stats.pendingReview }}</strong><small>需要今日处理</small></div><div><span>处理中</span><strong>{{ stats.processing }}</strong><small>已分派工单</small></div><div><span>承保成功</span><strong class="green">{{ stats.success }}</strong><small>当前台账</small></div></section>
  <div class="process-flow"><div class="flow-node done"><b>1</b><span>投保人提交</span></div><i></i><div class="flow-node done"><b>2</b><span>协会审核</span></div><i></i><div class="flow-node done"><b>3</b><span>分派保险公司</span></div><i></i><div class="flow-node active"><b>4</b><span>保险公司处理</span></div><i></i><div class="flow-node"><b>5</b><span>承保结果回传</span></div></div>
  <section class="dashboard-grid"><div class="card dashboard-intro"><span class="eyebrow">WORKFLOW OVERVIEW</span><h2>从预约到承保，统一在这里跟进</h2><p>协会管理员可以从总览进入工单列表、分派管理和保险公司管理。每笔工单都保留材料、处理人和节点时间线。</p><div class="quick-actions"><RouterLink to="/reservations">查看全部工单</RouterLink><RouterLink to="/dispatch">处理待分派</RouterLink><RouterLink to="/renewals">查看续保台账</RouterLink><RouterLink to="/notifications">打开通知中心</RouterLink><RouterLink to="/audit-logs">查看操作审计</RouterLink><RouterLink to="/reports">打开运营报表</RouterLink></div></div><div class="card reminders"><div class="reminders-head"><h2>待办提醒</h2><RouterLink to="/notifications">{{ unreadNotifications.length }} 条未读</RouterLink></div><div v-for="item in unreadNotifications.slice(0, 5)" :key="item.id"><i></i><strong>{{ item.title }}</strong><p>{{ item.detail }}</p><small>{{ item.createdAt }}</small></div><p v-if="!unreadNotifications.length" class="empty">暂无未读提醒</p></div></section>
</template>
