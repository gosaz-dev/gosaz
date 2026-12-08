import { afterEach, describe, expect, it } from "vitest";
import { hasOpenModalDialog } from "./modal";

describe("hasOpenModalDialog", () => {
  afterEach(() => {
    document.body.innerHTML = "";
  });

  it("is false with no dialog in the document", () => {
    document.body.innerHTML = "<main><aside>inspector</aside></main>";
    expect(hasOpenModalDialog()).toBe(false);
  });

  it("detects dialogs and alert dialogs", () => {
    document.body.innerHTML = '<div role="dialog"></div>';
    expect(hasOpenModalDialog()).toBe(true);
    document.body.innerHTML = '<div role="alertdialog"></div>';
    expect(hasOpenModalDialog()).toBe(true);
  });
});
