import { describe, expect, it } from "vitest";
import { render, screen } from "@testing-library/react";
import { ErrorState } from "./error-state";
import { Button } from "./button";

describe("ErrorState", () => {
  it("renders with role=alert and an h1 heading by default", () => {
    render(
      <ErrorState
        title="Model not found"
        description='No model named "widgets" is registered.'
        status={404}
      />
    );

    const alert = screen.getByRole("alert");
    expect(alert).toBeInTheDocument();

    const heading = screen.getByRole("heading", { level: 1, name: "Model not found" });
    expect(heading).toBeInTheDocument();
    expect(heading.className).toContain("text-title");

    expect(
      screen.getByText('No model named "widgets" is registered.')
    ).toBeInTheDocument();
  });

  it("supports h2 headingLevel and optional action", () => {
    render(
      <ErrorState
        title="Could not load records"
        description="Database timeout"
        status={500}
        headingLevel="h2"
        action={<Button variant="outline">Retry</Button>}
      />
    );

    expect(
      screen.getByRole("heading", { level: 2, name: "Could not load records" })
    ).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Retry" })).toBeInTheDocument();
  });
});
