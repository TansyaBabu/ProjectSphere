import { Role } from '../../core/models/models';
import { PageTester, listOf, loginResponse } from '../../testing';
import { People } from './people';

const self = loginResponse('org_admin').user;
const mia = { ...self, id: 'u2', name: 'Mia', email: 'mia@org.test', role: 'team_member' as const };

describe('People', () => {
  const open = async (role: Role) => {
    PageTester.setUp(role);
    const page = await new PageTester<People>().open(People);
    await page.reply('GET', '/users', listOf(self, mia));
    return page;
  };

  it('is read-only for project managers', async () => {
    const page = await open('project_manager');
    expect(page.text).toContain('mia@org.test');
    expect(page.find('Add person')).toBeUndefined();
    expect(page.find('Edit Mia')).toBeUndefined();
  });

  it('does not let admins lock themselves out', async () => {
    const page = await open('org_admin');
    expect(page.find('Deactivate Mia')).toBeDefined();
    expect(page.find('Deactivate Asha Rao')).toBeUndefined();
    await page.click('Edit Asha Rao');
    expect(page.root.querySelector<HTMLSelectElement>('[formControlName=role]')!.disabled).toBe(true);
  });

  it('adds a person, and shows a taken email on its field', async () => {
    const page = await open('org_admin');
    await page.click('Add person');
    await page.fill({ name: 'Ben', email: 'mia@org.test', password: 'weak' });
    await page.submit();
    expect(page.text).toContain('Use at least 8 characters');
    await page.fill({ password: 'Strong@123' });
    await page.submit();
    await page.refuse('POST', '/users', 'Some fields need attention', 422, { email: 'This email already has an account' });
    expect(page.text).toContain('This email already has an account');
    await page.fill({ email: 'ben@org.test' });
    await page.submit();
    const sent = await page.reply('POST', '/users', { ...mia, id: 'u3' }, 201);
    expect(sent.body).toMatchObject({ name: 'Ben', email: 'ben@org.test', role: 'team_member', password: 'Strong@123' });
    expect(page.root.querySelector('app-person-form')).toBeNull();
  });

  it('edits a person without touching the password', async () => {
    const page = await open('org_admin');
    await page.click('Edit Mia');
    await page.fill({ role: 'project_manager' });
    await page.submit();
    const sent = await page.reply('PUT', '/users/u2', mia);
    expect(sent.body).toMatchObject({ role: 'project_manager' });
    expect(sent.body).not.toHaveProperty('password');
  });

  it('asks before deactivating and passes on a refusal', async () => {
    const page = await open('org_admin');
    await page.click('Deactivate Mia');
    await page.answer(false);
    page.http.expectNone((r) => r.method === 'PATCH');
    await page.click('Deactivate Mia');
    await page.answer(true);
    await page.refuse('PATCH', '/users/u2/status', 'This person manages 1 open project(s)');
    expect(page.toasts).toContain('This person manages 1 open project(s)');
  });

  it('sets a new password', async () => {
    const page = await open('org_admin');
    await page.click('Set password of Mia');
    await page.fill({ password: 'Strong@123' });
    await page.submit();
    expect((await page.reply('POST', '/users/u2/reset-password', null, 204)).body).toEqual({ password: 'Strong@123' });
    expect(page.toasts.join()).toContain('Mia is signed out');
  });
});