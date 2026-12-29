<script setup lang="ts">
import type { ApiResponse } from "~/types/api";

definePageMeta({ layout: "auth-layout" });

interface InitializeReq {
  username: string;
  email: string;
  password: string;
  confirmPassword: string;
  siteName: string;
  logo: string;
  greeting: string;
  description: string;
}

interface InitializeData {
  initialized: boolean;
}

const form = reactive<InitializeReq>({
  username: "",
  email: "",
  password: "",
  confirmPassword: "",
  siteName: "",
  logo: "",
  greeting: "",
  description: "",
});

const { $ts, $localePath } = useI18n();
const loading = ref(false);
const error = ref("");

const initialize = async () => {
  error.value = "";

  if (form.password !== form.confirmPassword) {
    error.value = $ts("bootstrap.validation.passwordMismatch");
    return;
  }

  loading.value = true;

  try {
    const { data } = await useApiFetch<ApiResponse<InitializeData>>("/bootstrap", {
      method: "post",
      body: form,
    });

    if (!data.value?.data.initialized) {
      error.value = $ts("bootstrap.validation.incomplete");
      return;
    }

    await navigateTo($localePath("/auth/login"));
  } catch (err) {
    console.error(err);
    error.value = $ts("bootstrap.validation.failed");
  } finally {
    loading.value = false;
  }
};
</script>

<template>
  <main class="setup">
    <div class="container">
      <header class="header">
        <div class="title">
          <h1>{{ $ts("bootstrap.title") }}</h1>
          <p>{{ $ts("bootstrap.description") }}</p>
        </div>
      </header>

      <form class="form" @submit.prevent="initialize">
        <section class="form-card">
          <header class="form-card-header">
            <div>
              <h2>{{ $ts("bootstrap.admin.title") }}</h2>
              <p>{{ $ts("bootstrap.admin.description") }}</p>
            </div>
          </header>

          <div class="form-grid">
            <div class="field">
              <label for="username">{{ $ts("bootstrap.username") }}</label>

              <input
                id="username"
                v-model="form.username"
                name="username"
                type="text"
                autocomplete="username"
                minlength="3"
                maxlength="32"
                required
              />

              <span class="field-hint">{{ $ts("bootstrap.usernameHint") }}</span>
            </div>

            <div class="field">
              <label for="email">{{ $ts("auth.email") }}</label>

              <input
                id="email"
                v-model="form.email"
                name="email"
                type="email"
                autocomplete="email"
                maxlength="255"
                required
              />
            </div>

            <div class="field">
              <label for="password">{{ $ts("auth.password") }}</label>

              <input
                id="password"
                v-model="form.password"
                name="password"
                type="password"
                autocomplete="new-password"
                minlength="8"
                maxlength="128"
                required
              />

              <span class="field-hint">{{ $ts("bootstrap.passwordHint") }}</span>
            </div>

            <div class="field">
              <label for="confirm-password">{{ $ts("bootstrap.confirmPassword") }}</label>

              <input
                id="confirm-password"
                v-model="form.confirmPassword"
                name="confirmPassword"
                type="password"
                autocomplete="new-password"
                minlength="8"
                maxlength="128"
                required
              />
            </div>
          </div>
        </section>

        <section class="form-card">
          <header class="form-card-header">
            <div>
              <h2>{{ $ts("bootstrap.site.title") }}</h2>
              <p>{{ $ts("bootstrap.site.description") }}</p>
            </div>
          </header>

          <div class="form-grid">
            <div class="field field-full">
              <label for="site-name">{{ $ts("common.siteName") }}</label>

              <input
                id="site-name"
                v-model="form.siteName"
                name="siteName"
                type="text"
                maxlength="100"
                required
              />
            </div>

            <div class="field field-full">
              <label for="logo">
                {{ $ts("common.siteLogo") }}
                <span class="field-optional">{{ $ts("common.optional") }}</span>
              </label>

              <input
                id="logo"
                v-model="form.logo"
                name="logo"
                type="url"
                maxlength="2048"
                placeholder="https://example.com/logo.png"
              />
            </div>

            <div class="field field-full">
              <label for="greeting">
                {{ $ts("bootstrap.greeting") }}
                <span class="field-optional">{{ $ts("common.optional") }}</span>
              </label>

              <input
                id="greeting"
                v-model="form.greeting"
                name="greeting"
                type="text"
                maxlength="255"
              />
            </div>

            <div class="field field-full">
              <label for="description">
                {{ $ts("common.siteDescription") }}
                <span class="field-optional">{{ $ts("common.optional") }}</span>
              </label>

              <textarea
                id="description"
                v-model="form.description"
                name="description"
                maxlength="1000"
                rows="4"
              />
            </div>
          </div>
        </section>

        <div v-if="error" class="form-error">
          {{ error }}
        </div>

        <div class="form-actions">
          <button class="submit" type="submit" :disabled="loading">
            {{ $ts(loading ? "bootstrap.initializing" : "bootstrap.finish") }}
          </button>
        </div>
      </form>

      <footer class="footer">{{ $ts("bootstrap.footer") }}</footer>
    </div>
  </main>
</template>

<style lang="less" scoped>
.setup {
  min-height: 100vh;
  box-sizing: border-box;
  padding: 80px 24px;
  color: var(--color-text-primary);
  font-family: var(--font-sans);
  font-weight: var(--font-weight-regular);
  line-height: var(--line-height-body);
  -webkit-font-smoothing: var(--font-smoothing-webkit);
  -moz-osx-font-smoothing: var(--font-smoothing-moz);
  display: flex;
  justify-content: center;
}

.container {
  width: 100%;
  max-width: 640px;
}

.header {
  margin-bottom: 32px;
}

.brand-mark {
  width: 32px;
  height: 32px;
  display: grid;
  place-items: center;
  color: var(--color-action-on-primary);
  background: var(--color-accent);
  border-radius: 8px;
  font-size: var(--font-size-base);
  font-weight: var(--font-weight-semibold);
}

.title {
  h1 {
    margin: 0 0 8px;
    color: var(--color-text-primary);
    font-size: var(--font-size-3xl);
    line-height: var(--line-height-tight);
    font-weight: var(--font-weight-semibold);
    letter-spacing: -0.02em;
  }

  p {
    margin: 0;
    color: var(--color-text-secondary);
    font-size: var(--font-size-base);
  }
}

.form {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.form-card {
  padding: 24px;
  background: var(--color-surface-default);
  backdrop-filter: blur(var(--blur-surface));
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--radius-lg);
  box-shadow: var(--shadow-sm);
  transition: var(--transition-base);

  &:focus-within {
    border-color: var(--color-border-hover);
  }
}

.form-card-header {
  margin-bottom: 24px;

  h2 {
    margin: 0 0 4px;
    color: var(--color-text-primary);
    font-size: var(--font-size-lg);
    line-height: var(--line-height-heading);
    font-weight: var(--font-weight-semibold);
  }

  p {
    margin: 0;
    color: var(--color-text-secondary);
    font-size: var(--font-size-sm);
  }
}

.form-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 20px 16px;
}

.field {
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 7px;

  label {
    color: var(--color-text-primary);
    font-size: var(--font-size-sm);
    font-weight: var(--font-weight-medium);
  }

  input,
  textarea {
    width: 100%;
    box-sizing: border-box;
    padding: 10px 12px;
    color: var(--color-text-primary);
    background: var(--color-surface-default);
    border: 1px solid var(--color-border-default);
    border-radius: 8px;
    outline: none;
    font: inherit;
    font-size: var(--font-size-sm);
    transition:
      border-color 0.2s ease,
      box-shadow 0.2s ease,
      background 0.2s ease;

    &::placeholder {
      color: var(--color-text-tertiary);
    }

    &:hover {
      border-color: var(--color-border-hover);
    }

    &:focus {
      border-color: var(--color-border-accent);
      box-shadow: var(--focus-ring);
    }

    &:disabled {
      color: var(--color-text-disabled);
      background: var(--color-surface-disabled);
      border-color: var(--color-border-disabled);
      cursor: not-allowed;
    }
  }

  textarea {
    min-height: 100px;
    resize: vertical;
  }
}

.field-full {
  grid-column: 1 / -1;
}

.field-hint,
.field-optional {
  color: var(--color-text-tertiary);
  font-size: var(--font-size-xs);
  font-weight: var(--font-weight-regular);
}

.field-optional {
  margin-left: 4px;
}

.form-error {
  margin: 0;
  padding: 10px 12px;
  color: var(--color-status-danger);
  background: var(--color-status-danger-bg);
  border: 1px solid color-mix(in srgb, var(--color-status-danger) 20%, transparent);
  border-radius: 8px;
  font-size: var(--font-size-sm);
}

.form-actions {
  display: flex;
  justify-content: flex-end;
}

.submit {
  min-width: 120px;
  padding: 10px 18px;
  color: var(--color-action-on-primary);
  background: var(--color-action-primary);
  border: 1px solid var(--color-action-primary);
  border-radius: 8px;
  font: inherit;
  font-size: var(--font-size-sm);
  font-weight: 500;
  cursor: pointer;
  transition:
    background 0.2s ease,
    border-color 0.2s ease,
    box-shadow 0.2s ease,
    transform 0.1s ease;

  &:focus-visible {
    box-shadow: 0 0 0 3px var(--color-focus-ring);
  }

  &:disabled {
    opacity: 0.55;
    cursor: not-allowed;
  }

  &:hover:not(:disabled) {
    background: var(--color-action-primary-hover);
    border-color: var(--color-action-primary-hover);
    color: var(--color-action-on-primary-hover);
  }

  &:active:not(:disabled) {
    background: var(--color-action-primary-active);
    border-color: var(--color-action-primary-active);
    color: var(--color-action-on-primary-active);
    transform: translateY(1px);
  }
}

.footer {
  margin-top: 24px;
  color: var(--color-text-tertiary);
  font-size: var(--font-size-xs);
  text-align: center;
}

@media (width < 640px) {
  .setup {
    padding: 40px 16px;
  }

  .title {
    h1 {
      font-size: var(--font-size-3xl);
    }
  }

  .form-card {
    padding: 20px;
  }

  .form-grid {
    grid-template-columns: 1fr;
  }

  .field-full {
    grid-column: auto;
  }

  .form-actions {
    .submit {
      width: 100%;
    }
  }
}
</style>
