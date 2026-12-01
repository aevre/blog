<script setup lang="ts">
import type { MenuItem } from "~/types/ui/navbar";
import { navLinks } from "./navLinks";

const { $ts } = useI18n();

const items = computed<MenuItem[]>(() => {
  return navLinks.map((item) => {
    return {
      key: item.to,
      icon: item.icon,
      label: $ts(item.labelKey),
      to: item.to,
    };
  });
});
</script>

<template>
  <nav id="navbar" class="navbar">
    <BaseLogo />
    <ul :class="{ 'nav-menu': true }">
      <li v-for="item in items" :key="item.to" class="nav-item">
        <NuxtLinkLocale :to="item.to">
          <div class="icon">
            <Icon :name="item.icon" size="18" />
          </div>
          <span>
            {{ item.label }}
          </span>
        </NuxtLinkLocale>
      </li>
    </ul>
  </nav>
</template>

<style lang="less" scoped>
.navbar {
  width: 100%;
  height: 100%;
  margin: 0 auto;
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 20px;
}

.nav-menu {
  display: flex;
  height: 100%;
  align-items: center;
  width: max-content;
  list-style: none;
  gap: var(--space-1);

  .nav-item {
    a {
      min-height: 38px;
      display: flex;
      color: var(--color-text-primary);
      position: relative;
      align-items: center;
      gap: var(--space-1);
      padding: 0 var(--space-3);
      border-radius: var(--radius-md);
      transition: background-color var(--duration-normal) var(--ease-standard);

      &:hover {
        background-color: var(--color-interactive-hover);
      }

      &.router-link-active::after {
        content: "";
        position: absolute;
        bottom: 2px;
        left: 50%;
        width: 18px;
        height: 2px;
        border-radius: var(--radius-pill);
        background-color: var(--color-nav-accent);
        transform: translateX(-50%);
      }

      .icon {
        display: flex;
        align-items: center;
      }
    }
  }
}
</style>
