<script setup lang="ts">
import type { FriendLink } from "~/types/link";
import type { ApiListResponse } from "~/types/api";

const { $ts } = useI18n();
useHead(() => ({
  title: $ts("page.links"),
}));

const { data } = await useApiFetch<ApiListResponse<FriendLink>>("/links", {
  method: "get",
});

const links = computed(() => data.value?.data);

const friendLinkFormisShow = ref(false);
const handleShow = () => {
  friendLinkFormisShow.value = true;
};

const linkCards = useTemplateRef("linkCards");

useAddClassOnIntersect(linkCards, "is-visible");
</script>

<template>
  <ContentPanel style="min-height: 100vh">
    <article class="links-page">
      <h1 class="title">{{ $ts("friendLink.title") }}</h1>
      <div class="submit-link-tips">
        {{ $ts("friendLink.requirements.intro") }}
        <ul>
          <li>{{ $ts("friendLink.requirements.reciprocalLink") }}</li>
          <li>{{ $ts("friendLink.requirements.https") }}</li>
          <li>{{ $ts("friendLink.requirements.content") }}</li>
          <li>{{ $ts("friendLink.requirements.removal") }}</li>
          <li>{{ $ts("friendLink.requirements.review") }}</li>
        </ul>
        <button class="submit-link-button" @click="handleShow">
          {{ $ts("friendLink.requestLink") }}
        </button>
      </div>
      <li class="links">
        <ul v-for="link in links" :key="link.id" ref="linkCards">
          <BaseCard class="link-card">
            <a :href="link.url" target="_blank">
              <div class="avatar">
                <img :src="link.avatar" alt="" />
              </div>
              <div class="description-container">
                <p class="name">{{ link.name.trim() }}</p>
                <p class="description">{{ link.description }}</p>
              </div>
            </a>
          </BaseCard>
        </ul>
      </li>
    </article>
    <FriendLinkForm v-model:show="friendLinkFormisShow" />
  </ContentPanel>
</template>

<style lang="less" scoped>
.links-page {
  padding: var(--layout-page-gutter);
  max-width: var(--layout-page-max);
  margin: 0 auto;
}

.title {
  text-align: center;
  color: var(--color-text-primary);
  display: block;
  height: 130px;
  line-height: 130px;
  font-size: var(--font-size-3xl);
  font-weight: var(--font-weight-semibold);
}

.submit-link-tips {
  position: relative;
  background: var(--color-surface-default);
  backdrop-filter: blur(var(--blur-surface));
  border-radius: 10px;
  box-shadow: var(--shadow-sm);
  padding: 20px;
  color: var(--color-text-primary);

  li {
    list-style: none;
    padding-left: 20px;
  }

  .submit-link-button {
    display: block;
    position: relative;
    margin-left: auto;
    min-width: 100px;
    padding: 0 15px;
    min-height: 30px;
    background: var(--color-action-primary);
    color: var(--color-action-on-primary);
    border-radius: var(--radius-sm);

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

.links {
  width: 100%;
  display: grid;
  gap: var(--space-6);
  margin-top: var(--space-6);
  grid-template-columns: repeat(auto-fill, minmax(200px, 1fr));
}

.link-card {
  a {
    display: block;
    height: 100%;
    width: 100%;
    padding: 20px;
  }
}

.is-visible {
  animation: fade-in-up 1s ease-in-out;
}

.avatar {
  width: 100%;
  height: 60px;
  display: flex;
  justify-content: center;
  align-items: center;

  img {
    height: 60px;
    width: 60px;
    object-fit: cover;
    border-radius: 50%;
    border: 2px solid var(--color-border-default);
  }
}

.name {
  text-align: center;
  font-size: var(--font-size-xl);
  line-height: var(--line-height-heading);
}

.description-container {
  height: 110px;
}

.description {
  overflow: hidden;
  text-overflow: ellipsis;
  display: -webkit-box;
  -webkit-box-orient: vertical;
  line-clamp: 3;
  -webkit-line-clamp: 3;
  color: var(--color-text-secondary);
  font-size: var(--font-size-sm);
  line-height: var(--line-height-body);
}
</style>
