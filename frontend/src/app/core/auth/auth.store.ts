import { Injectable, computed, inject, signal } from '@angular/core';
import { Router } from '@angular/router';
import { Observable, catchError, finalize, map, of, tap } from 'rxjs';

import { ApiService } from '../api/api.service';
import { NotificationsApi } from '../api/services';
import { LoginResponse, Me, Permission, Role } from '../models/models';

const KEY = 'projectsphere.token';

/**
 * Holds the signed-in user. What it says only shapes the screens: the server
 * checks role, permission and organization again on every request.
 *
 * The token is kept in sessionStorage, so it survives a reload but not closing the tab.
 */
@Injectable({ providedIn: 'root' })
export class AuthStore {
  private readonly api = inject(ApiService);
  private readonly router = inject(Router);
  private readonly notifications = inject(NotificationsApi);

  private readonly tokenSignal = signal<string | null>(readToken());
  private readonly userSignal = signal<Me | null>(null);

  readonly user = this.userSignal.asReadonly();
  readonly token = this.tokenSignal.asReadonly();
  readonly signedIn = computed(() => this.userSignal() !== null);
  readonly home = computed(() => (this.userSignal()?.role === 'super_admin' ? '/admin/dashboard' : '/app/dashboard'));

  /** Restores the session at startup. A token that no longer works is dropped. */
  restore(): Observable<void> {
    if (!this.tokenSignal()) {
      return of(undefined);
    }
    return this.reload().pipe(
      map(() => undefined),
      catchError(() => {
        this.clear();
        return of(undefined);
      }),
    );
  }

  reload(): Observable<Me> {
    return this.api.get<Me>('/auth/me').pipe(tap((me) => this.userSignal.set(me)));
  }

  login(email: string, password: string): Observable<LoginResponse> {
    return this.api.post<LoginResponse>('/auth/login', { email, password }).pipe(
      tap((res) => {
        this.tokenSignal.set(res.token);
        this.userSignal.set(res.user);
        writeToken(res.token);
      }),
    );
  }

  logout(): void {
    this.api
      .post<void>('/auth/logout')
      .pipe(
        catchError(() => of(undefined)), // already signed out on the server
        finalize(() => this.endSession()),
      )
      .subscribe();
  }

  /** Forgets the session and shows the login page. */
  endSession(returnUrl?: string): void {
    this.clear();
    void this.router.navigate(['/login'], { queryParams: returnUrl ? { returnUrl } : {} });
  }

  updateProfile(body: { name: string; job_title: string; phone: string }): Observable<Me> {
    return this.api.put<Me>('/auth/me', body).pipe(tap((me) => this.userSignal.set(me)));
  }

  changePassword(current: string, next: string): Observable<void> {
    return this.api.post<void>('/auth/change-password', { current_password: current, new_password: next });
  }

  hasRole(...roles: Role[]): boolean {
    const user = this.userSignal();
    return !!user && roles.includes(user.role);
  }

  can(permission: Permission): boolean {
    return this.userSignal()?.permissions.includes(permission) ?? false;
  }

  private clear(): void {
    this.tokenSignal.set(null);
    this.userSignal.set(null);
    this.notifications.reset();
    writeToken(null);
  }
}

function readToken(): string | null {
  try {
    return sessionStorage.getItem(KEY);
  } catch {
    return null; // storage can be blocked; the session then lasts until reload
  }
}

function writeToken(token: string | null): void {
  try {
    if (token) {
      sessionStorage.setItem(KEY, token);
    } else {
      sessionStorage.removeItem(KEY);
    }
  } catch {
    // see readToken
  }
}
