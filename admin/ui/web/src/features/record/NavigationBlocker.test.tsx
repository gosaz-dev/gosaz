import { describe, expect, it, vi } from "vitest";
import { render } from "@testing-library/react";

const useBlockerMock = vi.hoisted(() => vi.fn());
const useRouterMock = vi.hoisted(() => vi.fn());

vi.mock("@tanstack/react-router", () => ({
  useBlocker: (...args: any[]) => useBlockerMock(...args),
  useRouter: (...args: any[]) => useRouterMock(...args),
}));

import { NavigationBlocker } from "./NavigationBlocker";

describe("NavigationBlocker", () => {
  it("keeps a stable shouldBlockFn identity across re-renders so history.block is not re-registered on every keystroke", () => {
    useRouterMock.mockReturnValue({ history: {} });
    useBlockerMock.mockReturnValue({ status: "idle" });

    const bypassRef = { current: false };
    const { rerender } = render(
      <NavigationBlocker dirty={true} shouldBypassRef={bypassRef} />
    );

    const firstOpts = useBlockerMock.mock.calls.at(-1)?.[0];
    expect(typeof firstOpts?.shouldBlockFn).toBe("function");

    // Simulate keystrokes triggering re-renders while still dirty
    rerender(<NavigationBlocker dirty={true} shouldBypassRef={bypassRef} />);
    rerender(<NavigationBlocker dirty={true} shouldBypassRef={bypassRef} />);

    const lastOpts = useBlockerMock.mock.calls.at(-1)?.[0];
    expect(lastOpts.shouldBlockFn).toBe(firstOpts.shouldBlockFn);
    expect(lastOpts.shouldBlockFn()).toBe(true);
  });
});
