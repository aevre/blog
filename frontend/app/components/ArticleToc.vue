<script setup lang="ts">
interface Props {
  toc: TocItem[];
  activeId: string;
}

const { toc } = defineProps<Props>();

const handleTocClick = (id: string) => {
  const target = document.getElementById(id);
  if (!target) return;

  target.scrollIntoView({ behavior: "smooth", block: "start" });
  history.pushState(null, "", `#${id}`);
};
</script>

<template>
  <nav class="toc-nav" :aria-label="$ts('tooltip.toc')">
    <ul class="toc-list">
      <li
        v-for="item in toc"
        :key="item.id"
        class="toc-item"
        :class="{ active: activeId === item.id, 'toc-item-root': item.level <= 2 }"
        :style="{ '--toc-depth': Math.min(3, Math.max(0, item.level - 2)) }"
      >
        <a
          class="toc-link"
          :href="`#${item.id}`"
          :aria-current="activeId === item.id ? 'location' : undefined"
          @click.prevent="handleTocClick(item.id)"
        >
          {{ item.text }}
        </a>
      </li>
    </ul>
  </nav>
</template>

<style lang="less" scoped>
.toc-nav {
  width: 100%;
  max-height: min(500px, 55vh);
  overflow-y: auto;
  scrollbar-width: thin;
  scrollbar-color: var(--color-border-subtle) transparent;

  &::-webkit-scrollbar {
    width: 4px;
  }

  &::-webkit-scrollbar-thumb {
    background: var(--color-border-subtle);
    border-radius: 4px;
  }
}

.toc-list {
  display: grid;
  gap: 2px;
  list-style: none;
  margin: 0;
  padding: 0;
}

.toc-item {
  position: relative;
  min-width: 0;
  padding-left: calc(10px + var(--toc-depth) * 12px);
  border-radius: 5px;
  transition: background-color 120ms ease;

  &::before {
    position: absolute;
    top: 7px;
    bottom: 7px;
    left: 0;
    width: 2px;
    border-radius: 2px;
    background: transparent;
    content: "";
    transition: background-color 120ms ease;
  }

  &:hover {
    background: var(--color-interactive-hover);
  }

  &.active {
    background: var(--color-interactive-hover);

    &::before {
      background: var(--color-accent);
    }
  }
}

.toc-link {
  display: block;
  overflow: hidden;
  padding: 7px 9px 7px 0;
  color: var(--color-text-secondary);
  font-size: var(--font-size-sm);
  font-weight: var(--font-weight-regular);
  line-height: var(--line-height-ui);
  text-decoration: none;
  text-overflow: ellipsis;
  overflow-wrap: anywhere;
  transition: color 120ms ease;

  &:hover {
    color: var(--color-text-primary);
  }

  .toc-item-root & {
    font-weight: var(--font-weight-medium);
  }

  .toc-item.active &,
  .toc-item.active &:hover {
    color: var(--color-text-link);
    font-weight: var(--font-weight-semibold);
  }
}
</style>
