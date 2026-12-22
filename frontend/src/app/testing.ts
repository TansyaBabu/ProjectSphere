import { provideHttpClient, withInterceptors } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { EnvironmentProviders, Provider, Type } from '@angular/core';
import { ComponentFixture, TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';

import { authInterceptor, errorInterceptor } from './core/auth/auth.interceptor';
import { AuthStore } from './core/auth/auth.store';
import { LoginResponse, Permission, Project, Role, Task } from './core/models/models';
import { ConfirmService } from './core/ui/confirm.service';
import { ToastService } from './core/ui/toast.service';

/** Providers and sample data for the specs. */
export const testProviders: (Provider | EnvironmentProviders)[] = [
  provideRouter([{ path: '**', children: [] }]),
  provideHttpClient(withInterceptors([errorInterceptor, authInterceptor])),
  provideHttpClientTesting(),
];

export function loginResponse(role: Role, permissions: Permission[] = []): LoginResponse {
  const platform = role === 'super_admin';
  return {
    token: 'token-1',
    expires_at: '2030-01-01T00:00:00Z',
    redirect: platform ? '/admin/dashboard' : '/app/dashboard',
    user: {
      id: 'u1', name: 'Asha Rao', email: 'asha@org.test', role, active: true, job_title: '', phone: '', last_login_at: null,
      created_at: '2026-01-01T00:00:00Z', permissions, organization: platform ? null : { id: 't1', name: 'Org', slug: 'org' },
    },
  };
}

export const sampleProject: Project = {
  id: 'p1', name: 'Metro', code: 'METRO', description: '', status: 'active', priority: 'high', start_date: '2026-01-01',
  end_date: '2026-12-31', manager: { id: 'u1', name: 'Asha Rao', role: 'project_manager', active: true }, members: [],
  member_count: 0, task_count: 4, done_count: 1, progress: 25, can_manage: true, created_at: '', updated_at: '',
};

export const sampleTask: Task = {
  id: 't1', title: 'Survey', description: '', status: 'todo', priority: 'low', due_date: null, overdue: false, completed_at: null,
  project: { id: 'p1', name: 'Metro', code: 'METRO' }, assignee: null, can_edit: false, can_delete: false, can_move: true,
  created_at: '', updated_at: '',
};

export const ALL_PERMISSIONS: Permission[] = [
  'project.create', 'project.edit', 'project.delete', 'project.members', 'task.create', 'task.edit', 'task.delete', 'task.view_all',
  'comment.create', 'attachment.upload', 'audit.view',
];

export const listOf = <T>(...items: T[]) => ({ items, total: items.length, page: 1, page_size: 20 });

/** Drives one page the way a user does: by what is written on the screen. */
export class PageTester<T> {
  readonly http = TestBed.inject(HttpTestingController);
  readonly confirm = TestBed.inject(ConfirmService);
  fixture!: ComponentFixture<T>;

  static setUp(role: Role, permissions: Permission[] = []): void {
    sessionStorage.clear();
    TestBed.configureTestingModule({ providers: testProviders });
    TestBed.inject(AuthStore).login('a@b.test', 'x').subscribe();
    TestBed.inject(HttpTestingController).expectOne('/api/v1/auth/login').flush(loginResponse(role, permissions));
  }
  async open(type: Type<T>, inputs: Record<string, unknown> = {}): Promise<this> {
    this.fixture = TestBed.createComponent(type);
    Object.entries(inputs).forEach(([key, value]) => this.fixture.componentRef.setInput(key, value));
    await this.settle();
    return this;
  }
  async settle(): Promise<void> {
    this.fixture.detectChanges();
    await new Promise((r) => setTimeout(r, 5)); // lists wait for a timer before they load
    this.fixture.detectChanges();
  }
  get root(): HTMLElement {
    return this.fixture.nativeElement as HTMLElement;
  }
  get text(): string {
    return (this.root.textContent ?? '').replace(/\s+/g, ' ');
  }
  get toasts(): string[] {
    return TestBed.inject(ToastService).toasts().map((t) => t.text);
  }
  /** Finds a button or link by its visible text or accessible name. */
  find(name: string): HTMLElement | undefined {
    return [...this.root.querySelectorAll<HTMLElement>('button, a')].find(
      (e) => e.getAttribute('aria-label') === name || (e.textContent ?? '').trim() === name);
  }
  async click(name: string): Promise<void> {
    const target = this.find(name);
    if (!target) {
      throw new Error(`No button or link "${name}" in: ${this.text}`);
    }
    target.click();
    await this.settle();
  }
  async fill(values: Record<string, string>): Promise<void> {
    for (const [name, value] of Object.entries(values)) {
      const control = this.root.querySelector<HTMLInputElement>(`[formControlName=${name}]`)!;
      control.value = value;
      control.dispatchEvent(new Event(control.tagName === 'SELECT' ? 'change' : 'input'));
    }
    await this.settle();
  }
  async change(css: string, value: string): Promise<void> {
    const control = this.root.querySelector<HTMLSelectElement>(css)!;
    control.value = value;
    control.dispatchEvent(new Event('change'));
    await this.settle();
  }
  async submit(form = 0): Promise<void> {
    this.root.querySelectorAll('form')[form].dispatchEvent(new Event('submit', { cancelable: true }));
    await this.settle();
  }
  /** Answers the one open request to this address and returns what was sent. */
  async reply(method: string, path: string, body: unknown, status = 200): Promise<{ body: unknown; query: string }> {
    const req = this.http.expectOne((r) => r.method === method && r.url === '/api/v1' + path);
    req.flush(body as object, { status, statusText: String(status) });
    await this.settle();
    return { body: req.request.body, query: req.request.params.toString() };
  }
  refuse(method: string, path: string, message: string, status = 409, fields?: Record<string, string>) {
    return this.reply(method, path, { error: { code: 'x', message, fields } }, status);
  }
  async answer(yes: boolean): Promise<void> {
    this.confirm.answer(yes);
    await this.settle();
  }
}