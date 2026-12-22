import { TestBed } from '@angular/core/testing';
import { Router } from '@angular/router';

import { Permission, Role } from '../../core/models/models';
import { ALL_PERMISSIONS, PageTester, listOf, sampleProject, sampleTask } from '../../testing';
import { ProjectDetail } from './project-detail';
import { Projects } from './projects';

const mia = { id: 'u2', name: 'Mia', role: 'team_member' as const, active: true };
const tim = { id: 'u3', name: 'Tim', role: 'team_member' as const, active: true };

describe('ProjectDetail', () => {
  const open = async (role: Role, permissions: Permission[], managerId = 'u1') => {
    PageTester.setUp(role, permissions);
    const page = await new PageTester<ProjectDetail>().open(ProjectDetail, { id: 'p1' });
    await page.reply('GET', '/projects/p1', { ...sampleProject, manager: { ...sampleProject.manager!, id: managerId }, members: [mia] });
    expect((await page.reply('GET', '/tasks', listOf(sampleTask))).query).toContain('project_id=p1');
    return page;
  };

  it('gives the manager of the project all actions', async () => {
    const page = await open('project_manager', ALL_PERMISSIONS);
    await page.reply('GET', '/users', listOf(mia, tim));
    for (const name of ['Create task', 'Edit project', 'Delete project', 'Remove Mia']) {
      expect(page.find(name), name).toBeDefined();
    }
    expect(page.root.querySelector('.add')!.textContent).toContain('Tim');
    expect(page.root.querySelector('.add')!.textContent).not.toContain('Mia');
  });

  it('gives a manager of another project no actions', async () => {
    const page = await open('project_manager', ALL_PERMISSIONS, 'someone-else');
    for (const name of ['Create task', 'Edit project', 'Delete project', 'Remove Mia']) {
      expect(page.find(name), name).toBeUndefined();
    }
  });

  it('adds a member, and explains why one cannot be removed', async () => {
    const page = await open('org_admin', ALL_PERMISSIONS);
    await page.reply('GET', '/users', listOf(mia, tim));
    await page.change('[aria-label="Person to add"]', 'u3');
    const sent = await page.reply('POST', '/projects/p1/members', { ...sampleProject, members: [mia, tim] }, 201);
    expect(sent.body).toEqual({ user_id: 'u3' });
    expect(page.find('Remove Tim')).toBeDefined();
    await page.click('Remove Mia');
    await page.answer(true);
    await page.refuse('DELETE', '/projects/p1/members/u2', 'This person still has 2 open task(s) here. Reassign them first');
    expect(page.toasts.join()).toContain('Reassign them first');
    expect(page.find('Remove Mia')).toBeDefined();
  });

  it('deletes the project only after a yes', async () => {
    const page = await open('org_admin', ALL_PERMISSIONS);
    await page.reply('GET', '/users', listOf());
    const go = vi.spyOn(TestBed.inject(Router), 'navigate').mockResolvedValue(true);
    await page.click('Delete project');
    expect(page.confirm.request()!.message).toContain('4 tasks');
    await page.answer(false);
    page.http.expectNone((r) => r.method === 'DELETE');
    await page.click('Delete project');
    await page.answer(true);
    await page.reply('DELETE', '/projects/p1', null, 204);
    expect(go).toHaveBeenCalledWith(['/app/projects']);
  });
});

describe('Projects', () => {
  it('offers "Create project" only with the permission', async () => {
    PageTester.setUp('team_member');
    const page = await new PageTester<Projects>().open(Projects, { new: '1' });
    await page.reply('GET', '/projects', listOf());
    expect(page.find('Create project')).toBeUndefined();
    expect(page.root.querySelector('app-project-form')).toBeNull(); // not through the address either
    expect(page.text).toContain('A project manager has to add you');
  });

  it('opens the new project after creating it', async () => {
    PageTester.setUp('project_manager', ['project.create']);
    const page = await new PageTester<Projects>().open(Projects);
    const go = vi.spyOn(TestBed.inject(Router), 'navigate').mockResolvedValue(true);
    await page.reply('GET', '/projects', listOf(sampleProject));
    expect(page.text).toContain('1 of 4');
    await page.click('Create project');
    await page.reply('GET', '/users', listOf({ id: 'u1', name: 'Asha Rao', role: 'project_manager' }));
    await page.fill({ name: 'New', code: 'NEW' });
    await page.submit();
    await page.reply('POST', '/projects', { ...sampleProject, id: 'p2' }, 201);
    expect(go).toHaveBeenCalledWith(['/app/projects', 'p2']);
  });
});