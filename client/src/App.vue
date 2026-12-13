<template>
  <header class="site-header">
    <div class="container header-inner">
      <div>
        <RouterLink class="logo-link" to="/">
          <h1 class="logo">我的博客</h1>
        </RouterLink>
        <p class="tagline">记录 Go 后端学习之路</p>
      </div>
      <RouterLink class="header-login" to="/login">登录</RouterLink>
    </div>
  </header>

  <RouterView />

  <footer class="site-footer">
    <div class="container">© 2026 我的博客 · Vue + Gin + GORM</div>
  </footer>
</template>
