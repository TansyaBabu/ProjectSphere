import { HttpErrorResponse } from '@angular/common/http';
import { FormGroup } from '@angular/forms';

import { ApiError } from '../models/models';

/** Turns any failure into the API's error shape with a message that can be shown. */
export function toApiError(err: unknown): ApiError {
  if (err instanceof HttpErrorResponse) {
    const body = err.error as { error?: ApiError } | null;
    if (body && typeof body === 'object' && body.error?.message) {
      return body.error;
    }
    if (err.status === 0 || err.status === 502 || err.status === 504) {
      return { code: 'offline', message: 'The server cannot be reached. Check your connection and try again' };
    }
  }
  return { code: 'unknown', message: 'Something went wrong. Try again' };
}

/**
 * Puts field messages from the server on the matching form controls and returns
 * the message for the top of the form, or null when every problem has a field.
 */
export function applyServerErrors(form: FormGroup, err: unknown): string | null {
  const error = toApiError(err);
  let unplaced = !error.fields;
  for (const [name, message] of Object.entries(error.fields ?? {})) {
    const control = form.get(name);
    if (control) {
      control.setErrors({ server: message });
      control.markAsTouched();
    } else {
      unplaced = true;
    }
  }
  return unplaced ? error.message : null;
}
