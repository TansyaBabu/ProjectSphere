import { inject } from '@angular/core';
import { CanActivateFn, Router } from '@angular/router';

import { Permission, Role } from '../models/models';
import { AuthStore } from './auth.store';

/** Lets signed-in users with one of the roles in. Others go to their own home page. */
export function roleGuard(...roles: Role[]): CanActivateFn {
  return (_route, state) => {
    const auth = inject(AuthStore);
    const router = inject(Router);
    if (!auth.signedIn()) {
      return router.createUrlTree(['/login'], { queryParams: { returnUrl: state.url } });
    }
    return auth.hasRole(...roles) || router.parseUrl(auth.home());
  };
}

/** For pages that depend on a permission the organization admin can change. */
export function permissionGuard(permission: Permission): CanActivateFn {
  return () => {
    const auth = inject(AuthStore);
    return auth.can(permission) || inject(Router).parseUrl(auth.home());
  };
}

/** Keeps signed-in users away from the login page and picks the right start page. */
export const guestGuard: CanActivateFn = () => {
  const auth = inject(AuthStore);
  return !auth.signedIn() || inject(Router).parseUrl(auth.home());
};

/** Sends the empty path to the login page or the user's dashboard. */
export const homeRedirect = () => {
  const auth = inject(AuthStore);
  return inject(Router).parseUrl(auth.signedIn() ? auth.home() : '/login');
};
