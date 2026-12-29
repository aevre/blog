<script setup lang="ts">
interface Props {
  placement?: "left" | "right" | "top" | "bottom";
  size?: string | number;
  maxSize?: string | number;
  closable?: boolean;
  mask?: boolean;
  maskClosable?: boolean;
  closeOnPressEscape?: boolean;
  destroyOnClose?: boolean;
  title?: string;
  zIndex?: number;
}

interface Emit {
  (e: "close"): void;
}

const open = defineModel<boolean>("open", { required: true });

const emit = defineEmits<Emit>();

const slots = defineSlots<{
  default: () => unknown;
  header?: () => unknown;
  footer?: () => unknown;
}>();

const {
  placement = "bottom",
  size = "30%",
  maxSize = "50%",
  closable = false,
  mask = false,
  maskClosable = true,
  closeOnPressEscape = true,
  destroyOnClose = true,
  title = "",
  zIndex = 99999,
} = defineProps<Props>();

const shouldRender = ref(!destroyOnClose || open.value);

const isHorizontal = computed(() => {
  return placement === "left" || placement === "right";
});

const panelStyle = computed(() => {
  const formattedSize = typeof size === "number" ? `${size}px` : size;
  const formattedMaxSize = typeof maxSize === "number" ? `${maxSize}px` : maxSize;
  return isHorizontal.value
    ? { width: formattedSize, height: "100%", maxWidth: formattedMaxSize }
    : { width: "100%", height: formattedSize, maxHeight: formattedMaxSize };
});

const transitionName = computed(() => {
  return `drawer-slide-${placement}`;
});

const closeDrawer = () => {
  open.value = false;
  emit("close");
};

const handleMaskClick = () => {
  if (maskClosable) {
    closeDrawer();
  }
};

const handleKeydown = (event: KeyboardEvent) => {
  if (event.key === "Escape" && closeOnPressEscape) {
    closeDrawer();
  }
};

watch(
  open,
  (visible, _, onCleanup) => {
    if (import.meta.server || !visible) return;
    shouldRender.value = true;
    document.body.style.overflow = "hidden";
    window.addEventListener("keydown", handleKeydown);

    onCleanup(() => {
      document.body.style.overflow = "";
      window.removeEventListener("keydown", handleKeydown);
    });
  },
  { immediate: true },
);

const handleAfterLeave = () => {
  if (destroyOnClose && !open.value) {
    shouldRender.value = false;
  }
};

onBeforeUnmount(() => {
  document.body.style.overflow = "";
  window.removeEventListener("keydown", handleKeydown);
});
</script>

<template>
  <Teleport to="body">
    <div
      v-if="shouldRender"
      :style="{ zIndex }"
      class="drawer-root"
      role="dialog"
      aria-modal="true"
    >
      <transition name="drawer-mask-fade">
        <div v-show="mask && open" class="drawer-mask" @click="handleMaskClick"></div>
      </transition>
      <transition :name="transitionName" appear @after-leave="handleAfterLeave">
        <aside v-show="open" :style="panelStyle" class="drawer-panel" :class="`is-${placement}`">
          <header v-if="title || slots.header || closable" class="drawer-header">
            <slot name="header">
              <h3 class="drawer-title">{{ title }}</h3>
            </slot>
            <button
              v-if="closable"
              type="button"
              class="drawer-close"
              :aria-label="$ts('common.closeDrawer')"
              @click="closeDrawer"
            >
              <Icon name="material-symbols:close" size="24" />
            </button>
          </header>
          <main class="drawer-body">
            <slot />
          </main>
          <footer v-if="slots.footer" class="drawer-footer">
            <slot name="footer" />
          </footer>
        </aside>
      </transition>
    </div>
  </Teleport>
</template>

<style lang="less" scoped>
.drawer-root {
  position: fixed;
  inset: 0;
  pointer-events: none;
}

.drawer-mask {
  position: fixed;
  inset: 0;
  pointer-events: auto;
  background: var(--color-surface-overlay);
  backdrop-filter: blur(var(--blur-surface));
}

.drawer-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 4px 12px;
}

.drawer-title {
  margin: 0;
  font-size: var(--font-size-2xl);
  font-weight: 900;
  color: var(--color-text-primary);
}

.drawer-close {
  border: none;
  background: transparent;
  font-size: 22px;
  line-height: 1;
  color: var(--color-text-muted);
  cursor: pointer;
  padding: 4px 8px;
  border-radius: 6px;
  transition: color 0.1s ease-in-out;
}

.drawer-close:hover {
  color: var(--color-text-disabled);
}

.drawer-panel {
  position: fixed;
  pointer-events: auto;
  color: var(--color-text-primary);
  background: var(--color-surface-elevated);
  backdrop-filter: blur(var(--blur-elevated)) saturate(1.2);
  box-shadow:
    var(--shadow-xl),
    inset 0 0 0 1px var(--color-border-subtle);
  overflow: auto;

  &.is-left {
    left: 0;
    top: 0;
    border-right: 1px solid var(--color-border-subtle);
    border-radius: 0 var(--radius-lg) var(--radius-lg) 0;
  }

  &.is-right {
    right: 0;
    top: 0;
    border-left: 1px solid var(--color-border-subtle);
    border-radius: var(--radius-lg) 0 0 var(--radius-lg);
  }

  &.is-bottom {
    left: 0;
    bottom: 0;
    border-top: 1px solid var(--color-border-subtle);
    border-radius: var(--radius-lg) var(--radius-lg) 0 0;
  }

  &.is-top {
    left: 0;
    top: 0;
    border-bottom: 1px solid var(--color-border-subtle);
    border-radius: 0 0 var(--radius-lg) var(--radius-lg);
  }
}

.drawer-body {
  flex: 1;
  padding: 20px;
  overflow-y: auto;
}

.drawer-footer {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
  padding: 12px 20px;
}

.drawer-mask-fade-enter-active,
.drawer-mask-fade-leave-active {
  transition: opacity 0.25s ease;
}

.drawer-mask-fade-enter-from,
.drawer-mask-fade-leave-to {
  opacity: 0;
}

.drawer-slide-right-enter-active,
.drawer-slide-right-leave-active,
.drawer-slide-left-enter-active,
.drawer-slide-left-leave-active,
.drawer-slide-top-enter-active,
.drawer-slide-top-leave-active,
.drawer-slide-bottom-enter-active,
.drawer-slide-bottom-leave-active {
  transition: transform 0.28s cubic-bezier(0.22, 1, 0.36, 1);
}

.drawer-slide-right-enter-from,
.drawer-slide-right-leave-to {
  transform: translateX(100%);
}

.drawer-slide-left-enter-from,
.drawer-slide-left-leave-to {
  transform: translateX(-100%);
}

.drawer-slide-top-enter-from,
.drawer-slide-top-leave-to {
  transform: translateY(-100%);
}

.drawer-slide-bottom-enter-from,
.drawer-slide-bottom-leave-to {
  transform: translateY(100%);
}
</style>
