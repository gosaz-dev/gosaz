import fs from "node:fs";
import path from "node:path";
import { describe, expect, it } from "vitest";
import { primaries } from "./themes";
import { DEFAULT_THEME } from "@/store/themeStore";

describe("theme presets", () => {
  it("lists cobalt first and uses it as the default primary", () => {
    expect(primaries[0]?.name).toBe("cobalt");
    expect(DEFAULT_THEME.primary).toBe("cobalt");
  });

  it("matches light and dark --primary tokens in index.css", () => {
    const css = fs.readFileSync(path.resolve(__dirname, "../index.css"), "utf8");
    const rootBlock = css.match(/:root\s*\{([\s\S]*?)\}/)?.[1] ?? "";
    const darkBlock = css.match(/\.dark\s*\{([\s\S]*?)\}/)?.[1] ?? "";

    const lightPrimary = rootBlock.match(/--primary:\s*([^;]+);/)?.[1]?.trim();
    const darkPrimary = darkBlock.match(/--primary:\s*([^;]+);/)?.[1]?.trim();

    const defaultPrimary = primaries[0];
    expect(lightPrimary).toBeTruthy();
    expect(darkPrimary).toBeTruthy();
    expect(defaultPrimary.cssVars.light["--primary"]).toBe(lightPrimary);
    expect(defaultPrimary.cssVars.dark["--primary"]).toBe(darkPrimary);
  });
});
