<script setup lang="ts">
interface Props {
  id?: string;
  type?: "text" | "password" | "number" | "email" | "tel";
  placeholder?: string;
  disabled?: boolean;
  readonly?: boolean;
}

const value = defineModel<string | number>();

const {
  id = "",
  type: inputType = "text",
  disabled = false,
  placeholder = "",
  readonly = false,
} = defineProps<Props>();

const isPasswordVisible = ref(false);
const currentType = computed(() => {
  if (inputType === "password" && isPasswordVisible.value) {
    return "text";
  }
  return inputType;
});

const togglePasswordVisibility = () => {
  if (disabled || readonly) return;
  isPasswordVisible.value = !isPasswordVisible.value;
};
</script>

<template>
  <div class="input-wrapper">
    <span v-if="$slots.prefix" class="input-prefix">
      <slot name="prefix" />
    </span>
    <input
      :id
      v-model="value"
      class="base-input-field"
      :type="currentType"
      :disabled
      :placeholder
      :readonly
    />
    <div class="input-suffix-group">
      <button
        v-if="inputType === 'password'"
        type="button"
        :aria-label="$ts(isPasswordVisible ? 'baseInput.hidePassword' : 'baseInput.showPassword')"
        class="password-toggle-button"
        :disabled="disabled"
        @click="togglePasswordVisibility"
      >
        <Icon
          :name="isPasswordVisible ? 'weui:eyes-on-filled' : 'weui:eyes-off-filled'"
          class="icon"
        />
      </button>

      <span v-if="$slots.suffix" class="input-suffix">
        <slot name="suffix"></slot>
      </span>
    </div>
  </div>
</template>

<style lang="less" scoped>
.input-wrapper {
  position: relative;
  display: flex;
  align-items: center;
  width: 100%;
  color: inherit;
  border: 1px solid var(--color-border-default);
  border-radius: var(--radius-md);
  transition:
    border-color var(--duration-normal) var(--ease-standard),
    box-shadow var(--duration-normal) var(--ease-standard);

  &:focus-within {
    border-color: var(--color-border-focus);
  }

  &:has(.base-input-field:focus-visible) {
    box-shadow: 0 0 0 3px var(--color-focus-ring);
  }

  &:has(.base-input-field:disabled) {
    color: var(--color-text-disabled);
    background: var(--color-surface-disabled);
    cursor: not-allowed;
  }

  .input-prefix,
  .input-suffix-group {
    display: flex;
    align-items: center;
    padding: 8px 0;
    color: var(--color-text-secondary);
    font-size: 14px;
  }

  .input-prefix {
    padding-left: 10px;
    padding-right: 8px;
  }

  .base-input-field {
    flex-grow: 1;
    border: none;
    outline: none;
    height: 100%;
    font-size: inherit;
    font-weight: inherit;
    padding: 8px;
    margin: 0;
    margin-left: 5px;
    color: inherit;
    background-color: transparent;
  }

  .input-suffix-group {
    padding-right: 10px;
  }

  .password-toggle-button {
    background: none;
    border: none;
    cursor: pointer;
    padding: 0;
    margin-left: 4px;
    margin-right: 4px;
    font-size: 18px;
    line-height: 1;
    transition: color 0.2s;

    .icon {
      color: var(--color-text-secondary);
    }

    &:hover:not(:disabled) .icon {
      color: var(--color-text-link);
    }
  }
}
</style>
