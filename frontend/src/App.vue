<template>
  <div class="app-shell">
    <header class="topbar">
      <div class="brand-mark">Z</div>
      <div>
        <strong>中山市特殊车辆投保预约登记系统</strong>
        <small>投保人服务入口</small>
      </div>
      <nav class="public-nav" aria-label="投保人端导航">
        <RouterLink to="/reservation">预约填写</RouterLink>
        <RouterLink to="/query">进度查询</RouterLink>
        <RouterLink to="/guide">办理说明</RouterLink>
      </nav>
    </header>
    <main class="page"><RouterView /></main>
  </div>
</template>
