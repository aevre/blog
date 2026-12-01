import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { test } from "node:test";
import tinycolor from "tinycolor2";
import { generateThemeColors } from "./theme.ts";

test("selected brand remains unchanged and each button state has readable text", () => {
  for (const mode of ["light", "dark"]) {
    for (const input of ["#99a2ff", "#ffffff", "#000000", "#ff0000", "#00ff00", "#0000ff", "#777777"]) {
      const colors = generateThemeColors(input, mode);
      assert.equal(colors.actionPrimary, input, `${mode}: ${input}`);
      for (const [background, foreground] of [
        [colors.actionPrimary, colors.onAction],
        [colors.actionHover, colors.onActionHover],
        [colors.actionActive, colors.onActionActive],
      ]) {
        assert.ok(tinycolor.readability(background, foreground) >= 4.5, `${mode}: ${input}`);
      }
      assert.ok(
        tinycolor.readability(colors.link, mode === "light" ? "#e8e7eb" : "#2a2a2f") >= 4.5,
        `${mode}: ${input} link`,
      );
    }
  }
});

test("unreadable brand links use neutral text rather than a darker hue", () => {
  assert.equal(generateThemeColors("#99a2ff", "light").link, "#222226");
  assert.equal(generateThemeColors("#99a2ff", "dark").link, "#99a2ff");
  assert.equal(generateThemeColors("#0000ff", "light").link, "#0000ff");
});

test("light brand keeps its original color with a readable foreground", () => {
  const colors = generateThemeColors("#99a2ff", "light");
  assert.equal(colors.actionPrimary, "#99a2ff");
  assert.equal(colors.onAction, "#131317");
  assert.notEqual(generateThemeColors("#ff0000", "light").onAction, generateThemeColors("#0000ff", "light").onAction);
});

test("default static tokens agree with computed light and dark colors", () => {
  const base = readFileSync(new URL("../assets/styles/base.less", import.meta.url), "utf8");
  const tokens = readFileSync(new URL("../assets/styles/tokens.less", import.meta.url), "utf8");
  const [lightBase, darkBase] = base.split('[data-theme="dark"]');
  const [lightTokens, darkTokens] = tokens.split('[data-theme="dark"]');
  const value = (css, name) => css.match(new RegExp(`^\\s*--${name}:\\s*([^;]+);`, "m"))?.[1];
  for (const [mode, primitive, semantic] of [
    ["light", lightBase, lightTokens],
    ["dark", darkBase, darkTokens],
  ]) {
    const colors = generateThemeColors("#99a2ff", mode);
    for (const shade of [50, 100, 200, 300, 400, 500, 600, 700, 800, 900]) {
      assert.equal(value(primitive, `brand-${shade}`) ?? value(lightBase, `brand-${shade}`), colors[`brand${shade}`], `${mode} brand-${shade}`);
    }
    for (const [name, expected] of [
      ["color-action-primary-hover", colors.actionHover],
      ["color-action-primary-active", colors.actionActive],
      ["color-action-disabled", colors.disabled],
      ["color-accent-hover", colors.hover],
      ["color-scrollbar-thumb-hover", colors.hover],
      ["color-scrollbar-thumb-active", colors.active],
    ]) {
      assert.equal(value(semantic, name), expected, `${mode} ${name}`);
    }
  }
});

test("invalid cookie color falls back to the existing brand", () => {
  assert.equal(generateThemeColors("invalid", "light").brand500, "#99a2ff");
});
