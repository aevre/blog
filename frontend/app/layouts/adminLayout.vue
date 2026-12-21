<script setup lang="ts">
const { menuItems } = useAdminMenu();

const { open, collapsed } = useSidebar();
const { isMobile } = useResponsive();

const handleToggle = () => {
  if (isMobile.value) {
    collapsed.value = false;
    open.value = !open.value;
  } else {
    collapsed.value = !collapsed.value;
  }
};
</script>

<template>
  <div class="admin-layout">
    <BaseSidebar ref="sidebar" v-model:open="open" v-model:collapsed="collapsed" :items="menuItems">
      <template #header>
        <div class="logo">
          <img src="/images/logo.png" class="logo-image" />
        </div>
      </template>
    </BaseSidebar>
    <div class="right">
      <header class="header">
        <button class="menu-btn" @click="handleToggle">
          <Icon v-if="!isMobile && !collapsed" name="icon-park-outline:menu-fold" size="28" />
          <Icon v-else-if="!isMobile && collapsed" name="icon-park-outline:menu-unfold" size="28" />
          <Icon v-else name="hugeicons:menu-11" size="24" class="icon" />
        </button>
        <div class="header-actions">
          <slot name="header-action" />
        </div>
      </header>
      <main class="main">
        <slot />
      </main>
    </div>
  </div>
</template>

<style lang="less" scoped>
.admin-layout {
  width: 100%;
  height: 100vh;
  display: flex;
  color: var(--color-text-primary);
}

.right {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
}

.logo {
  width: 100%;
  height: 100%;
  display: flex;
  justify-content: center;
  align-items: center;
  color: var(--color-action-on-primary);

  .logo-image {
    width: 100%;
    max-width: 140px;
  }
}

.header-actions {
  margin-left: auto;
  height: 100%;
  display: flex;
  align-items: center;
}

.header {
  position: relative;
  height: var(--layout-header-height);
  flex-shrink: 0;
  border-bottom: 1px solid var(--color-border-subtle);
  background: var(--color-surface-elevated);
  backdrop-filter: blur(var(--blur-elevated));
  display: flex;
  align-items: center;
  padding: 0 10px;

  .menu-btn {
    position: relative;
    background: none;
    display: flex;
    justify-content: center;
    align-items: center;
    padding: 10px;
    color: var(--color-text-primary);
    border-radius: var(--radius-md);
    transition: background 0.2s ease;

    &:hover {
      background: var(--color-interactive-hover);
    }
  }
}

.main {
  flex: 1;
  min-height: 0;
  padding: 10px;
  overflow-y: auto;
}
</style>
