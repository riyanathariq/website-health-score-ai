import { test, expect } from "@playwright/test";

test.describe("Landing Page", () => {
  test("renders headline and URL input", async ({ page }) => {
    await page.goto("/");

    await expect(
      page.getByRole("heading", { name: /know exactly what's wrong with any website/i })
    ).toBeVisible();

    await expect(page.getByPlaceholder("https://example.com")).toBeVisible();
    await expect(page.getByRole("button", { name: /analyze/i })).toBeVisible();
  });

  test("shows error for empty submission", async ({ page }) => {
    await page.goto("/");
    const button = page.getByRole("button", { name: /analyze/i });
    await expect(button).toBeDisabled();
  });
});

test.describe("Website Scan", () => {
  test("completes scan and shows report", async ({ page }) => {
    await page.goto("/");

    await page.getByPlaceholder("https://example.com").fill("https://example.com");
    await page.getByRole("button", { name: /analyze/i }).click();

    await expect(page.getByText(/analysis report/i)).toBeVisible({ timeout: 90_000 });
    await expect(page.getByText(/overall website score/i)).toBeVisible();
    await expect(page.getByRole("heading", { name: "Technology Stack" })).toBeVisible();
    await expect(page.getByRole("heading", { name: "AI Recommendations" })).toBeVisible();
  });

  test("scan persists and can be fetched via API", async ({ request, page }) => {
    const apiURL = process.env.API_URL || "http://localhost:8080";

    const scanRes = await request.post(`${apiURL}/api/v1/scan`, {
      data: { url: "https://example.com" },
      timeout: 90_000,
    });
    expect(scanRes.ok()).toBeTruthy();

    const report = await scanRes.json();
    expect(report.id).toBeTruthy();
    expect(report.overallScore.score).toBeGreaterThan(0);

    const getRes = await request.get(`${apiURL}/api/v1/scan/${report.id}`);
    expect(getRes.ok()).toBeTruthy();

    const stored = await getRes.json();
    expect(stored.id).toBe(report.id);
    expect(stored.overallScore.score).toBe(report.overallScore.score);
  });
});
