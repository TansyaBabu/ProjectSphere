import { HttpErrorResponse, HttpInterceptorFn } from '@angular/common/http';
import { inject } from '@angular/core';
import { Router } from '@angular/router';
import { catchError, throwError } from 'rxjs';

import { API } from '../api/api.service';
import { toApiError } from '../api/errors';
import { ToastService } from '../ui/toast.service';
import { AuthStore } from './auth.store';

/** Adds the token to calls to our own API. It never sends it anywhere else. */
export const authInterceptor: HttpInterceptorFn = (req, next) => {
  const token = inject(AuthStore).token();
  if (!token || !req.url.startsWith(API + '/')) {
    return next(req);
  }
  return next(req.clone({ setHeaders: { Authorization: `Bearer ${token}` } }));
};

/**
 * Handles what every screen would otherwise repeat: an ended session goes back
 * to the login page; lost connections and server faults show a message. Other
 * errors are passed on, because the screen knows best what to say.
 */
export const errorInterceptor: HttpInterceptorFn = (req, next) => {
  const auth = inject(AuthStore);
  const toast = inject(ToastService);
  const router = inject(Router);
  return next(req).pipe(
    catchError((err: unknown) => {
      if (err instanceof HttpErrorResponse) {
        if (err.status === 401 && auth.signedIn() && !req.url.endsWith('/auth/logout')) {
          auth.endSession(router.url);
          toast.error('Your session has ended. Sign in again');
        } else if (err.status === 0 || err.status >= 500) {
          toast.error(toApiError(err).message);
        }
      }
      return throwError(() => err);
    }),
  );
};
