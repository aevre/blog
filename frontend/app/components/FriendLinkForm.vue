<script setup lang="ts">
import { onClickOutside } from "@vueuse/core";

/**
 * v-model:show 由父组件控制弹窗显隐
 */
const show = defineModel<boolean>("show", { default: false });

/**
 * 点击外部关闭
 */
const contentCard = useTemplateRef<HTMLDivElement>("content");
onMounted(() => {
  onClickOutside(contentCard, () => {
    show.value = false;
  });
});

watch(show, () => {
  if (show.value) {
    document.body.style.overflow = "hidden";
  } else {
    document.body.style.overflow = "";
  }
});

/**
 * 表单数据
 */
interface LinkFormData {
  name: string;
  url: string;
  description: string;
  avatar: string;
}

const form = ref<LinkFormData>({
  name: "",
  url: "",
  description: "",
  avatar: "",
});

const { $ts } = useI18n();
const loading = ref(false);
const errorMsg = ref("");
const successMsg = ref("");

/**
 * 简单校验
 */
function validate() {
  if (!form.value.name.trim()) return $ts("friendLink.validation.nameRequired");
  if (!form.value.url.trim()) return $ts("friendLink.validation.urlRequired");
  try {
    new URL(form.value.url);
  } catch {
    return $ts("friendLink.validation.invalidUrl");
  }
  try {
    new URL(form.value.avatar);
  } catch {
    return $ts("friendLink.validation.invalidLogoUrl");
  }
  return "";
}

const message = useMessage();

async function handleSubmit() {
  errorMsg.value = "";
  successMsg.value = "";
  const err = validate();
  if (err) {
    errorMsg.value = err;
    message.error(err);
    return;
  }
  loading.value = true;
  try {
    await useApiFetch("/links/apply-link", {
      method: "post",
      body: form.value,
    });

    form.value = {
      name: "",
      avatar: "",
      description: "",
      url: "",
    };

    show.value = false;
    message.success($ts("submission.friendLink"));
  } catch (e) {
    console.warn(e);
  } finally {
    loading.value = false;
  }
}
</script>

<template>
  <Teleport to="body">
    <Transition name="friend-link-form">
      <div v-if="show" class="friend-link-form">
        <div ref="content" class="content">
          <form :aria-busy="loading" @submit.prevent="handleSubmit">
            <h2 class="title">{{ $ts("friendLink.requestLink") }}</h2>

            <label class="label">
              <span>{{ $ts("common.siteName") }}</span>
              <input v-model="form.name" type="text" class="input" />
            </label>
            <label class="label">
              <span>{{ $ts("friendLink.siteUrl") }}</span>
              <input v-model="form.url" type="text" placeholder="https://" class="input" />
            </label>
            <label class="label">
              <span>{{ $ts("common.siteDescription") }}</span>
              <input v-model="form.description" type="text" class="input" />
            </label>
            <label class="label">
              <span>{{ $ts("common.siteLogo") }}</span>
              <input v-model="form.avatar" type="text" placeholder="https://" class="input" />
            </label>
            <button type="submit" class="submit-btn" :disabled="loading">
              {{ $ts(loading ? "friendLink.submitting" : "friendLink.submit") }}
            </button>
          </form>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>

<style lang="less" scoped>
.friend-link-form-enter-active,
.friend-link-form-leave-active {
  transition:
    scale var(--duration-slow) var(--ease-standard),
    opacity var(--duration-normal) var(--ease-standard);
}

.friend-link-form-enter-from,
.friend-link-form-leave-to {
  scale: 0.3;
  opacity: 0;
}

.friend-link-form {
  position: fixed;
  inset: 0;
  width: 100%;
  height: 100vh;
  display: flex;
  justify-content: center;
  align-items: center;
  z-index: var(--z-dialog);
  background: var(--color-surface-overlay);
}

.content {
  max-width: 480px;
  width: 95%;
  background: var(--color-surface-elevated);
  backdrop-filter: blur(var(--blur-elevated));
  box-shadow: var(--shadow-lg);
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--radius-lg);
  padding: var(--space-6);
  color: var(--color-text-primary);
}

.title {
  margin-bottom: var(--space-6);
}

.label {
  display: block;
  margin: var(--space-2) 0;
}

.input {
  width: 100%;
  padding: 8px 10px;
  background: var(--color-surface-default);
  color: var(--color-text-primary);
  border: 1px solid var(--color-border-default);
  border-radius: var(--radius-md);
}

.input:focus {
  border-color: var(--color-border-focus);
}

.submit-btn {
  display: block;
  padding: 8px 12px;
  background: var(--color-action-primary);
  color: var(--color-action-on-primary);
  border-radius: var(--radius-md);
  cursor: pointer;
  transition: background-color var(--duration-normal) var(--ease-standard);
  margin-top: 10px;
  margin-left: auto;

  &:hover {
    background-color: var(--color-action-primary-hover);
    color: var(--color-action-on-primary-hover);
  }

  &:active {
    background-color: var(--color-action-primary-active);
    color: var(--color-action-on-primary-active);
  }
}

.submit-btn:disabled {
  opacity: 0.55;
  cursor: not-allowed;
}
</style>
