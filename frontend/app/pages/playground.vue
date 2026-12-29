<script setup lang="ts">
definePageMeta({
  layout: false,
});

const { $ts } = useI18n();

const createDummyPanel = (titleKey: string) => ({
  setup() {
    return () =>
      h("div", { style: "padding: 10px;" }, [
        h("h3", $ts(titleKey)),
        h("p", $ts("playground.panelDescription", { title: $ts(titleKey) })),
      ]);
  },
});

const toolbar = useToolbar([
  {
    id: "item-1",
    label: "tooltip.backToTop",
    icon: "mingcute:up-line",
    type: "action",
    priority: 100,
    handler: () => window.scrollTo({ top: 0, behavior: "smooth" }),
  },
  {
    id: "item-3",
    label: "tooltip.toc",
    icon: "mingcute:toc-line",
    type: "panel",
    priority: 85,
    component: createDummyPanel("tooltip.toc"),
  },
  {
    id: "item-4",
    label: "playground.fullscreen",
    icon: "mingcute:fullscreen-line",
    type: "action",
    priority: 80,
    handler: () => document.documentElement.requestFullscreen?.(),
  },
  {
    id: "item-5",
    label: "themeControl.dark",
    icon: "mingcute:moon-line",
    type: "action",
    priority: 75,
    handler: () => {
      document.documentElement.classList.toggle("dark");
    },
  },
  {
    id: "item-6",
    label: "playground.searchPosts",
    icon: "mingcute:search-line",
    type: "panel",
    priority: 70,
    component: createDummyPanel("playground.quickSearch"),
  },
  {
    id: "item-7",
    label: "playground.sharePage",
    icon: "mingcute:share-line",
    type: "panel",
    priority: 65,
    component: createDummyPanel("playground.sharePanel"),
    width: 300,
  },
  {
    id: "item-8",
    label: "playground.fontSettings",
    icon: "mingcute:font-size-line",
    type: "panel",
    priority: 60,
    component: createDummyPanel("playground.fontSize"),
  },
  {
    id: "item-9",
    label: "playground.backgroundTheme",
    icon: "mingcute:palette-line",
    type: "panel",
    priority: 55,
    component: createDummyPanel("playground.themeColors"),
  },
  {
    id: "item-12",
    label: "playground.comments",
    icon: "mingcute:message-3-line",
    type: "panel",
    priority: 40,
    component: createDummyPanel("playground.quickComments"),
  },
  {
    id: "item-13",
    label: "playground.history",
    icon: "mingcute:history-line",
    type: "panel",
    priority: 35,
    component: createDummyPanel("playground.browsingHistory"),
  },
  {
    id: "item-14",
    label: "playground.statistics",
    icon: "mingcute:bar-chart-line",
    type: "panel",
    priority: 30,
    component: createDummyPanel("playground.readingStatistics"),
  },
  {
    id: "item-16",
    label: "playground.developerMode",
    icon: "mingcute:code-line",
    type: "action",
    priority: 20,
    handler: () => console.log("Dev Mode"),
  },
  {
    id: "item-17",
    label: "playground.feedback",
    icon: "mingcute:bug-line",
    type: "panel",
    priority: 15,
    component: createDummyPanel("playground.feedbackForm"),
  },
  {
    id: "item-18",
    label: "playground.aboutSite",
    icon: "mingcute:information-line",
    type: "panel",
    priority: 10,
    component: createDummyPanel("page.about"),
  },
  {
    id: "item-19",
    label: "playground.helpCenter",
    icon: "mingcute:question-line",
    type: "action",
    priority: 5,
    handler: () => alert($ts("playground.helpCenter")),
  },
  {
    id: "item-20",
    label: "playground.systemSettings",
    icon: "mingcute:settings-1-line",
    type: "panel",
    priority: 1,
    component: createDummyPanel("playground.globalSettings"),
    width: 360,
  },
] as const);

toolbar.setItems([
  "item-1",
  "item-3",
  "item-4",
  "item-5",
  "item-6",
  "item-7",
  "item-8",
  "item-9",
  "item-12",
  "item-13",
  "item-14",
  "item-16",
  "item-17",
  "item-18",
  "item-19",
  "item-20",
]);

const content = ref("");
const summary = ref("");
const loading = ref(false);

let eventSource: EventSource | null = null;

const closeSSE = () => {
  if (eventSource) {
    eventSource.close();
    eventSource = null;
  }
};

const summarize = async () => {
  if (!content.value.trim()) {
    return;
  }

  closeSSE();

  summary.value = "";
  loading.value = true;

  try {
    const data = await $fetch<{
      sessionId: string;
    }>("/api/v1/model/summarize", {
      method: "POST",
      body: {
        content: content.value,
      },
    });

    console.log("session:", data.sessionId);

    eventSource = new EventSource(`/api/v1/model/summarize/${data.sessionId}`);

    eventSource.onopen = () => {
      console.log("SSE connected");
    };

    eventSource.onmessage = (event) => {
      console.log("message:", event.data);
      summary.value += event.data;
    };

    eventSource.addEventListener("done", () => {
      console.log("SSE done");
      loading.value = false;
      closeSSE();
    });

    eventSource.onerror = (err) => {
      console.error("SSE error:", err);
      loading.value = false;
      closeSSE();
    };
  } catch (err) {
    console.error("summarize error:", err);
    loading.value = false;
  }
};

onBeforeUnmount(() => {
  closeSSE();
});

const drawerOpen = ref(false);
</script>

<template>
  <div class="container">
    <BaseDrawer v-model:open="drawerOpen" />
    <button @click="drawerOpen = !drawerOpen">{{ $ts("playground.openDrawer") }}</button>
    <textarea
      v-model="content"
      class="content-input"
      :placeholder="$ts('playground.summaryPlaceholder')"
    />

    <button class="submit-btn" :disabled="loading" @click="summarize">
      {{ $ts(loading ? "playground.summarizing" : "playground.summarize") }}
    </button>

    <div class="summary">
      {{ summary }}
    </div>
  </div>
</template>

<style scoped lang="less">
.container {
  width: 100%;
  min-height: 100vh;
  padding: 40px;
  color: var(--color-text-primary);
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.content-input {
  width: 100%;
  min-height: 240px;
  padding: 12px;
  resize: vertical;
}

.submit-btn {
  width: 120px;
  height: 40px;
}

.summary {
  white-space: pre-wrap;
  text-align: left;
  padding: 16px;
  border: 1px solid var(--color-border-default);
  min-height: 120px;
}
</style>
