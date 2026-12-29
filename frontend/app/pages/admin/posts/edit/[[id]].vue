<script setup lang="ts">
import { watch } from "vue";
import type { ApiResponse } from "~/types/api";
import type { PostAdminDetail } from "~/types/post";

definePageMeta({
  layout: false,
});

const { $ts, $tc } = useI18n();
const route = useRoute();
const id = computed<number>(() => Number(route.params.id) || -1);

const { data } = await useApiFetch<ApiResponse<PostAdminDetail>>(
  () => (id.value > 0 ? `/admin/posts/${id.value}` : ""),
  {
    immediate: id.value > 0,
    watch: [id],
  },
);

// const { get } = useClientApi();

const content = ref<string>("");
const title = ref<string>("");

watch(
  () => data.value?.data,
  (post) => {
    title.value = post?.title ?? "";
    content.value = post?.content ?? "";
  },
  { immediate: true },
);

// onMounted(async () => {
//   const { data } = await api<ApiResponse<PostAdminDetail>>(`/admin/posts/${id.value}`);
//   content.value = data.content;
//   title.value = data.title;
// });

const charCount = computed(() => content.value.length);

const lineCount = computed(() => {
  const text = content.value ?? "";
  if (!text.trim()) return 0;
  const trimmed = text.replace(/^\n+|\n+$/g, "");
  const mergedEmptyline = trimmed.replace(/\n{3,}/g, "\n\n");
  return mergedEmptyline.split("\n").length;
});
</script>

<template>
  <div>
    <NuxtLayout name="admin-sub-layout">
      <template #actions>
        <div class="editor-header">
          <BaseInput
            v-model="title"
            class="title-input"
            :placeholder="$ts('admin.posts.editor.titlePlaceholder')"
          />
        </div>
      </template>
      <div class="editor-body">
        <Tiptap v-model:content="content" />
      </div>
      <div class="editor-footer">
        <div class="detail">
          <div>
            {{
              $ts("admin.posts.editor.stats", {
                characters: $tc("admin.posts.editor.characters", charCount),
                lines: $tc("admin.posts.editor.lines", lineCount),
              })
            }}
          </div>
        </div>
        <div class="actions">
          <button class="btn trash">{{ $ts("admin.posts.editor.saveDraft") }}</button>
          <button class="btn publish">{{ $ts("admin.posts.editor.publish") }}</button>
        </div>
      </div>
    </NuxtLayout>
  </div>
</template>

<style lang="less" scoped>
.editor-body {
  display: flex;
  width: 100%;
  height: calc(100% - 60px);
  min-height: 0;
  min-width: 0;
  background-color: var(--color-surface-elevated);
  backdrop-filter: blur(var(--blur-surface));
  border-radius: var(--radius-lg);
  overflow-y: auto;
  padding: 20px;
}

.editor {
  width: 100%;
  height: 100%;
}

.editor-header {
  display: flex;
  width: 100%;
  height: 100%;
  justify-content: center;
  margin: 0 auto;
  max-width: 1200px;
}

.title-input {
  height: 100%;
  border: none;
  font-size: var(--font-size-xl);
  width: 100%;

  &:focus-within {
    border: none;
    box-shadow: none;
  }
}

.editor-footer {
  width: 100%;
  height: 50px;
  margin-top: 10px;
  background-color: var(--color-surface-default);
  backdrop-filter: blur(var(--blur-surface));
  border: 1px solid var(--color-border-default);
  border-radius: 8px;
  box-shadow: var(--shadow-md);
  display: flex;
  padding: 0 8px;

  .detail {
    flex-grow: 1;
    line-height: 50px;
    font-size: var(--font-size-sm);
  }

  .actions {
    flex-shrink: 0;
    height: 100%;
    display: flex;
    justify-content: center;
    align-items: center;
    padding: 8px;
    gap: 5px;

    .btn {
      height: 100%;
      padding: 8px;
      line-height: 1;
      border-radius: 8px;
      color: var(--color-text-primary);
      background-color: transparent;
      box-shadow: var(--shadow-sm);
    }

    .trash {
      border: 1px solid var(--color-border-default);
      background-color: var(--color-surface-default);

      &:hover {
        background-color: var(--color-surface-elevated);
      }

      &:active {
        background-color: var(--color-surface-elevated);
      }
    }

    .publish {
      background-color: var(--color-action-primary);
      color: var(--color-action-on-primary);
      box-shadow: var(--shadow-sm);

      &:hover {
        background-color: var(--color-action-primary-hover);
        color: var(--color-action-on-primary-hover);
      }

      &:active {
        background-color: var(--color-action-primary-active);
        color: var(--color-action-on-primary-active);
      }
    }
  }
}
</style>
