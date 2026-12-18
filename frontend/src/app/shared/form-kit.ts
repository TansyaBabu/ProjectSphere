import { Component, Directive, computed, inject, input } from '@angular/core';
import { AbstractControl, NgControl, ReactiveFormsModule } from '@angular/forms';

import { errorText } from '../core/ui/validators';

let nextId = 1;

/** Label, hint and error message around one form control. */
@Component({
  selector: 'app-field',
  template: `
    <label>
      <span class="label">{{ label() }} @if (optional()) { <span class="muted">(optional)</span> }</span>
      <ng-content />
    </label>
    <div [id]="messageId" class="message" aria-live="polite">
      @if (invalid) { <span class="error">{{ message }}</span> }
      @else if (hint()) { <span class="muted">{{ hint() }}</span> }
    </div>
  `,
  styles: `
    :host { display: block; min-width: 0; }
    label { display: block; }
    .label { display: block; margin-bottom: 4px; font-size: 14px; font-weight: 600; }
    .label .muted { font-weight: 400; }
    .message { font-size: 13px; line-height: 1.4; }
    .message > * { display: block; margin-top: 4px; }
    .error { color: var(--red); }
  `,
})
export class Field {
  readonly label = input.required<string>();
  readonly control = input.required<AbstractControl>();
  readonly hint = input('');
  readonly optional = input(false);
  readonly messageId = `field-message-${nextId++}`;

  get invalid(): boolean {
    return this.control().touched && this.control().invalid;
  }
  get message(): string {
    return errorText(this.control().errors);
  }
}

/** Tells assistive technology about the state that Field shows. */
@Directive({
  selector: '.control[formControlName], .control[formControl]',
  host: { '[attr.aria-invalid]': 'invalid ? "true" : null', '[attr.aria-describedby]': 'messageId()' },
})
export class ControlState {
  private readonly ngControl = inject(NgControl);
  private readonly field = inject(Field, { optional: true });
  readonly messageId = computed(() => this.field?.messageId ?? null);

  get invalid(): boolean {
    return !!this.ngControl.touched && !!this.ngControl.invalid;
  }
}

export const FORM_KIT = [ReactiveFormsModule, Field, ControlState] as const;
