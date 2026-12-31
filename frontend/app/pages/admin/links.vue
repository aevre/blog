<script setup lang="ts">
import type { DataTableColumn } from "~/components/DataView/types";
import type { ApiListResponse } from "~/types/api";
import type { AdminFriendLink, LinkReviewStatus } from "~/types/link";

const { data, refresh } = await useApiFetch<ApiListResponse<AdminFriendLink>>("/admin/links");
const links = computed(() => data.value?.data ?? []);
const message = useMessage();
const { $ts } = useI18n();

const { $api } = useNuxtApp();

definePageMeta({ layout: false });

const tabs = ["all", "pending", "approved", "rejected"] as const;
const currentTab = ref<"all" | LinkReviewStatus>("all");
const keyword = ref("");
const drawerOpen = ref(false);
const editing = ref<AdminFriendLink | null>(null);
const form = reactive({
  name: "",
  url: "",
  description: "",
  avatar: "",
  sortOrder: 0,
  categoryId: undefined,
});

const filteredLinks = computed(() =>
  links.value
    .filter((link) => currentTab.value === "all" || link.reviewStatus === currentTab.value)
    .filter(
      (link) =>
        !keyword.value ||
        `${link.name} ${link.url}`.toLowerCase().includes(keyword.value.toLowerCase()),
    )
    .sort((a, b) => a.sortOrder - b.sortOrder || a.id - b.id),
);

const getTabCount = (key: (typeof tabs)[number]) =>
  key === "all"
    ? links.value.length
    : links.value.filter((link) => link.reviewStatus === key).length;

function openDrawer(link?: AdminFriendLink) {
  editing.value = link ?? null;
  Object.assign(
    form,
    link
      ? {
          name: link.name,
          url: link.url,
          description: link.description ?? "",
          avatar: link.avatar ?? "",
          sortOrder: link.sortOrder,
          categoryId: link.categoryId,
        }
      : { name: "", url: "", description: "", avatar: "", sortOrder: 0, categoryId: null },
  );
  drawerOpen.value = true;
}

async function saveLink() {
  let url = "/links";
  let method: "post" | "patch" = "post";
  let successKey: "admin.links.created" | "admin.links.updated" = "admin.links.created";
  if (editing.value) {
    url = `/admin/links/${editing.value.id}`;
    method = "patch";
    successKey = "admin.links.updated";
  }
  try {
    await $api(url, {
      method: method,
      body: { ...form, version: editing.value?.version ?? null },
    });
    message.success($ts(successKey));
    drawerOpen.value = false;
    await refresh();
  } catch {
    message.error($ts("admin.links.saveFailed"));
  }
}

async function reviewLink(link: AdminFriendLink, decision: "approved" | "rejected") {
  const reason =
    decision === "rejected" ? (window.prompt($ts("admin.links.rejectionPrompt")) ?? "") : "";
  if (decision === "rejected" && !reason.trim()) return;
  try {
    await useApiFetch(`/admin/links/${link.id}/review`, {
      method: "post",
      body: { version: link.version, decision, reason },
    });
    message.success(
      $ts(decision === "approved" ? "admin.links.linkApproved" : "admin.links.linkRejected"),
    );
    await refresh();
  } catch {
    message.error($ts("admin.links.reviewFailed"));
  }
}

async function deleteLink(link: AdminFriendLink) {
  if (!window.confirm($ts("admin.links.deleteConfirm", { name: link.name }))) return;
  try {
    await useApiFetch(`/admin/links/${link.id}`, {
      method: "delete",
      body: { version: link.version },
    });
    message.success($ts("admin.links.deleted"));
    await refresh();
  } catch {
    message.error($ts("admin.links.deleteFailed"));
  }
}

const columns = computed<DataTableColumn<AdminFriendLink, "actions">[]>(() => [
  { key: "name", title: $ts("admin.links.site") },
  {
    key: "url",
    title: $ts("admin.links.url"),
  },
  {
    key: "status",
    title: $ts("admin.links.status"),
    nowrap: true,
  },
  {
    key: "reviewStatus",
    title: $ts("admin.links.reviewStatus"),
    nowrap: true,
  },
  {
    key: "submitterID",
    title: $ts("admin.links.submitter"),
    nowrap: true,
  },
  {
    key: "sortOrder",
    title: $ts("admin.links.sortOrder"),
    nowrap: true,
  },
  {
    key: "actions",
    title: $ts("common.actions"),
    width: "220px",
    nowrap: true,
  },
]);
</script>

<template>
  <NuxtLayout name="admin-layout">
    <template #header-action>
      <button class="create-btn" type="button" @click="openDrawer()">
        <Icon name="akar-icons:plus" :size="16" /> {{ $ts("admin.links.create") }}
      </button>
    </template>

    <section class="links-page">
      <header class="page-heading">
        <div>
          <h1>{{ $ts("admin.links.title") }}</h1>
          <p>{{ $ts("admin.links.description") }}</p>
        </div>
        <span class="total-count">{{ $ts("admin.links.total", { count: links.length }) }}</span>
      </header>

      <div class="tabs">
        <button
          v-for="tab in tabs"
          :key="tab"
          type="button"
          :class="{ active: currentTab === tab }"
          @click="currentTab = tab"
        >
          {{ $ts(`admin.links.review.${tab}`) }} <span>{{ getTabCount(tab) }}</span>
        </button>
      </div>

      <div class="filter-row">
        <BaseInput v-model="keyword" :placeholder="$ts('admin.links.search')" />
      </div>

      <DataView :data="filteredLinks" :columns="columns" row-key="id" mode="auto" :breakpoint="800">
        <template #cell-url="{ row }">
          <a :href="row.url" target="_blank" rel="noopener noreferrer">{{ row.url }}</a>
        </template>
        <template #cell-status="{ row }">
          {{ $ts(`admin.links.operationStatus.${row.status}`) }}
        </template>
        <template #cell-reviewStatus="{ row }">
          {{ $ts(`admin.links.review.${row.reviewStatus}`) }}
        </template>
        <template #cell-actions="{ row }">
          <div class="actions">
            <template v-if="row.reviewStatus === 'pending'">
              <button class="approve" @click="reviewLink(row, 'approved')">
                {{ $ts("admin.links.approve") }}
              </button>

              <button class="reject" @click="reviewLink(row, 'rejected')">
                {{ $ts("admin.links.reject") }}
              </button>
            </template>

            <button @click="openDrawer(row)">
              {{ $ts("common.edit") }}
            </button>

            <button class="reject" @click="deleteLink(row)">
              {{ $ts("common.delete") }}
            </button>
          </div>
        </template>
        <template #card="{ row }">
          <DataViewCard class="link-card" :bordered="true">
            <div class="link-card-heading">
              <strong>{{ row.name }}</strong>
              <span class="link-card-status">{{
                $ts(`admin.links.review.${row.reviewStatus}`)
              }}</span>
            </div>
            <a :href="row.url" target="_blank" rel="noopener noreferrer" class="link-card-url">
              {{ row.url }}
            </a>
            <dl class="link-card-meta">
              <div>
                <dt>{{ $ts("admin.links.status") }}</dt>
                <dd>{{ $ts(`admin.links.operationStatus.${row.status}`) }}</dd>
              </div>
              <div>
                <dt>{{ $ts("admin.links.submitter") }}</dt>
                <dd>{{ row.submitterID }}</dd>
              </div>
              <div>
                <dt>{{ $ts("admin.links.sortOrder") }}</dt>
                <dd>{{ row.sortOrder }}</dd>
              </div>
            </dl>
            <template #footer>
              <div class="actions">
                <template v-if="row.reviewStatus === 'pending'">
                  <button class="approve" @click="reviewLink(row, 'approved')">
                    {{ $ts("admin.links.approve") }}
                  </button>
                  <button class="reject" @click="reviewLink(row, 'rejected')">
                    {{ $ts("admin.links.reject") }}
                  </button>
                </template>
                <button @click="openDrawer(row)">{{ $ts("common.edit") }}</button>
                <button class="reject" @click="deleteLink(row)">{{ $ts("common.delete") }}</button>
              </div>
            </template>
          </DataViewCard>
        </template>
      </DataView>

      <BaseDrawer
        v-model:open="drawerOpen"
        placement="right"
        :z-index="50"
        size="min(90vw, 500px)"
        max-size="100vw"
        :title="$ts(editing ? 'admin.links.edit' : 'admin.links.create')"
        closable
        mask
        mask-closable
      >
        <form class="edit-form" @submit.prevent="saveLink">
          <label>{{ $ts("admin.links.name") }}<BaseInput v-model="form.name" /></label>
          <label>{{ $ts("admin.links.siteUrl") }}<BaseInput v-model="form.url" /></label>
          <label>{{ $ts("admin.links.avatar") }}<BaseInput v-model="form.avatar" /></label>
          <label
            >{{ $ts("admin.links.siteDescription")
            }}<textarea v-model="form.description" rows="3" />
          </label>
          <label
            >{{ $ts("admin.links.categoryId") }}<BaseInput v-model="form.categoryId" type="number"
          /></label>
          <label
            >{{ $ts("admin.links.sortOrder") }}<BaseInput v-model="form.sortOrder" type="number"
          /></label>
          <div class="form-actions">
            <button type="button" @click="drawerOpen = false">{{ $ts("common.cancel") }}</button>
            <button class="create-btn" type="submit">{{ $ts("common.save") }}</button>
          </div>
        </form>
      </BaseDrawer>
    </section>
  </NuxtLayout>
</template>

<style lang="less" scoped>
.links-page {
  max-width: 1280px;
  margin: 0 auto;
  padding: 16px;
  color: var(--color-text-primary);
}

.page-heading {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;

  h1 {
    margin: 0;
    font-size: var(--font-size-2xl);
  }

  p {
    margin: 6px 0 0;
    color: var(--color-text-secondary);
    font-size: var(--font-size-sm);
  }
}

.total-count {
  color: var(--color-text-secondary);
  font-size: var(--font-size-sm);
}

.create-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  height: 36px;
  padding: 0 14px;
  border-radius: var(--radius-md);
  background: var(--color-action-primary);
  color: var(--color-action-on-primary);
  font-size: var(--font-size-sm);
}

.tabs {
  display: flex;
  gap: 8px;
  overflow-x: auto;
  margin-bottom: 14px;

  button {
    flex: 0 0 auto;
    padding: 8px 12px;
    border: 1px solid var(--color-border-default);
    border-radius: var(--radius-md);
    background: var(--color-surface-default);
    color: var(--color-text-secondary);

    &.active {
      color: var(--color-text-primary);
      border-color: var(--color-border-focus);
    }

    span {
      margin-left: 6px;
    }
  }
}

.filter-row {
  max-width: 360px;
  margin-bottom: 14px;
}

.link-card {
  gap: 12px;
}

.link-card-heading {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;

  .link-card-status {
    color: var(--color-text-secondary);
    font-size: var(--font-size-xs);
  }
}

.link-card-url {
  overflow: hidden;
  color: var(--color-text-link);
  text-overflow: ellipsis;
  white-space: nowrap;
}

.link-card-meta {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 12px;
  margin: 0;

  div {
    min-width: 0;
  }

  dt {
    color: var(--color-text-secondary);
    font-size: var(--font-size-xs);
  }

  dd {
    margin: 4px 0 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
}

.actions {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;

  button {
    color: var(--color-text-link);
    background: none;
  }

  .approve {
    color: var(--color-status-success);
  }

  .reject {
    color: var(--color-status-danger);
  }
}

.table-card {
  overflow: hidden;
}

.edit-form {
  display: flex;
  flex-direction: column;
  gap: 16px;

  label {
    display: flex;
    flex-direction: column;
    gap: 6px;
    color: var(--color-text-secondary);
    font-size: var(--font-size-sm);
  }

  textarea {
    padding: 10px;
    border: 1px solid var(--color-border-default);
    border-radius: var(--radius-md);
    background: var(--color-surface-default);
    color: var(--color-text-primary);
    font: inherit;
  }
}

.form-actions {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
  margin-top: auto;
}

@media (width > 700px) {
  .links-page {
    padding: 8px;
  }
}
</style>
