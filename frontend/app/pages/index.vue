<script setup lang="ts">
import type { ApiPageResponse } from "~/types/api";
import type { Post } from "~/types/post";

const page = ref<number>(1);
const pageSize = ref<number>(10);

const { data } = await useApiFetch<ApiPageResponse<Post>>("/posts", {
  method: "get",
  query: {
    page,
    pageSize,
  },
});

const posts = computed(() => data.value?.data.list ?? []);
const total = computed(() => data.value?.data.total ?? posts.value.length);

watch(page, () => {
  scrollTo({
    left: 0,
    top: window.innerHeight,
    behavior: "smooth",
  } as ScrollToOptions);
});
</script>

<template>
  <div>
    <WelcomePanel />
    <ContentPanel :spacer="false" class="content-panel">
      <div class="post-list">
        <h1 v-if="posts.length > 0" class="title">{{ $ts("post.listTitle") }}</h1>
        <PostCard
          v-for="(post, index) in posts"
          :key="post.id"
          :index="index"
          :cover="post.cover"
          :url="'/blog/' + post.id"
          :title="post.title"
          :date="post.updatedAt"
          :summary="post.summary"
          :read-time-minutes="post.readTimeMinutes"
          :view-count="post.viewCount"
          :categories="post.categories"
          :tags="post.tags"
        />
      </div>
      <BasePagination v-model:page="page" :page-size="pageSize" :total="total">
        <template #default="{ items, select }">
          <nav class="pagination" :aria-label="$ts('pagination.label')">
            <button
              v-for="item in items"
              :key="item.key"
              :disabled="item.disabled"
              :aria-current="item.active ? 'page' : undefined"
              :class="{
                active: item.active,
                'pagination-item': true,
              }"
              @click="select(item)"
            >
              {{ item.label }}
            </button>
          </nav>
        </template>
      </BasePagination>
    </ContentPanel>
  </div>
</template>

<style lang="less" scoped>
.content-panel {
  border-radius: 32px 32px 0 0;
  box-shadow: var(--shadow-lg);
}

.title {
  position: relative;
  color: var(--color-text-primary);
  font-weight: var(--font-weight-semibold);
  letter-spacing: var(--tracking-display);

  &::after {
    position: absolute;
    content: "";
    width: 64px;
    height: 5px;
    left: 0;
    bottom: 0;
    border-radius: 5px;
    background-color: var(--color-accent);
  }
}

.post-list {
  max-width: 880px;
  margin: 0 auto;
  display: grid;
  gap: var(--space-2);
  padding: var(--space-8) var(--space-6) var(--space-12);
  grid-template-columns: 1fr;
}

.pagination {
  margin: 0 auto;
  width: max-content;
}

.pagination-item {
  margin: 0 8px;
  background: var(--color-surface-default);
  min-width: 32px;
  min-height: 32px;
  border-radius: var(--radius-lg);
  border: 1px solid var(--color-border-subtle);
  padding: 8px;
  color: var(--color-text-primary);
  box-shadow: var(--shadow-sm);
  font-family: MapleMono, monospace;
  font-weight: bold;

  &:hover {
    background-color: var(--color-surface-elevated);
  }

  &:active {
    background-color: var(--color-surface-elevated);
  }

  &.active {
    background-color: var(--color-action-primary);
    color: var(--color-action-on-primary);
  }
}
</style>
