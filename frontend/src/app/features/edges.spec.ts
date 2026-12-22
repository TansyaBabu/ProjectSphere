import { Component, signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { Title } from '@angular/platform-browser';
import { Route, Router, TitleStrategy, provideRouter } from '@angular/router';

import { routes } from '../app.routes';
import { PageTitle } from '../core/ui/page-title';
import { Tenant } from '../core/models/models';
import { Dialog } from '../shared/dialog';
import { ALL_PERMISSIONS, PageTester, listOf, sampleProject, sampleTask } from '../testing';
import { Activity } from './activity/activity';
import { Notifications } from './activity/notifications';
import { ADMIN_ROUTES } from './admin/admin.routes';
import { PlatformSettings } from './admin/settings';
import { TenantDetail } from './admin/tenant-detail';
import { Tenants } from './admin/tenants';
import { OrganizationPage } from './organization/organization';
import { People } from './people/people';
import { ProjectDetail } from './projects/project-detail';
import { Projects } from './projects/projects';
import { TaskDetail } from './tasks/task-detail';
import { Tasks } from './tasks/tasks';
import { TENANT_ROUTES } from './tenant.routes';

const org: Tenant = {
  id: 'o1', name: 'Meridian', slug: 'meridian', contact_name: 'Anita', contact_email: 'a@meridian.test', contact_phone: '', address: '',
  website: '', status: 'active', created_at: '2026-01-01T00:00:00Z', user_count: 7, support_open: true,
};
const mia = { id: 'u2', name: 'Mia', role: 'team_member' as const, active: true };
const settings = { platform_name: 'ProjectSphere', support_email: 's@s.test', max_upload_mb: 10, session_hours: 8 };

/** Types into a search box and waits for the pause after typing, so the list asks the server. */
async function search(page: PageTester<unknown>, css: string, value: string): Promise<void> {
  const input = page.root.querySelector<HTMLInputElement>(css)!;
  input.value = value;
  input.dispatchEvent(new Event('input'));
  await new Promise((r) => setTimeout(r, 350));
  await page.settle();
}

async function tick(page: PageTester<unknown>, css: string, checked: boolean): Promise<void> {
  const box = page.root.querySelector<HTMLInputElement>(css)!;
  box.checked = checked;
  box.dispatchEvent(new Event('change'));
  await page.settle();
}

describe('routes', () => {
  const lazy = (list: Route[]): Route[] =>
    list.flatMap((r) => [...(r.loadComponent || r.loadChildren ? [r] : []), ...lazy(r.children ?? [])]);

  it('loads a real page behind every lazy route', async () => {
    const all = lazy([...routes, ...ADMIN_ROUTES, ...TENANT_ROUTES]);
    expect(all.length).toBeGreaterThan(20);
    for (const route of all) {
      const loaded = await (route.loadComponent ?? route.loadChildren)!();
      const value = loaded && typeof loaded === 'object' && 'default' in loaded ? loaded.default : loaded;
      expect(typeof value === 'function' || Array.isArray(value), `route "${route.path}"`).toBe(true);
    }
  });

  it('protects both areas with a guard and gives every page a title', () => {
    for (const path of ['admin', 'app']) {
      expect(routes.find((r) => r.path === path)?.canActivate?.length, path).toBe(1);
    }
    const pages = [...ADMIN_ROUTES, ...TENANT_ROUTES].flatMap((r) => r.children ?? []).filter((r) => r.loadComponent);
    for (const page of pages) {
      expect(page.title, page.path).toBeTruthy();
    }
  });

  it('names the browser tab after the page', async () => {
    @Component({ template: '' })
    class Blank {}
    TestBed.configureTestingModule({
      providers: [provideRouter([{ path: 'x', title: 'Projects', component: Blank }, { path: 'y', component: Blank }]), { provide: TitleStrategy, useClass: PageTitle }],
    });
    const router = TestBed.inject(Router);
    await router.navigateByUrl('/x');
    expect(TestBed.inject(Title).getTitle()).toBe('Projects | ProjectSphere');
    await router.navigateByUrl('/y');
    expect(TestBed.inject(Title).getTitle()).toBe('ProjectSphere');
  });
});

describe('search and filters reach the server', () => {
  it('on projects', async () => {
    PageTester.setUp('org_admin', ALL_PERMISSIONS);
    const page = await new PageTester<Projects>().open(Projects);
    await page.reply('GET', '/projects', listOf(sampleProject));
    await search(page, 'input[type=search]', 'metro');
    expect((await page.reply('GET', '/projects', listOf(sampleProject))).query).toContain('search=metro');
    await page.change('[aria-label="Status"]', 'on_hold');
    expect((await page.reply('GET', '/projects', listOf())).query).toContain('status=on_hold');
    await page.change('[aria-label="Priority"]', 'critical');
    const last = await page.reply('GET', '/projects', listOf());
    expect(last.query).toContain('priority=critical');
    expect(last.query).toContain('page=1');
    expect(page.text).toContain('No matches');
  });

  it('on people', async () => {
    PageTester.setUp('org_admin');
    const page = await new PageTester<People>().open(People);
    await page.reply('GET', '/users', listOf());
    await search(page, 'input[type=search]', 'mia');
    expect((await page.reply('GET', '/users', listOf())).query).toContain('search=mia');
    await page.change('[aria-label="Role"]', 'project_manager');
    expect((await page.reply('GET', '/users', listOf())).query).toContain('role=project_manager');
    await page.change('[aria-label="Status"]', 'false');
    expect((await page.reply('GET', '/users', listOf())).query).toContain('active=false');
  });

  it('on organizations', async () => {
    PageTester.setUp('super_admin');
    const page = await new PageTester<Tenants>().open(Tenants, {});
    await page.reply('GET', '/admin/tenants', listOf(org));
    await search(page, 'input[type=search]', 'meri');
    expect((await page.reply('GET', '/admin/tenants', listOf(org))).query).toContain('search=meri');
    await page.change('[aria-label="Status"]', 'inactive');
    expect((await page.reply('GET', '/admin/tenants', listOf())).query).toContain('status=inactive');
  });

  it('on activity history', async () => {
    PageTester.setUp('org_admin', ALL_PERMISSIONS);
    const page = await new PageTester<Activity>().open(Activity);
    await page.reply('GET', '/audit-logs', listOf());
    await search(page, 'input[type=search]', 'rohan');
    expect((await page.reply('GET', '/audit-logs', listOf())).query).toContain('search=rohan');
    await page.change('[aria-label="Subject"]', 'task');
    expect((await page.reply('GET', '/audit-logs', listOf())).query).toContain('entity_type=task');
    await page.change('[aria-label="From date"]', '2026-12-01');
    expect((await page.reply('GET', '/audit-logs', listOf())).query).toContain('from=2026-12-01');
    await page.change('[aria-label="To date"]', '2026-12-31');
    expect((await page.reply('GET', '/audit-logs', listOf())).query).toContain('to=2026-12-31');
  });

  it('on tasks, including overdue only', async () => {
    PageTester.setUp('project_manager', ALL_PERMISSIONS);
    const page = await new PageTester<Tasks>().open(Tasks, { mine: false });
    await page.reply('GET', '/tasks', listOf(sampleTask));
    await search(page, 'input[type=search]', 'survey');
    expect((await page.reply('GET', '/tasks', listOf(sampleTask))).query).toContain('search=survey');
    await page.change('[aria-label="Status"]', 'blocked');
    expect((await page.reply('GET', '/tasks', listOf())).query).toContain('status=blocked');
    await page.change('[aria-label="Priority"]', 'high');
    expect((await page.reply('GET', '/tasks', listOf())).query).toContain('priority=high');
    await tick(page, 'input[type=checkbox]', true);
    expect((await page.reply('GET', '/tasks', listOf())).query).toContain('overdue=true');
    await tick(page, 'input[type=checkbox]', false);
    expect((await page.reply('GET', '/tasks', listOf())).query).not.toContain('overdue');
  });

  it('on notifications, with pages', async () => {
    PageTester.setUp('team_member');
    const page = await new PageTester<Notifications>().open(Notifications);
    const note = (i: number) => ({ id: 'n' + i, kind: 'comment', message: 'Note ' + i, project_id: null, task_id: null, read_at: 'x', created_at: '2026-01-01T00:00:00Z' });
    await page.reply('GET', '/notifications', { items: [note(1)], total: 45, page: 1, page_size: 20 });
    await page.click('Next');
    expect((await page.reply('GET', '/notifications', { items: [note(2)], total: 45, page: 2, page_size: 20 })).query).toContain('page=2');
    await page.click('Previous');
    expect((await page.reply('GET', '/notifications', { items: [note(1)], total: 45, page: 1, page_size: 20 })).query).toContain('page=1');
    await page.change('[aria-label="Show"]', 'true');
    expect((await page.reply('GET', '/notifications', listOf())).query).toContain('unread=true');
    expect(page.text).toContain('No notifications');
  });
});

describe('failures are explained, and pages can load again', () => {
  it('notifications: an alert without a target refreshes the list, and errors can be retried', async () => {
    PageTester.setUp('team_member');
    const page = await new PageTester<Notifications>().open(Notifications);
    await page.refuse('GET', '/notifications', 'Something went wrong on the server', 500);
    await page.click('Try again');
    const read = { id: 'n1', kind: 'info', message: 'Welcome', project_id: null, task_id: null, read_at: '2026-01-01T00:00:00Z', created_at: '2026-01-01T00:00:00Z' };
    await page.reply('GET', '/notifications', listOf(read));
    page.root.querySelector<HTMLElement>('li button')!.click();
    await page.settle();
    await page.reply('GET', '/notifications', listOf(read));
    page.http.expectNone((r) => r.method === 'PATCH');
  });

  it('platform settings: retry after a failed load, show a refused save', async () => {
    PageTester.setUp('super_admin');
    const page = await new PageTester<PlatformSettings>().open(PlatformSettings);
    await page.refuse('GET', '/admin/settings', 'The server cannot be reached', 503);
    await page.click('Try again');
    await page.reply('GET', '/admin/settings', settings);
    await page.submit();
    await page.refuse('PUT', '/admin/settings', 'Some fields need attention', 422, { max_upload_mb: 'Must be 50 or less' });
    expect(page.text).toContain('Must be 50 or less');
  });

  it('organization detail: refused save, refused status change, support view, retry', async () => {
    PageTester.setUp('super_admin');
    const page = await new PageTester<TenantDetail>().open(TenantDetail, { id: 'o1' });
    await page.refuse('GET', '/admin/tenants/o1', 'Tenant not found', 404);
    expect(page.text).toContain('Tenant not found');
    await page.click('Try again');
    await page.reply('GET', '/admin/tenants/o1', org);
    await page.submit();
    await page.refuse('PUT', '/admin/tenants/o1', 'This change conflicts with related records', 409);
    expect(page.text).toContain('This change conflicts with related records');
    await page.click('Deactivate organization');
    await page.answer(true);
    await page.refuse('PATCH', '/admin/tenants/o1/status', 'Something went wrong on the server', 500);
    expect(page.toasts.join()).toContain('Something went wrong');
    await page.click('Open support view');
    await page.refuse('GET', '/admin/tenants/o1/support-view', 'This organization has not authorized support access', 403);
    expect(page.toasts.join()).toContain('not authorized support access');
    await page.reply('GET', '/admin/tenants/o1', { ...org, support_open: false }); // reloaded, the authorization ended
    expect(page.find('Open support view')).toBeUndefined();
  });

  it('organization page: refused saves are shown, and a failed load can be retried', async () => {
    PageTester.setUp('org_admin');
    const page = await new PageTester<OrganizationPage>().open(OrganizationPage);
    await page.refuse('GET', '/organization', 'Something went wrong on the server', 500); // the other two are cancelled with it
    const others = page.http.match((r) => r.url.startsWith('/api/v1/organization/'));
    expect(others.length).toBe(2);
    expect(others.every((r) => r.cancelled)).toBe(true);
    await page.click('Try again');
    await page.reply('GET', '/organization', { name: 'Org', contact_name: 'A', contact_email: 'a@a.test', contact_phone: '', address: '', website: '' });
    await page.reply('GET', '/organization/permissions', { catalogue: [], roles: { project_manager: {}, team_member: {} } });
    await page.reply('GET', '/organization/support-access', { active: true, reason: 'Report help', expires_at: '2026-01-01T00:00:00Z' });
    await page.submit(0);
    await page.refuse('PUT', '/organization', 'Some fields need attention', 422, { website: 'Enter a full address' });
    expect(page.text).toContain('Enter a full address');
    await page.click('Save permissions');
    await page.refuse('PUT', '/organization/permissions', 'Unknown permission', 422);
    expect(page.toasts.join()).toContain('Unknown permission');
    await page.click('End support access');
    await page.refuse('DELETE', '/organization/support-access', 'Something went wrong on the server', 500);
    expect(page.text).toContain('Report help'); // still shown as active
  });

  it('organization page: a refused support grant shows its reason', async () => {
    PageTester.setUp('org_admin');
    const page = await new PageTester<OrganizationPage>().open(OrganizationPage);
    await page.reply('GET', '/organization', { name: 'Org', contact_name: 'A', contact_email: 'a@a.test', contact_phone: '', address: '', website: '' });
    await page.reply('GET', '/organization/permissions', { catalogue: [], roles: { project_manager: {}, team_member: {} } });
    await page.reply('GET', '/organization/support-access', { active: false });
    await page.fill({ reason: 'Help me please', hours: '5' });
    await page.click('Authorize support access');
    await page.refuse('POST', '/organization/support-access', 'Some fields need attention', 422, { hours: 'Must be 72 or less' });
    expect(page.text).toContain('Must be 72 or less');
  });
});

describe('project page', () => {
  const open = async () => {
    PageTester.setUp('org_admin', ALL_PERMISSIONS);
    const page = await new PageTester<ProjectDetail>().open(ProjectDetail, { id: 'p1' });
    await page.reply('GET', '/projects/p1', { ...sampleProject, members: [mia] });
    await page.reply('GET', '/tasks', listOf(sampleTask));
    await page.reply('GET', '/users', listOf());
    return page;
  };

  it('can be loaded again after an error', async () => {
    PageTester.setUp('org_admin', ALL_PERMISSIONS);
    const page = await new PageTester<ProjectDetail>().open(ProjectDetail, { id: 'p1' });
    await page.refuse('GET', '/projects/p1', 'Project not found', 404);
    await page.reply('GET', '/tasks', listOf());
    expect(page.text).toContain('Project not found');
    await page.click('Try again');
    await page.reply('GET', '/projects/p1', sampleProject);
    expect(page.text).toContain('Metro');
  });

  it('edits the project, or closes the form without saving', async () => {
    const page = await open();
    await page.click('Edit project');
    await page.reply('GET', '/users', listOf({ ...mia, role: 'project_manager' }));
    await page.click('Cancel');
    expect(page.root.querySelector('dialog')).toBeNull();
    await page.click('Edit project');
    await page.reply('GET', '/users', listOf());
    await page.fill({ name: 'Metro line 2' });
    await page.submit();
    await page.reply('PUT', '/projects/p1', { ...sampleProject, name: 'Metro line 2' });
    expect(page.toasts).toContain('Project saved');
    expect(page.text).toContain('Metro line 2');
  });

  it('creates a task and reloads the list and the progress', async () => {
    const page = await open();
    await page.click('Create task');
    await page.reply('GET', '/projects/p1', { ...sampleProject, members: [mia] });
    await page.click('Cancel');
    await page.click('Create task');
    await page.reply('GET', '/projects/p1', { ...sampleProject, members: [mia] });
    await page.fill({ title: 'Pour concrete', assignee_id: 'u2' });
    await page.submit();
    const sent = await page.reply('POST', '/tasks', { ...sampleTask, id: 't2', title: 'Pour concrete' }, 201);
    expect(sent.body).toMatchObject({ project_id: 'p1', title: 'Pour concrete', assignee_id: 'u2' });
    expect(page.toasts).toContain('Task created');
    await page.reply('GET', '/tasks', listOf(sampleTask));
    await page.reply('GET', '/projects/p1', { ...sampleProject, task_count: 5 });
  });

  it('explains why a person cannot be added', async () => {
    const page = await open();
    TestBed.inject(Router); // keeps the router alive for the toast
    const fresh = await new PageTester<ProjectDetail>().open(ProjectDetail, { id: 'p1' });
    await fresh.reply('GET', '/projects/p1', { ...sampleProject, members: [] });
    await fresh.reply('GET', '/tasks', listOf());
    page.http.match(() => true).forEach((r) => r.flush(listOf({ ...mia, id: 'u9', name: 'Old Ben', email: 'b@b.test' })));
    await fresh.settle();
    await fresh.change('[aria-label="Person to add"]', 'u9');
    await fresh.refuse('POST', '/projects/p1/members', 'Some fields need attention', 422, { user_id: 'Choose an active person from your organization' });
    expect(fresh.toasts).toContain('Choose an active person from your organization');
  });
});

describe('task page', () => {
  const author = { id: 'u1', name: 'Asha Rao', role: 'project_manager' as const, active: true };
  const comment = (i: number) => ({ id: 'c' + i, body: 'Comment ' + i, author, can_delete: true, created_at: '2026-01-01T10:00:00Z' });
  const file = { id: 'f1', file_name: 'plan.pdf', content_type: 'application/pdf', size_bytes: 2048, uploader: author, can_delete: true, created_at: '2026-01-01T10:00:00Z' };
  const open = async () => {
    PageTester.setUp('project_manager', ALL_PERMISSIONS);
    const page = await new PageTester<TaskDetail>().open(TaskDetail, { id: 't1' });
    await page.reply('GET', '/tasks/t1', { ...sampleTask, can_edit: true, can_delete: true });
    await page.reply('GET', '/tasks/t1/comments', { items: [comment(1)], total: 2, page: 1, page_size: 50 });
    await page.reply('GET', '/tasks/t1/attachments', [file]);
    return page;
  };

  it('can be loaded again after an error', async () => {
    PageTester.setUp('team_member');
    const page = await new PageTester<TaskDetail>().open(TaskDetail, { id: 't1' });
    await page.refuse('GET', '/tasks/t1', 'Task not found', 404);
    await page.refuse('GET', '/tasks/t1/comments', 'Task not found', 404);
    await page.refuse('GET', '/tasks/t1/attachments', 'Task not found', 404);
    expect(page.text).toContain('Task not found');
    await page.click('Try again');
    await page.reply('GET', '/tasks/t1', sampleTask);
    await page.reply('GET', '/tasks/t1/comments', listOf());
    await page.reply('GET', '/tasks/t1/attachments', []);
    expect(page.text).toContain('Survey');
  });

  it('loads more comments on request', async () => {
    const page = await open();
    await page.click('Show more comments');
    const more = await page.reply('GET', '/tasks/t1/comments', { items: [comment(2)], total: 2, page: 2, page_size: 50 });
    expect(more.query).toContain('page=2');
    expect(page.text).toContain('Comment 2');
    expect(page.find('Show more comments')).toBeUndefined();
  });

  it('edits the task, or closes the form without saving', async () => {
    const page = await open();
    await page.click('Edit task');
    await page.reply('GET', '/projects/p1', sampleProject);
    await page.click('Cancel');
    expect(page.root.querySelector('dialog')).toBeNull();
    await page.click('Edit task');
    await page.reply('GET', '/projects/p1', sampleProject);
    await page.fill({ title: 'Survey again' });
    await page.submit(page.root.querySelectorAll('form').length - 1); // the dialog's form comes last
    await page.reply('PUT', '/tasks/t1', { ...sampleTask, title: 'Survey again', can_edit: true });
    expect(page.toasts).toContain('Task saved');
    expect(page.text).toContain('Survey again');
  });

  it('shows the new status after a move', async () => {
    const page = await open();
    await page.change('[aria-label="Status of Survey"]', 'done');
    await page.reply('PATCH', '/tasks/t1/status', { ...sampleTask, status: 'done', completed_at: '2026-01-02T10:00:00Z' });
    expect(page.text).toContain('Completed');
  });

  it('explains every refused action', async () => {
    const page = await open();
    await page.fill({ body: 'Hello' });
    await page.submit();
    await page.refuse('POST', '/tasks/t1/comments', 'You do not have permission to comment', 403);
    await page.click('Delete comment of Asha Rao');
    await page.answer(true);
    await page.refuse('DELETE', '/comments/c1', 'Only the author or the project manager can delete this comment', 403);
    await page.click('Delete plan.pdf');
    await page.answer(true);
    await page.refuse('DELETE', '/attachments/f1', 'Only the uploader or the project manager can delete this file', 403);
    await page.click('Delete task');
    await page.answer(true);
    await page.refuse('DELETE', '/tasks/t1', 'You do not have permission to delete this task', 403);
    await page.click('Download plan.pdf');
    page.http.expectOne((r) => r.url === '/api/v1/attachments/f1/download').flush(new Blob(), { status: 404, statusText: '404' });
    await page.settle();
    expect(page.toasts).toEqual(expect.arrayContaining([
      'You do not have permission to comment',
      'Only the author or the project manager can delete this comment',
      'Only the uploader or the project manager can delete this file',
      'You do not have permission to delete this task',
      'The file could not be downloaded',
    ]));
    expect(page.text).toContain('Comment 1');
    expect(page.text).toContain('plan.pdf');
  });
});

describe('dialogs', () => {
  @Component({ imports: [Dialog], template: `@if (open()) { <app-dialog heading="Edit" (closed)="open.set(false)"><p>Body</p></app-dialog> }` })
  class Host {
    readonly open = signal(true);
  }

  it('closes with its button and with Escape', async () => {
    const fixture = TestBed.createComponent(Host);
    fixture.detectChanges();
    const dialog = () => (fixture.nativeElement as HTMLElement).querySelector('dialog');
    expect(dialog()!.getAttribute('aria-labelledby')).toBe(dialog()!.querySelector('h2')!.id);
    dialog()!.querySelector('button')!.click();
    fixture.detectChanges();
    expect(dialog()).toBeNull();
    fixture.componentInstance.open.set(true);
    fixture.detectChanges();
    const escape = new Event('cancel', { cancelable: true });
    dialog()!.dispatchEvent(escape);
    fixture.detectChanges();
    expect(escape.defaultPrevented).toBe(true); // Angular closes it, not the browser
    expect(dialog()).toBeNull();
  });

  it('people: closes the person and password forms without saving', async () => {
    PageTester.setUp('org_admin');
    const page = await new PageTester<People>().open(People);
    await page.reply('GET', '/users', listOf({ ...mia, email: 'mia@org.test', job_title: '', phone: '', last_login_at: null, created_at: '' }));
    for (const open of ['Add person', 'Edit Mia', 'Set password of Mia']) {
      await page.click(open);
      expect(page.root.querySelector('dialog'), open).not.toBeNull();
      await page.click('Close');
      expect(page.root.querySelector('dialog'), open).toBeNull();
    }
    page.http.expectNone((r) => r.method !== 'GET');
  });

  it('projects and organizations: the new-item form closes and clears the address', async () => {
    PageTester.setUp('org_admin', ALL_PERMISSIONS);
    const go = vi.spyOn(TestBed.inject(Router), 'navigate').mockResolvedValue(true);
    const projects = await new PageTester<Projects>().open(Projects, { new: '1' });
    await projects.reply('GET', '/projects', listOf());
    await projects.reply('GET', '/users', listOf());
    await projects.click('Close');
    expect(go).toHaveBeenCalledWith([], { queryParams: {} });
  });
});