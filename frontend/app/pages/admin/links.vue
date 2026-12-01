<script setup lang="ts">
interface Overview {
  total: number;
  normal: number;
  abnormal: number;
  pending: number;
}

const { data } = await useApiFetch<{
  data: Overview;
}>("/links/overview", {
  method: "get",
});

const overview = computed(() => data.value?.data);

const { $ts } = useI18n();
</script>

<template>
  <div class="links">
    <h2>总览</h2>
    <div class="overview">
      <div v-for="(value, key) of overview" :key="key" class="card">
        <div class="data">{{ value }}</div>
        <div class="label">{{ $ts("link.overview." + key) }}</div>
      </div>
    </div>
  </div>
</template>

<style lang="less" scoped>
.links {
  color: var(--color-text-primary);
}

.overview {
  display: grid;
  margin-top: 20px;
  padding: 0 20px;
  grid-template-columns: repeat(auto-fill, minmax(240px, 1fr));
  gap: 20px;
}

.card {
  display: flex;
  flex-direction: column;
  justify-content: space-evenly;
  background: var(--color-surface-default);
  backdrop-filter: blur(var(--blur-surface));
  height: 140px;
  padding: 20px;
  border-radius: var(--radius-lg);
  box-shadow: var(--shadow-sm);
  transition:
    box-shadow 0.2s ease-in-out,
    scale 0.2s ease-in-out;

  .data {
    font-size: var(--font-size-3xl);
    font-weight: 700;
  }

  &:hover {
    scale: 1.03;
    box-shadow: var(--shadow-md);
  }
}
</style>
