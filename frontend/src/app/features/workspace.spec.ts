import { TestBed } from '@angular/core/testing';
import { Router } from '@angular/router';

import { NotificationsApi } from '../core/api/services';
import { AuthStore } from '../core/auth/auth.store';
import { Shell } from '../layout/shell';
import { ConfirmHost, ToastHost } from '../shared/hosts';
import { ToastService } from '../core/ui/toast.service';
import { ALL_PERMISSIONS, PageTester, listOf, sampleProject, sampleTask } from '../testing';
import { Profile } from './account/profile';
import { Activity } from './activity/activity';
import { Notifications } from './activity/notifications';
import { DashboardPage } from './dashboard/dashboard';
import { OrganizationPage } from './organization/organization';

const event = { id: 'e1', actor_name: 'Rohan', action: 'task.created', entity_type: 'task', entity_id: null, project_id: null, summary: 'Created task Survey', ip: '10.0.0.1', created_at: '2026-01-01T00:00:00Z' };

describe('Shell', () => {
  const menu = async (...who: Parameters<typeof PageTester.setUp>) => {
    PageTester.setUp(...who);
    const page = await new PageTester<Shell>().open(Shell);
    const links = [...page.root.querySelectorAll('nav li')].map((e) => e.textContent!.trim());
    page.fixture.destroy(); // stops the notification timer
    TestBed.resetTestingModule();
    return links;
  };

  it('shows each role its own menu', async () => {
    expect(await menu('super_admin')).toEqual(['Dashboard', 'Organizations', 'Activity', 'Settings']);
    expect(await menu('team_member', ['comment.create'])).toEqual(['Dashboard', 'Projects', 'My tasks']);
    expect(await menu('project_manager', ALL_PERMISSIONS)).toEqual(['Dashboard', 'Projects', 'My tasks', 'All tasks', 'People', 'Activity']);
    expect(await menu('org_admin', ALL_PERMISSIONS)).toContain('Organization');
  });

  it('shows the unread number and signs out', async () => {
    PageTester.setUp('team_member');
    const page = await new PageTester<Shell>().open(Shell);
    await page.reply('GET', '/notifications/unread-count', { unread: 120 });
    expect(page.text).toContain('99+');
    await page.click('Sign out');
    await page.reply('POST', '/auth/logout', null, 204);
    expect(TestBed.inject(AuthStore).signedIn()).toBe(false);
    expect(TestBed.inject(NotificationsApi).unread()).toBe(0);
    page.fixture.destroy();
  });
});

describe('Dashboard', () => {
  const data = {
    projects: 1, tasks: 4, completed_tasks: 1, overdue_tasks: 9, my_open_tasks: 2, projects_by_status: { active: 1 }, tasks_by_status: { todo: 3, done: 1 },
    project_progress: [sampleProject], overdue: [{ ...sampleTask, overdue: true, due_date: '2026-01-01' }], recent_activity: [event],
  };

  it('shows projects, overdue work and history to a manager', async () => {
    PageTester.setUp('project_manager', ALL_PERMISSIONS);
    const page = await new PageTester<DashboardPage>().open(DashboardPage);
    await page.reply('GET', '/dashboard', data);
    expect(page.text).toContain('1 of 4 tasks done');
    expect(page.text).toContain('Created task Survey');
    expect(page.find('View all 9')!.getAttribute('href')).toBe('/app/tasks?overdue=true');
  });

  it('speaks of own work to a member and leaves out the history', async () => {
    PageTester.setUp('team_member');
    const page = await new PageTester<DashboardPage>().open(DashboardPage);
    await page.reply('GET', '/dashboard', data);
    expect(page.text).toContain('Your overdue tasks');
    expect(page.text).not.toContain('Recent activity');
    expect(page.find('View all 9')!.getAttribute('href')).toBe('/app/my-tasks?overdue=true');
  });
});

describe('OrganizationPage', () => {
  const open = async () => {
    PageTester.setUp('org_admin');
    const page = await new PageTester<OrganizationPage>().open(OrganizationPage);
    await page.reply('GET', '/organization', { name: 'Org', contact_name: 'A', contact_email: 'a@a.test', contact_phone: '', address: '', website: '' });
    await page.reply('GET', '/organization/permissions', {
      catalogue: [{ key: 'task.create', label: 'Create tasks', description: 'Add tasks' }],
      roles: { project_manager: { 'task.create': true }, team_member: { 'task.create': false } } });
    await page.reply('GET', '/organization/support-access', { active: false });
    return page;
  };

  it('changes one permission of one role', async () => {
    const page = await open();
    const box = page.root.querySelector<HTMLInputElement>('[aria-label="Create tasks, Team member"]')!;
    expect(box.checked).toBe(false);
    box.click();
    await page.click('Save permissions');
    const roles = { project_manager: { 'task.create': true }, team_member: { 'task.create': true } };
    expect((await page.reply('PUT', '/organization/permissions', { catalogue: [], roles })).body).toEqual({ roles });
  });

  it('authorizes support with a reason, and ends it', async () => {
    const page = await open();
    await page.submit(1);
    expect(page.text).toContain('This is required');
    await page.fill({ reason: 'Help with a report', hours: '2' });
    await page.submit(1);
    const sent = await page.reply('POST', '/organization/support-access', { active: true, reason: 'Help with a report', expires_at: '2026-01-01T00:00:00Z' }, 201);
    expect(sent.body).toEqual({ reason: 'Help with a report', hours: 2 });
    await page.click('End support access');
    await page.reply('DELETE', '/organization/support-access', null, 204);
    expect(page.find('Authorize support access')).toBeDefined();
  });

  it('saves the profile and refreshes the name in the header', async () => {
    const page = await open();
    await page.fill({ name: 'Org Ltd' });
    await page.submit(0);
    expect((await page.reply('PUT', '/organization', {})).body).toMatchObject({ name: 'Org Ltd' });
    page.http.expectOne('/api/v1/auth/me');
  });
});

describe('Activity', () => {
  it('reads platform events for a super admin, and hides addresses from managers', async () => {
    PageTester.setUp('super_admin');
    const admin = await new PageTester<Activity>().open(Activity);
    await admin.reply('GET', '/admin/audit-logs', listOf(event));
    expect(admin.text).toContain('10.0.0.1');
    admin.fixture.destroy();
    TestBed.resetTestingModule();

    PageTester.setUp('project_manager', ['audit.view']);
    const page = await new PageTester<Activity>().open(Activity);
    await page.reply('GET', '/audit-logs', listOf(event));
    expect(page.text).not.toContain('Address');
    await page.change('[aria-label="From date"]', '2026-01-01');
    expect((await page.reply('GET', '/audit-logs', listOf())).query).toContain('from=2026-01-01');
  });
});

describe('Notifications', () => {
  const note = { id: 'n1', kind: 'comment', message: 'Mia commented', project_id: 'p1', task_id: 't1', read_at: null, created_at: '2026-01-01T00:00:00Z' };

  it('marks a notification as read and opens its task', async () => {
    PageTester.setUp('team_member');
    const page = await new PageTester<Notifications>().open(Notifications);
    const go = vi.spyOn(TestBed.inject(Router), 'navigate').mockResolvedValue(true);
    await page.reply('GET', '/notifications', listOf(note));
    page.root.querySelector<HTMLElement>('li button')!.click();
    await page.reply('PATCH', '/notifications/n1/read', null, 204);
    expect(go).toHaveBeenCalledWith(['/app/tasks', 't1']);
  });

  it('marks everything as read', async () => {
    PageTester.setUp('team_member');
    const page = await new PageTester<Notifications>().open(Notifications);
    await page.reply('GET', '/notifications', listOf(note));
    TestBed.inject(NotificationsApi).refresh().subscribe();
    await page.reply('GET', '/notifications/unread-count', { unread: 1 });
    await page.click('Mark all as read');
    await page.reply('POST', '/notifications/read-all', null, 204);
    await page.reply('GET', '/notifications', listOf({ ...note, read_at: '2026-01-01T00:00:00Z' }));
    expect(page.text).toContain('You have read everything');
  });
});

describe('Profile', () => {
  it('saves details and changes the password', async () => {
    PageTester.setUp('team_member');
    const page = await new PageTester<Profile>().open(Profile);
    await page.fill({ job_title: 'Engineer' });
    await page.submit(0);
    expect((await page.reply('PUT', '/auth/me', TestBed.inject(AuthStore).user())).body).toEqual({ name: 'Asha Rao', job_title: 'Engineer', phone: '' });
    await page.fill({ current_password: 'Wrong@123', new_password: 'Strong@123' });
    await page.submit(1);
    await page.refuse('POST', '/auth/change-password', 'x', 422, { current_password: 'This is not your current password' });
    expect(page.text).toContain('This is not your current password');
    await page.fill({ current_password: 'Right@123' });
    await page.submit(1);
    expect((await page.reply('POST', '/auth/change-password', null, 204)).body).toEqual({ current_password: 'Right@123', new_password: 'Strong@123' });
  });
});

describe('session restore', () => {
  it('drops a token that no longer works', () => {
    sessionStorage.setItem('projectsphere.token', 'old');
    TestBed.resetTestingModule();
    PageTester.setUp('team_member');
    const auth = TestBed.inject(AuthStore);
    auth.restore().subscribe();
    new PageTester().http.expectOne('/api/v1/auth/me').flush(null, { status: 401, statusText: 'Unauthorized' });
    expect(auth.token()).toBeNull();
  });
});

describe('messages and questions', () => {
  it('answers a question with yes or no', async () => {
    PageTester.setUp('org_admin');
    const page = await new PageTester<ConfirmHost>().open(ConfirmHost);
    const answer = page.confirm.ask({ title: 'Delete?', message: 'Gone for good', action: 'Delete it', danger: true });
    await page.settle();
    expect(page.text).toContain('Gone for good');
    await page.click('Delete it');
    expect(await answer).toBe(true);
    const second = page.confirm.ask({ title: 'Delete?', message: '', action: 'Delete it' });
    await page.settle();
    await page.click('Cancel');
    expect(await second).toBe(false);
  });

  it('shows the same message once and can dismiss it', async () => {
    PageTester.setUp('org_admin');
    const page = await new PageTester<ToastHost>().open(ToastHost);
    const toast = TestBed.inject(ToastService);
    toast.error('Offline');
    toast.error('Offline');
    await page.settle();
    expect(page.root.querySelectorAll('[role=alert]').length).toBe(1);
    await page.click('Dismiss message');
    expect(page.text).not.toContain('Offline');
  });
});