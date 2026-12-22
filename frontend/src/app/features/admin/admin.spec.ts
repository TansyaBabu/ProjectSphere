import { Tenant } from '../../core/models/models';
import { PageTester, listOf, sampleProject } from '../../testing';
import { AdminDashboard } from './admin-dashboard';
import { PlatformSettings } from './settings';
import { TenantDetail } from './tenant-detail';
import { Tenants } from './tenants';

const org: Tenant = {
  id: 'o1', name: 'Meridian', slug: 'meridian', contact_name: 'Anita', contact_email: 'a@meridian.test', contact_phone: '', address: '',
  website: '', status: 'active', created_at: '2026-01-01T00:00:00Z', user_count: 7, support_open: false,
};

describe('platform area', () => {
  beforeEach(() => PageTester.setUp('super_admin'));

  it('shows the number of tenants and the list with contacts', async () => {
    const page = await new PageTester<AdminDashboard>().open(AdminDashboard);
    await page.reply('GET', '/admin/dashboard', { tenants: 3, active_tenants: 2, inactive_tenants: 1, users: 12, projects: 5, tasks: 18, recent_activity: [] });
    await page.reply('GET', '/admin/tenants', listOf(org));
    expect(page.text).toContain('Registered organizations3');
    expect(page.text).toContain('a@meridian.test');
  });

  it('offers to load the dashboard again after an error', async () => {
    const page = await new PageTester<AdminDashboard>().open(AdminDashboard);
    await page.refuse('GET', '/admin/dashboard', 'Something went wrong on the server', 500);
    expect(page.text).toContain('This could not be loaded');
    await page.click('Try again');
    page.http.expectOne('/api/v1/admin/dashboard');
  });

  it('registers an organization with its first admin', async () => {
    const page = await new PageTester<Tenants>().open(Tenants, { new: '1' });
    await page.reply('GET', '/admin/tenants', listOf());
    await page.submit();
    page.http.expectNone((r) => r.method === 'POST');
    await page.fill({ name: 'Aster', contact_name: 'Olga', contact_email: 'o@aster.test', admin_name: 'Olga', admin_email: 'o@aster.test', admin_password: 'Strong@123' });
    await page.submit();
    await page.refuse('POST', '/admin/tenants', 'Some fields need attention', 422, { admin_email: 'This email already has an account' });
    expect(page.text).toContain('This email already has an account');
    await page.fill({ admin_email: 'olga@aster.test' });
    await page.submit();
    const sent = await page.reply('POST', '/admin/tenants', { ...org, name: 'Aster' }, 201);
    expect(sent.body).toMatchObject({ name: 'Aster', admin_email: 'olga@aster.test', slug: '' });
    expect((await page.reply('GET', '/admin/tenants', listOf(org))).query).toContain('page=1');
  });

  it('asks before deactivating a tenant', async () => {
    const page = await new PageTester<TenantDetail>().open(TenantDetail, { id: 'o1' });
    await page.reply('GET', '/admin/tenants/o1', org);
    await page.click('Deactivate organization');
    await page.answer(false);
    page.http.expectNone((r) => r.method === 'PATCH');
    await page.click('Deactivate organization');
    await page.answer(true);
    expect((await page.reply('PATCH', '/admin/tenants/o1/status', { ...org, status: 'inactive' })).body).toEqual({ active: false });
    expect(page.find('Activate organization')).toBeDefined();
  });

  it('saves the contact details of a tenant', async () => {
    const page = await new PageTester<TenantDetail>().open(TenantDetail, { id: 'o1' });
    await page.reply('GET', '/admin/tenants/o1', org);
    await page.fill({ contact_phone: 'abc' });
    await page.submit();
    expect(page.text).toContain('Enter a valid phone number');
    await page.fill({ contact_phone: '+91 20 5550 1200' });
    await page.submit();
    expect((await page.reply('PUT', '/admin/tenants/o1', org)).body).toMatchObject({ contact_phone: '+91 20 5550 1200' });
  });

  it('has no support view without authorization, and a read-only one with it', async () => {
    const closed = await new PageTester<TenantDetail>().open(TenantDetail, { id: 'o1' });
    await closed.reply('GET', '/admin/tenants/o1', org);
    expect(closed.find('Open support view')).toBeUndefined();
    expect(closed.text).toContain("cannot see this organization's projects");
    closed.fixture.destroy();

    const page = await new PageTester<TenantDetail>().open(TenantDetail, { id: 'o1' });
    await page.reply('GET', '/admin/tenants/o1', { ...org, support_open: true });
    await page.click('Open support view');
    await page.reply('GET', '/admin/tenants/o1/support-view', {
      tenant: org, access: { active: true, reason: 'Report help', granted_by: 'Anita', expires_at: '2026-01-02T00:00:00Z' },
      projects_by_status: {}, tasks_by_status: { todo: 2 }, projects: [sampleProject], users: [] });
    expect(page.text).toContain('authorized by Anita');
    expect(page.text).toContain('Metro');
  });

  it('checks the limits of the platform settings', async () => {
    const page = await new PageTester<PlatformSettings>().open(PlatformSettings);
    await page.reply('GET', '/admin/settings', { platform_name: 'PS', support_email: 's@s.test', max_upload_mb: 10, session_hours: 8 });
    await page.fill({ max_upload_mb: '500' });
    await page.submit();
    expect(page.text).toContain('Must be 50 or less');
    await page.fill({ max_upload_mb: '20' });
    await page.submit();
    expect((await page.reply('PUT', '/admin/settings', {})).body).toMatchObject({ max_upload_mb: 20, session_hours: 8 });
    expect(page.toasts).toContain('Settings saved');
  });
});