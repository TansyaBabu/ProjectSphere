import { Browser, Page, expect, test } from '@playwright/test';

const PASSWORD = 'Demo@1234';
const run = Date.now().toString(36);
const ORG = `Aster Labs ${run}`;
const person = (who: string) => `${who}.${run}@aster.test`;

async function signIn(browser: Browser, email: string): Promise<Page> {
  const page = await (await browser.newContext()).newPage();
  await page.goto('/login');
  await page.getByLabel('Email').fill(email);
  await page.getByLabel('Password').fill(PASSWORD);
  await page.getByRole('button', { name: 'Sign in' }).click();
  await page.waitForURL('**/dashboard');
  return page;
}

test('from a new organization to a finished task', async ({ browser }) => {
  test.setTimeout(120_000);

  await test.step('the platform admin registers an organization', async () => {
    const page = await signIn(browser, 'admin@projectsphere.test');
    await expect(page).toHaveURL(/\/admin\/dashboard/);
    await page.getByRole('link', { name: 'Register organization' }).click();
    const form = page.getByRole('dialog');
    await form.getByLabel('Organization name').fill(ORG);
    await form.getByLabel('Contact person').fill('Olga Admin');
    await form.getByLabel('Contact email').fill(person('office'));
    await form.getByLabel('Name', { exact: true }).fill('Olga Admin');
    await form.getByLabel('Email', { exact: true }).fill(person('olga'));
    await form.getByLabel('First password').fill(PASSWORD);
    await form.getByRole('button', { name: 'Register organization' }).click();
    await expect(page.getByRole('link', { name: ORG })).toBeVisible();
  });

  await test.step('the organization admin adds a manager and a member', async () => {
    const page = await signIn(browser, person('olga'));
    await expect(page).toHaveURL(/\/app\/dashboard/);
    await page.getByRole('link', { name: 'People' }).click();
    for (const [name, role] of [['Paul', 'Project manager'], ['Mia', 'Team member']]) {
      await page.getByRole('button', { name: 'Add person' }).click();
      const form = page.getByRole('dialog');
      await form.getByLabel('Name').fill(name);
      await form.getByLabel('Email').fill(person(name.toLowerCase()));
      await form.getByLabel('Role').selectOption(role);
      await form.getByLabel('First password').fill(PASSWORD);
      await form.getByRole('button', { name: 'Add person' }).click();
      await expect(page.getByRole('table').getByText(name, { exact: true })).toBeVisible();
    }
  });

  let manager: Page;
  await test.step('the manager plans a project and assigns a task', async () => {
    manager = await signIn(browser, person('paul'));
    await manager.getByRole('link', { name: 'Create project' }).click();
    const project = manager.getByRole('dialog');
    await project.getByLabel('Name').fill('Website relaunch');
    await project.getByLabel('Code').fill('WEB');
    await project.getByLabel('Status').selectOption('Active');
    await project.getByRole('button', { name: 'Create project' }).click();
    await expect(manager.getByRole('heading', { name: 'Website relaunch' })).toBeVisible();
    await manager.getByLabel('Person to add').selectOption({ label: 'Mia, Team member' });
    await expect(manager.getByRole('button', { name: 'Remove Mia' })).toBeVisible();
    await manager.getByRole('button', { name: 'Create task' }).click();
    const task = manager.getByRole('dialog');
    await task.getByLabel('Title').fill('Write the home page');
    await task.getByLabel('Assigned to').selectOption('Mia');
    await task.getByLabel('Priority').selectOption('High');
    await task.getByRole('button', { name: 'Create task' }).click();
    await expect(manager.getByRole('link', { name: 'Write the home page' })).toBeVisible();
  });

  await test.step('the member is told, does the work and hands it in', async () => {
    const page = await signIn(browser, person('mia'));
    await expect(page.getByRole('link', { name: 'People' })).toHaveCount(0);
    await page.getByRole('link', { name: /Notifications, \d+ unread/ }).click();
    await page.getByRole('button', { name: /assigned you “Write the home page”/ }).click();
    await expect(page.getByRole('button', { name: 'Edit task' })).toHaveCount(0);
    await page.getByLabel('Your comment').fill('The draft is attached.');
    await page.getByRole('button', { name: 'Add comment' }).click();
    await expect(page.getByText('The draft is attached.')).toBeVisible();
    await page.locator('input[type=file]').setInputFiles({ name: 'draft.txt', mimeType: 'text/plain', buffer: Buffer.from('Welcome') });
    const download = page.waitForEvent('download');
    await page.getByRole('button', { name: 'Download draft.txt' }).click();
    expect((await download).suggestedFilename()).toBe('draft.txt');
    await page.getByLabel('Status of Write the home page').selectOption('Done');
    await expect(page.getByText('Completed')).toBeVisible();
  });

  await test.step('the manager sees the result', async () => {
    await manager.getByRole('link', { name: 'Dashboard' }).click();
    await expect(manager.getByText('1 of 1 tasks done')).toBeVisible();
    await manager.getByRole('link', { name: 'Activity', exact: true }).click();
    await expect(manager.getByText('Moved task Write the home page from to do to done')).toBeVisible();
  });
});

test('one organization cannot open the records of another', async ({ browser }) => {
  const rohan = await signIn(browser, 'rohan@meridian.test');
  await rohan.getByRole('link', { name: 'Projects', exact: true }).click();
  await rohan.getByRole('link', { name: 'Riverside Metro Station' }).click();
  await rohan.waitForURL(/projects\/[0-9a-f-]{36}/);
  const address = rohan.url();

  const daniel = await signIn(browser, 'daniel@lakeview.test'); // admin of the other organization
  await daniel.goto(address);
  await expect(daniel.getByText('Project not found')).toBeVisible();
  await daniel.goto('/app/projects');
  await expect(daniel.getByRole('link', { name: 'Patient Portal Upgrade' })).toBeVisible();
  await expect(daniel.getByText('Riverside Metro Station')).toHaveCount(0);
  await daniel.goto('/admin/tenants');
  await expect(daniel).toHaveURL(/\/app\/dashboard/);
});

test('signing out ends the session', async ({ browser }) => {
  const page = await signIn(browser, 'karthik@meridian.test');
  await page.getByRole('button', { name: 'Sign out' }).click();
  await page.waitForURL('**/login');
  await page.goto('/app/projects');
  await expect(page).toHaveURL(/\/login\?returnUrl=%2Fapp%2Fprojects/);
});
