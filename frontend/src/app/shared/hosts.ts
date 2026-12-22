import { Component, inject } from '@angular/core';

import { ConfirmService } from '../core/ui/confirm.service';
import { ToastService } from '../core/ui/toast.service';
import { Dialog } from './dialog';

/** Shows the question of ConfirmService. It sits once in the root component. */
@Component({
  selector: 'app-confirm-host',
  imports: [Dialog],
  template: `
    @if (confirm.request(); as r) {
      <app-dialog [heading]="r.title" (closed)="confirm.answer(false)">
        <p>{{ r.message }}</p>
        <div class="form-actions">
          <button type="button" class="btn" (click)="confirm.answer(false)">Cancel</button>
          <button type="button" class="btn" [class.btn--danger]="r.danger" [class.btn--primary]="!r.danger" (click)="confirm.answer(true)">{{ r.action }}</button>
        </div>
      </app-dialog>
    }
  `,
  styles: `.form-actions { margin-top: 24px; }`,
})
export class ConfirmHost {
  protected readonly confirm = inject(ConfirmService);
}

/** Shows the messages of ToastService. */
@Component({
  selector: 'app-toast-host',
  template: `
    <div class="stack" aria-live="polite">
      @for (toast of service.toasts(); track toast.id) {
        <div class="toast" [class.error]="toast.kind === 'error'" [attr.role]="toast.kind === 'error' ? 'alert' : 'status'">
          <span>{{ toast.text }}</span>
          <button type="button" (click)="service.dismiss(toast.id)" aria-label="Dismiss message">✕</button>
        </div>
      }
    </div>
  `,
  styles: `
    .stack { position: fixed; right: 16px; bottom: 16px; z-index: 50; display: grid; gap: 8px; width: min(380px, calc(100vw - 32px)); }
    .toast { display: flex; align-items: flex-start; justify-content: space-between; gap: 12px; padding: 12px 16px; border-radius: var(--radius-small); background: var(--green); color: #fff; box-shadow: var(--shadow-raised); }
    .error { background: var(--red); }
    button { padding: 0 4px; border: 0; background: none; color: inherit; font-size: 15px; cursor: pointer; }
  `,
})
export class ToastHost {
  protected readonly service = inject(ToastService);
}