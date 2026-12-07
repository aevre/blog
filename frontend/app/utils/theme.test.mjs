import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { test } from "node:test";
import tinycolor from "tinycolor2";
import { generateThemeColors } from "./theme.ts";

test("selected brand remains unchanged and each button state has readable text", () => {
  for (const mode of ["light", "dark"]) {
    for (const input of [
      "#99a2ff",
      "#ffffff",
      "#000000",
      "#ff0000",
      "#00ff00",
      "#0000ff",
      "#777777",
    ]) {
      const colors = generateThemeColors(input, mode);
      assert.equal(colors.actionPrimary, input, `${mode}: ${input}`);
      for (const [background, foreground] of [
        [colors.actionPrimary, colors.actionOnPrimary],
        [colors.actionPrimaryHover, colors.actionOnPrimaryHover],
        [colors.actionPrimaryActive, colors.actionOnPrimaryActive],
      ]) {
        assert.ok(tinycolor.readability(background, foreground) >= 4.5, `${mode}: ${input}`);
      }
      assert.ok(
        tinycolor.readability(colors.textLink, mode === "light" ? "#e8e7eb" : "#2a2a2f") >= 4.5,
        `${mode}: ${input} link`,
      );
    }
  }
});

test("unreadable brand links use neutral text rather than a darker hue", () => {
  assert.equal(generateThemeColors("#99a2ff", "light").textLink, "#222226");
  assert.equal(generateThemeColors("#99a2ff", "dark").textLink, "#99a2ff");
  assert.equal(generateThemeColors("#0000ff", "light").textLink, "#0000ff");
});

test("light brand keeps its original color with a readable foreground", () => {
  const colors = generateThemeColors("#99a2ff", "light");
  assert.equal(colors.actionPrimary, "#99a2ff");
  assert.equal(colors.actionOnPrimary, "#131317");
  assert.notEqual(
    generateThemeColors("#ff0000", "light").actionOnPrimary,
    generateThemeColors("#0000ff", "light").actionOnPrimary,
  );
});

test("default static tokens agree with computed light and dark colors", () => {
  const tokens = readFileSync(new URL("../assets/styles/tokens.less", import.meta.url), "utf8");
  const [lightTokens, darkTokens] = tokens.split('[data-theme="dark"]');
  const value = (css, name) => css.match(new RegExp(`^\\s*--${name}:\\s*([^;]+);`, "m"))?.[1];
  for (const [mode, semantic] of [
    ["light", lightTokens],
    ["dark", darkTokens],
  ]) {
    const colors = generateThemeColors("#99a2ff", mode);
    for (const shade of [50, 100, 200, 300, 400, 500, 600, 700, 800, 900]) {
      assert.equal(
        value(lightTokens, `brand-${shade}`),
        colors[`brand${shade}`],
        `${mode} brand-${shade}`,
      );
    }
    for (const [name, expected] of [
      ["color-action-primary-hover", colors.actionPrimaryHover],
      ["color-action-primary-active", colors.actionPrimaryActive],
      ["color-action-disabled", colors.actionDisabled],
      ["color-accent-hover", colors.accentHover],
      ["color-scrollbar-thumb-hover", colors.scrollbarThumbHover],
      ["color-scrollbar-thumb-active", colors.scrollbarThumbActive],
    ]) {
      assert.equal(value(semantic, name), expected, `${mode} ${name}`);
    }
  }
});

test("runtime theme fields match the applied brand token set", () => {
  const keys = Object.keys(generateThemeColors("#99a2ff", "light")).sort();
  const shades = [50, 100, 200, 300, 400, 500, 600, 700, 800, 900].map((shade) => `brand${shade}`);
  assert.deepEqual(
    keys,
    [
      ...shades,
      "actionDisabled",
      "accentHover",
      "actionPrimary",
      "actionPrimaryHover",
      "actionPrimaryActive",
      "actionOnPrimary",
      "actionOnPrimaryHover",
      "actionOnPrimaryActive",
      "textLink",
      "scrollbarThumbHover",
      "scrollbarThumbActive",
    ].sort(),
  );
});

test("invalid cookie color falls back to the existing brand", () => {
  assert.equal(generateThemeColors("invalid", "light").brand500, "#99a2ff");
});
