<script setup lang="ts">
const { mode: selectedMode, setTheme, setPrimaryColor } = useTheme();

const show = defineModel<boolean>("show", { required: true, default: false });

const primaryColorList = [
  "#99a2ff", // periwinkle
  "#7a8b74", // sage
  "#8b7e6b", // warm taupe
  "#7a7a8b", // muted lavender
  "#8b7474", // dusty rose
  "#6b8b8b", // teal
];

const setThemeMode = (event: PointerEvent, nextMode: ThemeMode) => {
  setTheme(nextMode, event.clientX, event.clientY);
};

const colorInput = useTemplateRef<HTMLInputElement>("colorInput");
const colorInputValue = ref("");

const handleColorChange = () => {
  setPrimaryColor(colorInputValue.value);
};

const { $getLocales, $getLocale, $switchLocale, $ts } = useI18n();

const options = computed(() => {
  return $getLocales().map((l) => {
    return { label: l.name as string, value: l.code as string };
  });
});

const localeRef = ref($getLocale());

onMounted(() => {
  watch(localeRef, () => {
    $switchLocale(localeRef.value);
  });
});

const modeIconMap = {
  dark: "streamline-plump-color:moon-stars",
  light: "streamline-plump-color:sun",
  system: "streamline-plump-color:computer-pc-desktop",
};
</script>

<template>
  <div v-if="show" ref="themeControlCard" class="theme-control-card">
    <p class="title">{{ $ts("themeControl.themeMode") }}</p>
    <div class="button-groups">
      <button
        v-for="mode in THEME_MODES"
        :key="mode"
        class="button"
        :class="{
          active: mode === selectedMode,
        }"
        :title="$ts(`themeControl.${mode}`)"
        :aria-pressed="selectedMode === mode"
        @click="(e) => setThemeMode(e, mode)"
      >
        <Icon :name="modeIconMap[mode]" :size="20" />
      </button>
    </div>
    <p class="title">{{ $ts("themeControl.primaryColor") }}</p>
    <div class="color-picker">
      <button
        v-for="item in primaryColorList"
        :key="item"
        class="color-picker-item"
        :style="{ background: item }"
        @click="setPrimaryColor(item)"
      />
      <button class="color-picker-item" @click="colorInput?.click()">+</button>
      <input
        v-show="false"
        ref="colorInput"
        v-model="colorInputValue"
        type="color"
        @change="handleColorChange"
      />
    </div>
    <p class="title">{{ $ts("themeControl.language") }}</p>
    <InputSelect v-model:value="localeRef" :options style="width: 100%" />
  </div>
</template>

<style lang="less" scoped>
.theme-control-card {
  width: 100%;
  max-width: 100%;
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.title {
  font-size: 12px;
  font-family: "Maple Mono", monospace;
  font-weight: 500;
  color: var(--color-text-secondary);
}

.button-groups {
  width: 100%;
  height: 35px;
  display: grid;
  grid-auto-flow: column;
  grid-auto-columns: 1fr;
  gap: 3px;

  .button {
    min-width: 0;
    height: 100%;
    border: none;
    border-radius: var(--radius-md);
    background-color: var(--color-surface-elevated);
    transition:
      background-color 200ms ease,
      color 200ms ease,
      border-radius 200ms ease;
  }

  .button:hover {
    background-color: var(--color-action-soft-hover);
  }

  .button:first-child {
    border-radius: var(--radius-2xl) var(--radius-md) var(--radius-md) var(--radius-2xl);
  }

  .button:last-child {
    border-radius: var(--radius-md) var(--radius-2xl) var(--radius-2xl) var(--radius-md);
  }

  .button:only-child {
    border-radius: var(--radius-xl);
  }

  .button.active {
    border-radius: var(--radius-2xl);
  }

  .button[aria-pressed="true"],
  .button[aria-pressed="true"]:hover {
    background-color: var(--color-action-primary);
    color: var(--color-action-on-primary);
  }
}

.buttons-track {
  width: calc(100% - 10px);
  height: 35px;
  background: var(--color-interactive-hover);
  margin: 0 auto;
  border-radius: 8px;
  position: relative;
  display: flex;
  border: 1px solid var(--color-border-muted);

  &::after {
    content: "";
    position: absolute;
    left: 2px;
    top: 2px;
    width: calc(50% - 3px);
    height: calc(100% - 4px);
    background: var(--color-action-primary);
    z-index: 0;
    border-radius: 6px;
    transition: transform 0.3s ease-in-out;
    box-shadow: var(--shadow-sm);
  }

  &.dark::after {
    transform: translateX(calc(100% - 2px));
  }
}

.buttons-item {
  width: 50%;
  background-color: transparent;
  border: none;
  cursor: pointer;
  font-weight: 600;
  font-size: 13px;
  color: var(--color-text-tertiary);
  display: flex;
  justify-content: center;
  align-items: center;
  gap: 5px;
  position: relative;
  z-index: 1;
  transition: color 0.3s ease;

  &.active {
    color: var(--color-action-on-primary);
  }
}

.color-picker {
  display: grid;
  height: 32px;
  width: calc(100% - 10px);
  margin: 0 auto;
  grid-template-columns: repeat(7, minmax(0, 1fr));
  justify-content: center;
  gap: 6px;
}

.color-picker-item {
  min-width: 0;
  cursor: pointer;
  border: none;
  box-shadow: var(--shadow-md);
  border-radius: 5px;
  background-color: transparent;
}
</style>
