import { HttpTestingController } from '@angular/common/http/testing';
import { ComponentFixture, TestBed } from '@angular/core/testing';
import { Router } from '@angular/router';

import { loginResponse, testProviders } from '../../testing';
import { Login } from './login';

describe('Login', () => {
  let fixture: ComponentFixture<Login>;
  let http: HttpTestingController;
  const el = <T extends HTMLElement>(css: string) => (fixture.nativeElement as HTMLElement).querySelector<T>(css);
  const text = () => (fixture.nativeElement as HTMLElement).textContent;
  const type = (css: string, value: string) => {
    const input = el<HTMLInputElement>(css)!;
    input.value = value;
    input.dispatchEvent(new Event('input'));
  };
  const submit = async () => {
    el<HTMLButtonElement>('button[type=submit]')!.click();
    await fixture.whenStable();
  };

  beforeEach(async () => {
    sessionStorage.clear();
    TestBed.configureTestingModule({ providers: testProviders });
    http = TestBed.inject(HttpTestingController);
    fixture = TestBed.createComponent(Login);
    fixture.detectChanges();
    http.expectOne('/api/v1/settings/public').flush({ platform_name: 'Acme Hub', support_email: 'help@acme.test', max_upload_mb: 10 });
    await fixture.whenStable();
  });
  afterEach(() => http.verify());

  it('shows the platform name and offers no way to choose an organization', () => {
    expect(text()).toContain('Sign in to Acme Hub');
    expect(fixture.nativeElement.querySelectorAll('input').length).toBe(2);
    expect(el('select')).toBeNull();
  });

  it('explains what is missing and sends nothing', async () => {
    await submit();
    expect(text()!.match(/This is required/g)?.length).toBe(2);
    expect(el('input[type=email]')!.getAttribute('aria-invalid')).toBe('true');
    http.expectNone('/api/v1/auth/login');
  });

  it('refuses a malformed email', async () => {
    type('input[type=email]', 'asha');
    type('input[type=password]', 'x');
    await submit();
    expect(text()).toContain('Enter a valid email address');
  });

  for (const [role, target] of [['super_admin', '/admin/dashboard'], ['team_member', '/app/dashboard']] as const) {
    it(`takes a ${role} to ${target}`, async () => {
      const go = vi.spyOn(TestBed.inject(Router), 'navigateByUrl').mockResolvedValue(true);
      type('input[type=email]', ' asha@org.test ');
      type('input[type=password]', 'Secret@123');
      await submit();
      const req = http.expectOne('/api/v1/auth/login');
      expect(req.request.body).toEqual({ email: 'asha@org.test', password: 'Secret@123' });
      req.flush(loginResponse(role));
      expect(go).toHaveBeenCalledWith(target);
      expect(sessionStorage.getItem('projectsphere.token')).toBe('token-1');
    });
  }

  it('does not follow a return address outside the area of the user', async () => {
    const go = vi.spyOn(TestBed.inject(Router), 'navigateByUrl').mockResolvedValue(true);
    fixture.componentRef.setInput('returnUrl', '//evil.test/app/');
    type('input[type=email]', 'asha@org.test');
    type('input[type=password]', 'Secret@123');
    await submit();
    http.expectOne('/api/v1/auth/login').flush(loginResponse('team_member'));
    expect(go).toHaveBeenCalledWith('/app/dashboard');
  });

  it('shows the reason when the server refuses', async () => {
    type('input[type=email]', 'asha@org.test');
    type('input[type=password]', 'wrong');
    await submit();
    http.expectOne('/api/v1/auth/login').flush(
      { error: { code: 'unauthorized', message: 'Email or password is incorrect' } }, { status: 401, statusText: 'Unauthorized' });
    await fixture.whenStable();
    expect(el('[role=alert]')!.textContent).toContain('Email or password is incorrect');
  });
});
