import { expect, test, type Page } from "@playwright/test";

const demoPassword = "E2eTest!2026";

async function register(page: Page, nickname: string, displayName: string) {
  await page.goto("/");
  await page.locator(".auth-switch").click();
  await page.getByRole("textbox", { name: "Имя" }).fill(displayName);
  await page.getByRole("textbox", { name: "Никнейм" }).fill(nickname);
  await page.getByLabel("Пароль").fill(demoPassword);
  await page.locator(".auth-submit").click();
  await expect(page.getByRole("heading", { name: /Ваши чаты/ })).toBeVisible();
}

test("registers users and delivers a direct message in the browser", async ({
  browser,
}) => {
  const ownerContext = await browser.newContext();
  const peerContext = await browser.newContext();
  const guestContext = await browser.newContext();
  const ownerPage = await ownerContext.newPage();
  const peerPage = await peerContext.newPage();
  const guestPage = await guestContext.newPage();
  const ownerNickname = "e2e_alex";
  const peerNickname = "e2e_maria";
  const message = "Сообщение доставлено через SSE";

  try {
    await test.step("register both users", async () => {
      await register(ownerPage, ownerNickname, "Алексей E2E");
      await register(peerPage, peerNickname, "Мария E2E");
    });

    await test.step("make the peer profile discoverable", async () => {
      await peerPage
        .getByRole("link", { name: /Мария E2E @e2e_maria/ })
        .click();
      await peerPage.getByRole("radio", { name: /Всем/ }).check();
      await peerPage
        .getByRole("button", { name: "Сохранить изменения" })
        .click();
      await expect(peerPage.getByRole("status")).toContainText(
        "Изменения сохранены",
      );
    });

    await test.step("view the public profile without signing in", async () => {
      await guestPage.goto(`/user/${peerNickname}`);
      await expect(
        guestPage.getByRole("heading", { name: "Мария E2E" }),
      ).toBeVisible();
      await expect(guestPage.getByText(`@${peerNickname}`)).toBeVisible();
    });

    await test.step("open a direct chat", async () => {
      await ownerPage.getByRole("button", { name: /Найти человека/ }).click();
      const dialog = ownerPage.getByRole("dialog", { name: "Начать диалог" });
      await dialog
        .getByRole("textbox", { name: "Никнейм участника" })
        .fill(peerNickname);
      await dialog.getByRole("button", { name: "Открыть диалог" }).click();
      await expect(
        ownerPage.getByRole("textbox", { name: "Текст сообщения" }),
      ).toBeVisible();
    });

    await test.step("open the chat in the second browser session", async () => {
      const eventsConnected = peerPage.waitForResponse(
        (response) =>
          response.url().endsWith("/api/v1/events") &&
          response.status() === 200,
      );
      await peerPage.goto("/chats");
      await eventsConnected;
      await peerPage
        .locator(".chat-list-item")
        .filter({ hasText: `@${ownerNickname}` })
        .click();
      await expect(
        peerPage.getByRole("textbox", { name: "Текст сообщения" }),
      ).toBeVisible();
    });

    await test.step("deliver the message through the live event stream", async () => {
      await ownerPage
        .getByRole("textbox", { name: "Текст сообщения" })
        .fill(message);
      await ownerPage
        .getByRole("button", { name: "Отправить сообщение" })
        .click();

      await expect(ownerPage.getByText(message, { exact: true })).toBeVisible();
      await expect(peerPage.getByText(message, { exact: true })).toBeVisible();
    });

    await test.step("open the profile from the direct-chat header", async () => {
      await ownerPage
        .getByRole("button", { name: `Открыть профиль @${peerNickname}` })
        .click();
      await ownerPage
        .getByRole("link", {
          name: `Открыть страницу профиля @${peerNickname}`,
        })
        .click();
      await expect(
        ownerPage.getByRole("heading", { name: "Мария E2E" }),
      ).toBeVisible();
    });
  } finally {
    await Promise.allSettled([
      ownerContext.close(),
      peerContext.close(),
      guestContext.close(),
    ]);
  }
});
