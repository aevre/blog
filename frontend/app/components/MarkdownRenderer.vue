<script setup lang="ts">
import "viewerjs/dist/viewer.css";

interface Props {
  content: KeyedVNode[];
}

const { content } = defineProps<Props>();

const containerRef = useTemplateRef("container");

const { update } = useViewer(containerRef);

watch(
  () => content,
  async () => {
    await nextTick();
    update();
  },
  { immediate: true },
);
</script>

<template>
  <div ref="container" class="container">
    <component :is="item" v-for="(item, index) in content" :key="item.key ?? index" />
  </div>
</template>

<style lang="less" scoped>
.container:deep(.img) {
  max-width: 100%;
  margin: 0 auto;
  border-radius: 8px;
  cursor: pointer;
  box-shadow: var(--shadow-md);
  transition:
    transform 0.3s ease,
    box-shadow 0.3s ease;

  &:hover {
    transform: scale(1.02);
    box-shadow: var(--shadow-lg);
  }
}

:deep(em) {
  font-style: italic;
}

:deep(p),
:deep(blockquote),
:deep(ul),
:deep(ol),
:deep(dl),
:deep(table) {
  margin: 12px 0;
}

:deep(h1),
:deep(h2),
:deep(h3),
:deep(h4),
:deep(h5),
:deep(h6) {
  scroll-margin-top: var(--header-height);
  font-weight: var(--font-weight-semibold);
  color: var(--color-text-primary);
  line-height: var(--line-height-heading);
  margin-top: var(--space-8);
  margin-bottom: var(--space-3);
  position: relative;
}

:deep(h1) {
  font-size: var(--font-size-3xl);
  padding-bottom: 6px;

  &::after {
    content: "";
    position: absolute;
    bottom: 0;
    left: 0;
    width: 80px;
    height: 4px;
    background: linear-gradient(90deg, var(--color-accent), transparent);
    border-radius: 2px;
  }
}

:deep(h2) {
  font-size: var(--font-size-2xl);
  padding-bottom: 4px;

  &::after {
    content: "";
    position: absolute;
    bottom: 0;
    left: 0;
    width: 60px;
    height: 3px;
    background: linear-gradient(90deg, var(--color-accent), transparent);
    border-radius: 2px;
  }
}

:deep(h3) {
  font-size: var(--font-size-xl);
}

:deep(h4) {
  font-size: var(--font-size-lg);
  font-weight: var(--font-weight-semibold);
}

:deep(h5) {
  font-size: var(--font-size-base);
  font-weight: var(--font-weight-semibold);
}

:deep(h6) {
  font-size: var(--font-size-sm);
  font-weight: var(--font-weight-semibold);
  color: var(--color-text-secondary);
}

:deep(p) {
  color: var(--color-text-primary);
  overflow-wrap: break-word;
  line-height: var(--line-height-reading);
}

:deep(:not(pre.shiki) > code) {
  display: inline;
  padding: 0.2em 0.45em;
  font-family: var(--font-mono);
  font-size: 0.86em;
  font-weight: 500;
  color: var(--color-code-text);
  background-color: var(--color-code-inline-bg);
  border-radius: 4px;
  line-height: 1.45;
  white-space: break-spaces;
  overflow-wrap: break-word;
}

:deep(table) {
  width: 100%;
  border-collapse: collapse;
  border-radius: var(--radius-md);
  background: var(--color-surface-default);
  overflow: hidden;
  font-size: var(--font-size-sm);
  color: var(--color-text-primary);
  box-shadow: var(--shadow-sm);
}

:deep(thead) {
  background-color: var(--color-surface-elevated);
  color: var(--color-text-primary);
  font-weight: var(--font-weight-semibold);
  font-size: var(--font-size-sm);
}

:deep(thead) th {
  padding: 0.75em 1em;
  text-align: left;
  border-bottom: 2px solid var(--color-border-default);
}

:deep(tbody) tr {
  border-bottom: 1px solid var(--color-border-subtle);
  font-size: var(--font-size-sm);
  transition: background-color var(--duration-normal) var(--ease-standard);
}

:deep(tbody) td {
  padding: 0.65em 1em;
}

:deep(tbody) tr:nth-child(odd) {
  background-color: var(--color-table-row-even);
}

:deep(tbody) tr:hover {
  background-color: var(--color-table-row-hover);
}

:deep(blockquote) {
  border-radius: 8px;
  padding: 16px 20px;
  background: var(--color-surface-default);
  position: relative;
  border-left: none;
  margin: 15px 0;
  box-shadow: var(--shadow-sm);

  &::before {
    display: block;
    position: absolute;
    content: "";
    width: 4px;
    left: 0;
    top: 0;
    height: 100%;
    background: linear-gradient(180deg, var(--color-accent), var(--color-accent-hover));
    border-radius: 2px;
  }
}

:deep(ul),
:deep(ol) {
  margin: 1.2em 0;
  padding-left: 1.5em;
  color: var(--color-text-primary);
  font-size: var(--font-size-base);
  line-height: var(--line-height-reading);
}

:deep(ul li),
:deep(ol li) {
  margin: 4px 0;
  padding-left: 2.5px;
  position: relative;
}

// 无序列表圆点样式
:deep(ul li::marker) {
  color: var(--color-accent);
}

// 有序列表数字样式
:deep(ol li::marker) {
  font-weight: bold;
  color: var(--color-accent);
}

:deep(ul ul),
:deep(ul ol),
:deep(ol ul),
:deep(ol ol) {
  margin-top: 0.5em;
  margin-bottom: 0.5em;
  padding-left: 1.5em;
}

:deep(.contains-task-list) {
  padding-left: 0;
  list-style: none;
}

:deep(mark) {
  padding: 0 5px;
  color: var(--color-text-primary);
  background: var(--color-action-soft);
  border-radius: 4px;
}

:deep(u) {
  text-decoration-line: underline;
  text-decoration-color: var(--color-accent);
  text-underline-offset: 5px;
  text-decoration-thickness: 2px;
}

:deep(a) {
  color: var(--color-text-link);
  text-decoration: none;
  position: relative;
  transition: color 0.2s ease;

  &::after {
    content: "";
    position: absolute;
    bottom: -2px;
    left: 0;
    width: 0;
    height: 2px;
    background: var(--color-accent);
    transition: width var(--duration-normal) var(--ease-standard);
  }

  &:hover::after {
    width: 100%;
  }
}

:deep(hr) {
  border: none;
  height: 1px;
  background: linear-gradient(90deg, transparent, var(--color-border-default), transparent);
  margin: 20px 0;
}
</style>
