<script setup lang="ts">
import type { ApiListResponse } from "~/types/api";
import type { AdminFriendLink, LinkReviewStatus } from "~/types/link";

const { data, refresh } = await useApiFetch<ApiListResponse<AdminFriendLink>>("/admin/links");
const links = computed(() => data.value?.data ?? []);
const message = useMessage();

const { $api } = useNuxtApp();

definePageMeta({ layout: false });

const tabs: { key: "all" | LinkReviewStatus; label: string }[] = [
  { key: "all", label: "全部友链" },
  { key: "pending", label: "待审核" },
  { key: "approved", label: "已通过" },
  { key: "rejected", label: "已拒绝" },
];
const currentTab = ref<(typeof tabs)[number]["key"]>("all");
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

const getTabCount = (key: (typeof tabs)[number]["key"]) =>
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
  let msg = "友链已创建";
  if (editing.value) {
    url = `/admin/links/${editing.value.id}`;
    method = "patch";
    msg = "友链已更新";
  }
  try {
    await $api(url, {
      method: method,
      body: { ...form, version: editing.value?.version ?? null },
    });
    message.success(msg);
    drawerOpen.value = false;
    await refresh();
  } catch {
    message.error("保存失败，请检查数据或版本号");
  }
}

async function reviewLink(link: AdminFriendLink, decision: "approved" | "rejected") {
  const reason = decision === "rejected" ? (window.prompt("请输入拒绝原因") ?? "") : "";
  if (decision === "rejected" && !reason.trim()) return;
  try {
    await useApiFetch(`/admin/links/${link.id}/review`, {
      method: "post",
      body: { version: link.version, decision, reason },
    });
    message.success(decision === "approved" ? "已通过友链" : "已拒绝友链");
    await refresh();
  } catch {
    message.error("审核失败，请检查版本号");
  }
}

async function deleteLink(link: AdminFriendLink) {
  if (!window.confirm(`确定删除「${link.name}」？`)) return;
  try {
    await useApiFetch(`/admin/links/${link.id}`, {
      method: "delete",
      body: { version: link.version },
    });
    message.success("友链已删除");
    await refresh();
  } catch {
    message.error("删除失败，请检查版本号");
  }
}
</script>

<template>
  <NuxtLayout name="admin-layout">
    <template #header-action>
      <button class="create-btn" type="button" @click="openDrawer()">
        <Icon name="akar-icons:plus" :size="16" /> 新增友链
      </button>
    </template>

    <section class="links-page">
      <header class="page-heading">
        <div>
          <h1>友链管理</h1>
          <p>管理提交的友链、审核状态和展示顺序</p>
        </div>
        <span class="total-count">共 {{ links.length }} 条</span>
      </header>

      <div class="tabs">
        <button
          v-for="tab in tabs"
          :key="tab.key"
          type="button"
          :class="{ active: currentTab === tab.key }"
          @click="currentTab = tab.key"
        >
          {{ tab.label }} <span>{{ getTabCount(tab.key) }}</span>
        </button>
      </div>

      <div class="filter-row">
        <BaseInput v-model="keyword" placeholder="搜索名称或网址" />
      </div>

      <BaseCard class="table-card">
        <BaseTable
          :data="filteredLinks"
          :columns="[
            { key: 'name', title: '站点' },
            {
              key: 'url',
              title: '网址',
              render: (link) =>
                h('a', { href: link.url, target: '_blank', rel: 'noopener noreferrer' }, link.url),
            },
            { key: 'status', title: '运行状态' },
            { key: 'reviewStatus', title: '审核状态' },
            { key: 'submitterID', title: '提交者' },
            { key: 'sortOrder', title: '排序' },
            {
              key: 'actions',
              title: '操作',
              width: '220px',
              render: (link) =>
                h('div', { class: 'actions' }, [
                  ...(link.reviewStatus === 'pending'
                    ? [
                        h(
                          'button',
                          { class: 'approve', onClick: () => reviewLink(link, 'approved') },
                          '通过',
                        ),
                        h(
                          'button',
                          { class: 'reject', onClick: () => reviewLink(link, 'rejected') },
                          '拒绝',
                        ),
                      ]
                    : []),
                  h('button', { onClick: () => openDrawer(link) }, '编辑'),
                  h('button', { class: 'reject', onClick: () => deleteLink(link) }, '删除'),
                ]),
            },
          ]"
        />
      </BaseCard>

      <BaseDrawer
        v-model:open="drawerOpen"
        placement="right"
        :z-index="50"
        size="min(90vw, 500px)"
        max-size="100vw"
        title="编辑友链"
        closable
        mask
        mask-closable
      >
        <form class="edit-form" @submit.prevent="saveLink">
          <label>站点名称<BaseInput v-model="form.name" /></label>
          <label>站点网址<BaseInput v-model="form.url" /></label>
          <label>图标地址<BaseInput v-model="form.avatar" /></label>
          <label>站点简介<textarea v-model="form.description" rows="3" /></label>
          <label>分类 ID<BaseInput v-model="form.categoryId" type="number" /></label>
          <label>排序<BaseInput v-model="form.sortOrder" type="number" /></label>
          <div class="form-actions">
            <button type="button" @click="drawerOpen = false">取消</button>
            <button class="create-btn" type="submit">保存</button>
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

.table-card {
  overflow: hidden;

  :deep(.actions) {
    display: flex;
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

  :deep(.table-card .my-table) {
    min-width: 720px;
  }

  .table-card {
    overflow-x: auto;
  }
}
</style>
