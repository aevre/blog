<script setup lang="ts">
import type { PostTaxonomy } from "~/types/post";

interface Props {
  title: string;
  summary?: string;
  cover?: string;
  date?: string;
  url: string;
  readTimeMinutes?: number;
  viewCount?: number;
  categories?: PostTaxonomy[];
  tags?: PostTaxonomy[];
}

const {
  title,
  summary = "",
  cover = "",
  date = "",
  url,
  readTimeMinutes = 0,
  viewCount = 0,
  categories = [],
  tags = [],
} = defineProps<Props>();

const { $ts, $tc, $getLocale } = useI18n();
const updatedAt = computed(() => {
  const value = new Date(date);
  return Number.isNaN(value.getTime())
    ? ""
    : $ts("post.updatedAt", {
        date: new Intl.DateTimeFormat($getLocale() || undefined, {
          dateStyle: "medium",
          timeZone: "UTC",
        }).format(value),
      });
});

const postCardRef = useTemplateRef<HTMLElement>("post-card");
const isVisible = ref(false);

useAddClassOnIntersect(postCardRef, "show");
</script>

<template>
  <article ref="post-card" class="post-card" :class="{ show: isVisible }">
    <NuxtLinkLocale :to="url" class="post-card-link">
      <div class="cover">
        <NuxtImg v-if="cover" :src="cover" alt="" />
        <span v-if="updatedAt" class="date">
          <Icon name="fluent:clock-12-regular" />
          {{ updatedAt }}
        </span>
      </div>
      <div class="details">
        <h2 class="title" :title="title">{{ title }}</h2>
        <p v-if="summary" class="summary">{{ summary }}</p>
        <div class="post-meta">
          <span v-if="categories.length || tags.length" class="taxonomy-list">
            <span v-for="category in categories" :key="category.id" class="category">
              <Icon name="fluent:folder-20-regular" />
              {{ category.name }}
            </span>
            <span v-for="tag in tags" :key="tag.id" class="tag">#{{ tag.name }}</span>
          </span>
          <span class="stats-list">
            <span v-if="readTimeMinutes > 0" class="meta-item">
              <Icon name="fluent:book-clock-20-regular" />
              {{ $ts("post.readTime", { count: readTimeMinutes }) }}
            </span>
            <span class="meta-item">
              <Icon name="fluent:eye-20-regular" />
              {{ $tc("post.views", viewCount) }}
            </span>
          </span>
        </div>
      </div>
    </NuxtLinkLocale>
  </article>
</template>

<style lang="less" scoped>
.post-card {
  width: 100%;
  margin: var(--space-4) 0;
  opacity: 0;
  color: var(--color-text-primary);
  transform: translateY(50px);
  transition:
    opacity 0.5s ease-out,
    transform 0.5s ease-out;

  &.show {
    opacity: 1;
    transform: translateY(0);
  }

  a {
    color: inherit;
  }
}

.post-card-link {
  display: block;
  overflow: hidden;
  width: 100%;
  border-radius: var(--radius-lg);
  background: var(--color-surface-default);
  backdrop-filter: blur(var(--blur-surface));
  border: 1px solid var(--color-border-subtle);
  box-shadow: var(--shadow-sm);
  transition:
    box-shadow var(--duration-normal) var(--ease-standard),
    border-color var(--duration-normal) var(--ease-standard),
    transform var(--duration-normal) var(--ease-standard);
}

.cover {
  position: relative;
  height: 215px;
  overflow: hidden;
  background: var(--color-surface-inset);

  img {
    width: 100%;
    height: 100%;
    object-fit: cover;
    transition: transform var(--duration-slow) var(--ease-standard);
  }
}

.post-card-link:hover {
  box-shadow: var(--shadow-lg);
  border-color: var(--color-nav-accent);
  transform: translateY(-3px);

  .cover img {
    transform: scale(1.04);
  }
}

.date {
  position: absolute;
  top: var(--space-4);
  left: var(--space-4);
  display: inline-flex;
  align-items: center;
  gap: var(--space-1);
  padding: 4px 9px;
  border-radius: var(--radius-sm);
  background: var(--color-surface-elevated);
  backdrop-filter: blur(var(--blur-surface));
  color: var(--color-text-primary);
  font-size: var(--font-size-xs);
}

.title {
  position: relative;
  z-index: 1;
  display: table;
  max-width: 100%;
  margin: calc(-1 * var(--space-4)) 0 var(--space-4);
  padding: 8px 12px;
  border-radius: var(--radius-sm);
  background: var(--color-surface-elevated);
  backdrop-filter: blur(var(--blur-surface));
  font-size: var(--font-size-2xl);
  font-weight: var(--font-weight-semibold);
  line-height: var(--line-height-heading);
  overflow-wrap: anywhere;
}

.details {
  display: flow-root;
  padding: 0 var(--space-4) var(--space-3);
}

.summary {
  display: -webkit-box;
  -webkit-box-orient: vertical;
  -webkit-line-clamp: 2;
  line-clamp: 2;
  overflow: hidden;
  font-size: var(--font-size-sm);
  line-height: var(--line-height-body);
}

.post-meta {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: var(--space-2) var(--space-3);
  margin-top: var(--space-3);
  color: var(--color-text-secondary);
  font-size: var(--font-size-xs);
}

.taxonomy-list,
.stats-list {
  display: inline-flex;
  align-items: center;
  flex-wrap: wrap;
  gap: var(--space-2);
}

.stats-list {
  margin-left: auto;
}

.category,
.tag {
  color: var(--color-text-primary);
  background: var(--color-interactive-hover);
  border-radius: var(--radius-sm);
  padding: 2px 6px;
}

.category {
  display: inline-flex;
  align-items: center;
  gap: var(--space-1);
}

.meta-item {
  display: inline-flex;
  align-items: center;
  gap: var(--space-1);
  white-space: nowrap;
}

@media (width <= 768px) {
  .cover {
    height: 190px;
  }

  .date {
    top: var(--space-2);
    left: var(--space-2);
  }

  .title {
    font-size: var(--font-size-xl);
  }

  .details {
    padding: 0 var(--space-3) var(--space-3);
  }
}
</style>
