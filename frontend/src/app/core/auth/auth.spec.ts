import { HttpClient } from '@angular/common/http';
import { HttpTestingController } from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';
import { ActivatedRouteSnapshot, Router, RouterStateSnapshot, UrlTree } from '@angular/router';

import { loginResponse, testProviders } from '../../testing';
import { Permission, Role } from '../models/models';
import { AuthStore } from './auth.store';
import { guestGuard, permissionGuard, roleGuard } from './guards';

describe('session, interceptors and guards', () => {
  let http: HttpTestingController;
  let auth: AuthStore;
  const signIn = (role: Role, permissions: Permission[] = []) => {
    auth.login('a@b.test', 'x').subscribe();
    http.expectOne('/api/v1/auth/login').flush(loginResponse(role, permissions));
  };
  const run = (guard: ReturnType<typeof roleGuard>, url = '/app/projects') => {
    const result = TestBed.runInInjectionContext(() => guard({} as ActivatedRouteSnapshot, { url } as RouterStateSnapshot));
    return result instanceof UrlTree ? result.toString() : result;
  };

  beforeEach(() => {
    sessionStorage.clear();
    TestBed.configureTestingModule({ providers: testProviders });
    http = TestBed.inject(HttpTestingController);
    auth = TestBed.inject(AuthStore);
  });
  afterEach(() => http.verify());

  it('adds the token to API calls and to nothing else', () => {
    signIn('team_member');
    const client = TestBed.inject(HttpClient);
    client.get('/api/v1/tasks').subscribe();
    client.get('https://other.test/api/v1/tasks').subscribe();
    expect(http.expectOne('/api/v1/tasks').request.headers.get('Authorization')).toBe('Bearer token-1');
    expect(http.expectOne('https://other.test/api/v1/tasks').request.headers.has('Authorization')).toBe(false);
  });

  it('ends the session and goes to login when the server answers 401', () => {
    signIn('team_member');
    const go = vi.spyOn(TestBed.inject(Router), 'navigate').mockResolvedValue(true);
    TestBed.inject(HttpClient).get('/api/v1/tasks').subscribe({ error: () => undefined });
    http.expectOne('/api/v1/tasks').flush(null, { status: 401, statusText: 'Unauthorized' });
    expect(auth.signedIn()).toBe(false);
    expect(sessionStorage.length).toBe(0);
    expect(go).toHaveBeenCalledWith(['/login'], expect.anything());
  });

  it('signs out locally even if the server cannot be reached', () => {
    signIn('team_member');
    auth.logout();
    http.expectOne('/api/v1/auth/logout').error(new ProgressEvent('error'));
    expect(auth.signedIn()).toBe(false);
  });

  it('keeps the areas of the roles apart', () => {
    const admin = roleGuard('super_admin');
    const tenant = roleGuard('org_admin', 'project_manager', 'team_member');
    expect(run(tenant)).toBe('/login?returnUrl=%2Fapp%2Fprojects');
    signIn('team_member');
    expect(run(tenant)).toBe(true);
    expect(run(admin)).toBe('/app/dashboard');
    expect(run(guestGuard)).toBe('/app/dashboard');
    signIn('super_admin');
    expect(run(admin)).toBe(true);
    expect(run(tenant)).toBe('/admin/dashboard');
  });

  it('opens permission pages only with the permission', () => {
    signIn('project_manager');
    expect(run(permissionGuard('audit.view'))).toBe('/app/dashboard');
    signIn('project_manager', ['audit.view']);
    expect(run(permissionGuard('audit.view'))).toBe(true);
  });
});
