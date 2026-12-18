import { AbstractControl, ValidationErrors, ValidatorFn, Validators } from '@angular/forms';

/** Required, and not only spaces. */
export const required: ValidatorFn = (c) =>
  typeof c.value === 'string' && !c.value.trim() ? { required: true } : Validators.required(c);

/** The same rule as the server: auth.PasswordProblem. */
export const password: ValidatorFn = (c) => {
  const v = (c.value ?? '') as string;
  if (!v) {
    return null;
  }
  if (v.length < 8) {
    return { password: 'Use at least 8 characters' };
  }
  return /[a-z]/.test(v) && /[A-Z]/.test(v) && /\d/.test(v)
    ? null
    : { password: 'Include an upper-case letter, a lower-case letter and a number' };
};

export const phone: ValidatorFn = (c) =>
  !c.value || /^\+?[0-9][0-9 ()-]{5,}$/.test(c.value) ? null : { phone: 'Enter a valid phone number' };

export const website: ValidatorFn = (c) =>
  !c.value || /^https?:\/\/\S+$/.test(c.value) ? null : { website: 'Start with http:// or https://' };

export const projectCode: ValidatorFn = (c) =>
  !c.value || /^[A-Za-z][A-Za-z0-9]{1,11}$/.test(c.value)
    ? null
    : { code: 'Use 2 to 12 letters and numbers, starting with a letter' };

/** For a form with two dates that must be in order. */
export function dateOrder(start: string, end: string): ValidatorFn {
  return (group: AbstractControl): ValidationErrors | null => {
    const a = group.get(start)?.value as string;
    const b = group.get(end)?.value as string;
    return a && b && b < a ? { dateOrder: 'The end date must be on or after the start date' } : null;
  };
}

/** The message for the first problem of a control. */
export function errorText(errors: ValidationErrors | null): string {
  if (!errors) {
    return '';
  }
  if (errors['required']) {
    return 'This is required';
  }
  if (errors['email']) {
    return 'Enter a valid email address';
  }
  if (errors['maxlength']) {
    return `Use at most ${errors['maxlength'].requiredLength} characters`;
  }
  if (errors['minlength']) {
    return `Use at least ${errors['minlength'].requiredLength} characters`;
  }
  if (errors['min']) {
    return `Must be ${errors['min'].min} or more`;
  }
  if (errors['max']) {
    return `Must be ${errors['max'].max} or less`;
  }
  const custom = Object.values(errors).find((v) => typeof v === 'string');
  return (custom as string | undefined) ?? 'This value is not valid';
}
