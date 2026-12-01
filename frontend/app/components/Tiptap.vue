<script lang="ts" setup>
import { useEditor, EditorContent } from "@tiptap/vue-3";
import StarterKit from "@tiptap/starter-kit";
import { Markdown } from "@tiptap/markdown";
import { watch } from "vue";

const content = defineModel<string>("content", { default: "" });

const editor = useEditor({
  content: content.value,
  contentType: "markdown",
  extensions: [StarterKit, Markdown],
  onUpdate: ({ editor }) => {
    content.value = editor.getMarkdown();
  },
  autofocus: true,
});

watch(content, (value) => {
  if (!editor.value) {
    return;
  }

  if (value === editor.value.getMarkdown()) {
    return;
  }

  editor.value.commands.setContent(value, {
    contentType: "markdown",
    emitUpdate: false,
  });
});
</script>

<template>
  <EditorContent :editor="editor" class="editor" />
</template>

<style lang="less" scoped>
.editor {
  width: 100%;
  height: 100%;
}

:deep(.tiptap) {
  outline: none;

  em {
    font-style: italic;
  }

  p,
  blockquote,
  ul,
  ol,
  dl,
  table {
    margin: 12px 0;
  }

  h1,
  h2,
  h3,
  h4,
  h5,
  h6 {
    scroll-margin-top: var(--header-height);
    font-weight: var(--font-weight-semibold);
    color: var(--color-text-primary);
    line-height: var(--line-height-heading);
    margin-top: var(--space-8);
    margin-bottom: var(--space-3);
    position: relative;
  }

  h1 {
    font-size: var(--font-size-3xl);
    padding-bottom: 6px;

    &::after {
      content: "";
      position: absolute;
      bottom: 0;
      left: 0;
      width: 80px;
      height: 4px;
      background: linear-gradient(90deg, var(--color-accent), transparent);
      border-radius: 2px;
    }
  }

  h2 {
    font-size: var(--font-size-2xl);
    padding-bottom: 4px;

    &::after {
      content: "";
      position: absolute;
      bottom: 0;
      left: 0;
      width: 60px;
      height: 3px;
      background: linear-gradient(90deg, var(--color-accent), transparent);
      border-radius: 2px;
    }
  }

  h3 {
    font-size: var(--font-size-xl);
  }

  h4 {
    font-size: var(--font-size-lg);
    font-weight: var(--font-weight-semibold);
  }

  h5 {
    font-size: var(--font-size-base);
    font-weight: var(--font-weight-semibold);
  }

  h6 {
    font-size: var(--font-size-sm);
    font-weight: var(--font-weight-semibold);
    color: var(--color-text-secondary);
  }

  p {
    color: var(--color-text-primary);
    overflow-wrap: break-word;
    line-height: var(--line-height-reading);
  }

  :not(pre.shiki) > code {
    display: inline;
    padding: 0.2em 0.45em;
    font-family: var(--font-mono);
    font-size: 0.86em;
    font-weight: 500;
    color: var(--color-code-text);
    background-color: var(--color-code-inline-bg);
    border-radius: 4px;
    line-height: 1.45;
    white-space: break-spaces;
    overflow-wrap: break-word;
  }

  table {
    width: 100%;
    border-collapse: collapse;
    border-radius: var(--radius-md);
    background: var(--color-surface-default);
    overflow: hidden;
    font-size: var(--font-size-sm);
    color: var(--color-text-primary);
    box-shadow: var(--shadow-sm);
  }

  thead {
    background-color: var(--color-surface-elevated);
    color: var(--color-text-primary);
    font-weight: var(--font-weight-semibold);
    font-size: var(--font-size-sm);
  }

  thead th {
    padding: 0.75em 1em;
    text-align: left;
    border-bottom: 2px solid var(--color-border-default);
  }

  tbody tr {
    border-bottom: 1px solid var(--color-border-subtle);
    font-size: var(--font-size-sm);
    transition: background-color var(--duration-normal) var(--ease-standard);
  }

  tbody td {
    padding: 0.65em 1em;
  }

  tbody tr:nth-child(odd) {
    background-color: var(--color-table-row-even);
  }

  tbody tr:hover {
    background-color: var(--color-table-row-hover);
  }

  blockquote {
    border-radius: 8px;
    padding: 16px 20px;
    background: var(--color-surface-default);
    position: relative;
    border-left: none;
    margin: 15px 0;
    box-shadow: var(--shadow-sm);

    &::before {
      display: block;
      position: absolute;
      content: "";
      width: 4px;
      left: 0;
      top: 0;
      height: 100%;
      background: linear-gradient(180deg, var(--color-accent), var(--color-accent-hover));
      border-radius: 2px;
    }
  }

  ul,
  ol {
    margin: 1.2em 0;
    padding-left: 1.5em;
    color: var(--color-text-primary);
    font-size: var(--font-size-base);
    line-height: var(--line-height-reading);
  }

  ul li,
  ol li {
    margin: 4px 0;
    padding-left: 2.5px;
    position: relative;
  }

  ul li::marker {
    color: var(--color-accent);
  }

  ol li::marker {
    font-weight: bold;
    color: var(--color-accent);
  }

  ul ul,
  ul ol,
  ol ul,
  ol ol {
    margin-top: 0.5em;
    margin-bottom: 0.5em;
    padding-left: 1.5em;
  }

  .contains-task-list {
    padding-left: 0;
    list-style: none;
  }

  mark {
    padding: 0 5px;
    color: var(--color-text-primary);
    background: var(--color-action-soft);
    border-radius: 4px;
  }

  u {
    text-decoration-line: underline;
    text-decoration-color: var(--color-accent);
    text-underline-offset: 5px;
    text-decoration-thickness: 2px;
  }

  a {
    color: var(--color-text-link);
    text-decoration: none;
    position: relative;
    transition: color 0.2s ease;

    &::after {
      content: "";
      position: absolute;
      bottom: -2px;
      left: 0;
      width: 0;
      height: 2px;
      background: var(--color-accent);
      transition: width var(--duration-normal) var(--ease-standard);
    }

    &:hover::after {
      width: 100%;
    }
  }

  hr {
    border: none;
    height: 1px;
    background: linear-gradient(90deg, transparent, var(--color-border-default), transparent);
    margin: 20px 0;
  }
}
</style>
