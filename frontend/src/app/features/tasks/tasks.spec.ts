import { TestBed } from '@angular/core/testing';
import { Router } from '@angular/router';

import { Task } from '../../core/models/models';
import { PageTester, listOf, sampleProject, sampleTask } from '../../testing';
import { TaskDetail } from './task-detail';
import { TaskForm } from './task-form';
import { Tasks } from './tasks';

const author = { id: 'u1', name: 'Asha Rao', role: 'team_member' as const, active: true };
const comment = { id: 'c1', body: 'Looks fine', author, can_delete: true, created_at: '2026-01-01T10:00:00Z' };
const file = { id: 'f1', file_name: 'plan.pdf', content_type: 'application/pdf', size_bytes: 2048, uploader: author, can_delete: true, created_at: '2026-01-01T10:00:00Z' };

describe('TaskDetail', () => {
  const open = async (task: Partial<Task> = {}, permissions = ['comment.create', 'attachment.upload'] as const) => {
    PageTester.setUp('team_member', [...permissions]);
    const page = await new PageTester<TaskDetail>().open(TaskDetail, { id: 't1' });
    await page.reply('GET', '/tasks/t1', { ...sampleTask, ...task });
    await page.reply('GET', '/tasks/t1/comments', listOf(comment));
    await page.reply('GET', '/tasks/t1/attachments', [file]);
    return page;
  };

  it('shows the task, its comments and files, without buttons the user may not use', async () => {
    const page = await open();
    expect(page.text).toContain('Looks fine');
    expect(page.text).toContain('2 KB');
    expect(page.find('Edit task')).toBeUndefined();
    expect(page.find('Delete task')).toBeUndefined();
  });

  it('adds a comment, and never an empty one', async () => {
    const page = await open();
    await page.submit();
    page.http.expectNone((r) => r.method === 'POST');
    await page.fill({ body: 'Done today' });
    await page.submit();
    const sent = await page.reply('POST', '/tasks/t1/comments', { ...comment, id: 'c2', body: 'Done today' }, 201);
    expect(sent.body).toEqual({ body: 'Done today' });
    expect(page.root.querySelectorAll('.comments li').length).toBe(2);
    expect(page.root.querySelector('textarea')!.value).toBe('');
  });

  it('deletes a comment or file only after a yes', async () => {
    const page = await open();
    await page.click('Delete comment of Asha Rao');
    await page.answer(false);
    page.http.expectNone((r) => r.method === 'DELETE');
    await page.click('Delete comment of Asha Rao');
    await page.answer(true);
    await page.reply('DELETE', '/comments/c1', null, 204);
    expect(page.text).toContain('No comments yet');
    await page.click('Delete plan.pdf');
    await page.answer(true);
    await page.reply('DELETE', '/attachments/f1', null, 204);
    expect(page.text).toContain('No files yet');
  });

  it('uploads a file and shows why the server refuses one', async () => {
    const page = await open();
    const choose = async (name: string) => {
      const input = page.root.querySelector<HTMLInputElement>('input[type=file]')!;
      Object.defineProperty(input, 'files', { configurable: true, value: [new File(['x'], name)] });
      input.dispatchEvent(new Event('change'));
      await page.settle();
    };
    await choose('notes.txt');
    const sent = await page.reply('POST', '/tasks/t1/attachments', { ...file, id: 'f2', file_name: 'notes.txt' }, 201);
    expect(((sent.body as FormData).get('file') as File).name).toBe('notes.txt');
    expect(page.find('Download notes.txt')).toBeDefined();
    await choose('virus.exe');
    await page.refuse('POST', '/tasks/t1/attachments', 'This file type is not accepted', 415);
    expect(page.toasts).toContain('This file type is not accepted');
  });

  it('hands a downloaded file to the browser under its own name', async () => {
    const page = await open();
    URL.createObjectURL = vi.fn(() => 'blob:x');
    URL.revokeObjectURL = vi.fn();
    let name = '';
    const click = vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(function (this: HTMLAnchorElement) { name = this.download; });
    page.find('Download plan.pdf')!.click();
    page.http.expectOne('/api/v1/attachments/f1/download').flush(new Blob(['x']));
    expect(name).toBe('plan.pdf');
    click.mockRestore();
  });

  it('lets a manager delete the task and returns to the project', async () => {
    const page = await open({ can_delete: true, can_edit: true });
    const go = vi.spyOn(TestBed.inject(Router), 'navigate').mockResolvedValue(true);
    await page.click('Delete task');
    await page.answer(true);
    await page.reply('DELETE', '/tasks/t1', null, 204);
    expect(go).toHaveBeenCalledWith(['/app/projects', 'p1']);
  });

  it('says that a task of another organization is not found', async () => {
    PageTester.setUp('team_member');
    const page = await new PageTester<TaskDetail>().open(TaskDetail, { id: 't9' });
    await page.refuse('GET', '/tasks/t9/comments', 'Task not found', 404);
    await page.refuse('GET', '/tasks/t9/attachments', 'Task not found', 404);
    await page.refuse('GET', '/tasks/t9', 'Task not found', 404);
    expect(page.text).toContain('Task not found');
  });
});

describe('TaskForm', () => {
  const open = async (task?: Task) => {
    PageTester.setUp('project_manager');
    const page = await new PageTester<TaskForm>().open(TaskForm, { projectId: 'p1', task });
    await page.reply('GET', '/projects/p1', {
      ...sampleProject, members: [{ ...author, id: 'u2', name: 'Mia' }, { ...author, id: 'u3', name: 'Gone', active: false }] });
    return page;
  };

  it('offers the manager and active members only', async () => {
    const page = await open();
    const options = [...page.root.querySelectorAll('[formControlName=assignee_id] option')].map((o) => o.textContent);
    expect(options).toEqual(['Nobody', 'Asha Rao', 'Mia']);
  });

  it('creates a task and sends empty fields as null', async () => {
    const page = await open();
    await page.submit();
    page.http.expectNone((r) => r.method === 'POST');
    expect(page.text).toContain('This is required');
    await page.fill({ title: 'Survey' });
    await page.submit();
    const sent = await page.reply('POST', '/tasks', sampleTask, 201);
    expect(sent.body).toMatchObject({ project_id: 'p1', title: 'Survey', due_date: null, assignee_id: null });
  });

  it('keeps the values of a task being edited', async () => {
    const page = await open({ ...sampleTask, due_date: '2026-02-03', priority: 'high' });
    await page.submit();
    const sent = await page.reply('PUT', '/tasks/t1', sampleTask);
    expect(sent.body).toMatchObject({ title: 'Survey', due_date: '2026-02-03', priority: 'high' });
  });
});

describe('Tasks', () => {
  it('asks only for own tasks on "My tasks", and refreshes after a move', async () => {
    PageTester.setUp('team_member');
    const page = await new PageTester<Tasks>().open(Tasks, { mine: true, overdue: 'true' });
    const first = await page.reply('GET', '/tasks', listOf(sampleTask));
    expect(first.query).toContain('assignee_id=me');
    expect(first.query).toContain('overdue=true');
    await page.change('app-task-status select', 'done');
    const sent = await page.reply('PATCH', '/tasks/t1/status', { ...sampleTask, status: 'done' });
    expect(sent.body).toEqual({ status: 'done' });
    await page.reply('GET', '/tasks', listOf());
    expect(page.toasts).toContain('Moved to done');
  });

  it('asks for every visible task on "All tasks" and applies filters', async () => {
    PageTester.setUp('project_manager', ['task.view_all']);
    const page = await new PageTester<Tasks>().open(Tasks, { mine: false });
    expect((await page.reply('GET', '/tasks', listOf(sampleTask))).query).not.toContain('assignee_id');
    await page.change('[aria-label=Priority]', 'high');
    expect((await page.reply('GET', '/tasks', listOf())).query).toContain('priority=high');
  });
});