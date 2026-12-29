<script setup lang="ts">
import { ImageViewer } from "#components";
import type { DataTableColumn } from "~/components/DataView/types";
import type { ApiPageResponse } from "~/types/api";
import type { PostAdminMeta } from "~/types/post";

const { $tc, $ts } = useI18n();

const searchQuery = ref("");
const currentPage = ref(1);
const pageSize = ref(20);

const { data, pending, refresh } = await useApiFetch<ApiPageResponse<PostAdminMeta>>(
  "/admin/posts",
  {
    baseURL: "/api",
    query: {
      page: currentPage,
      pageSize,
      search: searchQuery,
    },
  },
);

watch(pending, () => {
  console.log(pending.value);
});

const posts = computed(() => data.value?.data?.list ?? []);
const total = computed(() => data.value?.data?.total ?? 0);
const totalPages = computed(() => Math.ceil(total.value / pageSize.value));

function onSearch() {
  currentPage.value = 1;
  refresh();
}

function changePage(page: number) {
  currentPage.value = page;
  refresh();
}

// async function deletePost(id: number) {
//   try {
//     await del(`/admin/posts/${id}`);
//     message.success("文章已删除");
//     refresh();
//   } catch {
//     message.error("删除失败");
//   }
// }

const columns = computed<DataTableColumn<PostAdminMeta, "actions">[]>(() => [
  {
    key: "id",
    title: "ID",
    width: "35px",
  },
  {
    key: "cover",
    title: $ts("admin.posts.cover"),
    width: "80px",
  },
  {
    key: "title",
    title: $ts("admin.posts.postTitle"),
  },
  {
    key: "status",
    title: $ts("admin.posts.status"),
  },
  {
    key: "actions",
    title: $ts("common.actions"),
  },
]);
</script>

<template>
  <div class="posts-page">
    <div class="sticky-area">
      <header class="page-header">
        <div class="header-left">
          <h1 class="page-title">{{ $ts("admin.posts.title") }}</h1>
          <span class="post-count">{{ $tc("admin.posts.total", total) }}</span>
        </div>
        <NuxtLinkLocale :to="'/admin/posts/edit'" class="create-btn">
          <Icon name="mdi:plus" size="18" />
          {{ $ts("admin.posts.create") }}
        </NuxtLinkLocale>
      </header>

      <div class="search-bar">
        <div class="search-input-wrapper">
          <Icon name="material-symbols:search" size="18" class="search-icon" />
          <input
            v-model="searchQuery"
            class="search-input"
            :placeholder="$ts('admin.posts.search')"
            @input="onSearch"
          />
        </div>
      </div>
    </div>

    <div class="table-wrapper">
      <DataViewTable :columns="columns" :data="posts" row-key="id">
        <template #cell-cover="{ row }">
          <ImageViewer
            :src="row.cover"
            style="width: 56px; height: 40px; object-fit: cover; border-radius: 4px; display: block"
          />
        </template>
        <template #cell-status="{ row }">
          <span :class="`status-tag status-tag-${row.status}`">
            {{ $ts(`admin.posts.statused.${row.status}`) }}
          </span>
        </template>
        <template #cell-actions="{ row }">
          <button
            @click="
              () => {
                navigateTo($localePath(`/admin/posts/edit/${row.id}`));
              }
            "
          >
            {{ $ts("common.edit") }}
          </button>
        </template>
      </DataViewTable>
    </div>

    <div v-if="totalPages > 1" class="pagination">
      <button
        class="page-btn"
        :aria-label="$ts('pagination.previous')"
        :disabled="currentPage <= 1"
        @click="changePage(currentPage - 1)"
      >
        <Icon name="mingcute:left-line" size="16" />
      </button>
      <template v-for="page in totalPages" :key="page">
        <button
          v-if="page === 1 || page === totalPages || Math.abs(page - currentPage) <= 2"
          class="page-btn"
          :class="{ active: page === currentPage }"
          @click="changePage(page)"
        >
          {{ page }}
        </button>
        <span v-else-if="page === currentPage - 3 || page === currentPage + 3" class="page-ellipsis"
          >...</span
        >
      </template>
      <button
        class="page-btn"
        :aria-label="$ts('pagination.next')"
        :disabled="currentPage >= totalPages"
        @click="changePage(currentPage + 1)"
      >
        <Icon name="mingcute:right-line" size="16" />
      </button>
    </div>
  </div>
</template>

<style lang="less" scoped>
.posts-page {
  padding: 0 24px;
  color: var(--color-text-primary);
}

.sticky-area {
  position: sticky;
  top: 0;
  z-index: var(--z-sticky);
  background: var(--color-surface-elevated);
  backdrop-filter: blur(var(--blur-elevated));
  padding-top: 24px;
  padding-bottom: 20px;
}

.page-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 20px;

  .header-left {
    display: flex;
    align-items: center;
    gap: 12px;
  }

  .page-title {
    font-size: var(--font-size-2xl);
    font-weight: var(--font-weight-semibold);
    margin: 0;
  }

  .post-count {
    font-size: var(--font-size-sm);
    color: var(--color-text-secondary);
    background: var(--color-surface-default);
    padding: 2px 10px;
    border-radius: 6px;
  }

  .create-btn {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    height: 36px;
    padding: 0 16px;
    background: var(--color-action-primary);
    color: var(--color-action-on-primary);
    border-radius: var(--radius-md);
    font-size: var(--font-size-sm);
    font-weight: var(--font-weight-medium);
    text-decoration: none;
    transition: background-color var(--duration-normal) var(--ease-standard);

    &:hover {
      background: var(--color-action-primary-hover);
      color: var(--color-action-on-primary-hover);
    }
  }
}

.search-bar {
  margin-bottom: 0;

  .search-input-wrapper {
    display: flex;
    align-items: center;
    gap: 8px;
    max-width: 360px;
    padding: 8px 12px;
    border: 1px solid var(--color-border-default);
    border-radius: var(--radius-md);
    background: var(--color-surface-default);
    transition: border-color var(--duration-normal) var(--ease-standard);

    &:focus-within {
      border-color: var(--color-border-focus);
    }

    &:has(.search-input:focus-visible) {
      box-shadow: 0 0 0 3px var(--color-focus-ring);
    }
  }

  .search-icon {
    flex-shrink: 0;
    color: var(--color-text-secondary);
  }

  .search-input {
    flex: 1;
    border: none;
    outline: none;
    background: transparent;
    color: var(--color-text-primary);
    font-size: var(--font-size-sm);
    font-family: inherit;

    &::placeholder {
      color: var(--color-text-tertiary);
    }
  }
}

.table-wrapper {
  overflow: auto;
  max-height: calc(100vh - 240px);
  border: 1px solid var(--color-border-default);
  border-radius: var(--radius-lg);
  background: var(--color-surface-default);
  backdrop-filter: blur(var(--blur-surface));

  :deep(.table-header) {
    position: sticky;
    top: 0;
    z-index: 1;
  }
}

.post-table {
  width: 100%;
  border-collapse: collapse;
  font-size: var(--font-size-sm);

  th {
    text-align: left;
    padding: 12px 16px;
    font-weight: 600;
    color: var(--color-text-secondary);
    border-bottom: 1px solid var(--color-border-default);
    font-size: var(--font-size-xs);
    text-transform: uppercase;
    letter-spacing: 0.05em;
    white-space: nowrap;
  }

  td {
    padding: 12px 16px;
    border-bottom: 1px solid var(--color-border-default);
    vertical-align: middle;
  }

  tr:last-child td {
    border-bottom: none;
  }

  tr:hover {
    background: var(--color-interactive-hover);
  }
}

.col-title {
  min-width: 200px;

  .title-text {
    display: -webkit-box;
    -webkit-box-orient: vertical;
    -webkit-line-clamp: 1;
    line-clamp: 1;
    overflow: hidden;
    font-weight: 500;
  }
}

.col-status {
  width: 80px;
}

.status-badge {
  display: inline-flex;
  padding: 2px 10px;
  border-radius: 999px;
  font-size: var(--font-size-xs);
  font-weight: var(--font-weight-medium);

  &.published {
    background: var(--color-status-success-bg);
    color: var(--color-status-success);
  }

  &.draft {
    background: var(--color-status-warning-bg);
    color: var(--color-status-warning);
  }
}

.col-views {
  width: 60px;
  text-align: center;
  color: var(--color-text-secondary);
}

.col-date {
  width: 100px;
  color: var(--color-text-secondary);
  font-size: var(--font-size-sm);
  white-space: nowrap;
}

.col-actions {
  width: 80px;
  text-align: right;
}

.action-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 32px;
  height: 32px;
  border: none;
  border-radius: 6px;
  cursor: pointer;
  color: var(--color-text-secondary);
  background: transparent;
  transition:
    background 0.15s,
    color 0.15s;

  &:hover {
    background: var(--color-interactive-hover);
  }

  &.edit-btn:hover {
    color: var(--color-text-link);
  }

  &.delete-btn:hover {
    color: var(--color-status-danger);
  }
}

:deep(.status-tag) {
  padding: 2px 8px;
  display: inline-block;
  border-radius: var(--radius-lg);
  background: var(--color-text-tertiary);
  color: var(--color-text-primary);
  font-size: 14px;

  &-published {
    background: var(--color-status-success);
  }

  &-draft {
    background: var(--color-status-warning);
  }
}

.pagination {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  position: sticky;
  bottom: 0;
  z-index: var(--z-sticky);
  background: var(--color-surface-elevated);
  backdrop-filter: blur(var(--blur-elevated));
  padding: 16px 0 24px;

  .page-btn {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    min-width: 32px;
    height: 32px;
    padding: 0 8px;
    border: 1px solid var(--color-border-default);
    border-radius: 6px;
    background: var(--color-surface-default);
    color: var(--color-text-primary);
    font-size: var(--font-size-sm);
    cursor: pointer;
    transition:
      border-color 0.2s,
      background 0.2s;

    &:hover:not(:disabled) {
      border-color: var(--color-border-focus);
    }

    &.active {
      background: var(--color-action-primary);
      color: var(--color-action-on-primary);
      border-color: var(--color-action-primary);
    }

    &:disabled {
      opacity: 0.4;
      cursor: not-allowed;
    }
  }

  .page-ellipsis {
    color: var(--color-text-tertiary);
    padding: 0 4px;
  }
}
</style>
