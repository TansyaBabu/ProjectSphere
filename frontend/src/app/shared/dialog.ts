import { Component, ElementRef, afterNextRender, input, output, viewChild } from '@angular/core';

let nextId = 1;

/** Modal dialog on the native element, which keeps focus inside and closes on Escape. */
@Component({
  selector: 'app-dialog',
  template: `
    <dialog #dialog [attr.aria-labelledby]="titleId" (cancel)="$event.preventDefault(); closed.emit()">
      <header>
        <h2 [id]="titleId">{{ heading() }}</h2>
        <button type="button" class="btn btn--quiet btn--small" (click)="closed.emit()">Close</button>
      </header>
      <div class="body"><ng-content /></div>
    </dialog>
  `,
  styles: `
    dialog { width: min(640px, calc(100vw - 24px)); max-height: calc(100dvh - 24px); padding: 0; border: 0; border-radius: 14px; color: inherit; box-shadow: 0 24px 60px rgb(11 42 74 / 0.35); }
    dialog::backdrop { background: rgb(7 29 53 / 0.5); backdrop-filter: blur(2px); }
    header { position: sticky; top: 0; z-index: 1; display: flex; align-items: center; justify-content: space-between; gap: 12px; padding: 18px 24px; border-bottom: 1px solid var(--line); background: var(--paper); }
    .body { padding: 24px; }
  `,
})
export class Dialog {
  readonly heading = input.required<string>();
  readonly closed = output<void>();
  readonly titleId = `dialog-title-${nextId++}`;
  private readonly dialog = viewChild.required<ElementRef<HTMLDialogElement>>('dialog');

  constructor() {
    afterNextRender(() => {
      const dialog = this.dialog().nativeElement;
      dialog.showModal?.();
      dialog.querySelector<HTMLElement>('.body :is(input, select, textarea, button):not(:disabled)')?.focus();
    });
  }
}