import { Component, input, output } from '@angular/core';

/** The loading, error and empty states of a page or panel. */
@Component({
  selector: 'app-state',
  template: `
    @switch (kind()) {
      @case ('loading') {
        <div class="loading" role="status"><span class="spinner" aria-hidden="true"></span> Loading</div>
      }
      @case ('error') {
        <div role="alert">
          <h3>This could not be loaded</h3>
          <p>{{ text() }}</p>
          <button type="button" class="btn" (click)="retry.emit()">Try again</button>
        </div>
      }
      @default {
        <div>
          <h3>{{ title() }}</h3>
          <p>{{ text() }}</p>
          <ng-content />
        </div>
      }
    }
  `,
  styles: `
    :host { display: block; padding: 40px 20px; text-align: center; color: var(--ink-soft); }
    h3 { color: var(--ink); font-size: 17px; }
    p { margin: 4px auto 0; max-width: 52ch; }
    .btn { margin-top: 16px; }
    .loading { display: inline-flex; align-items: center; gap: 10px; }
    .spinner { width: 18px; height: 18px; border: 3px solid var(--line); border-top-color: var(--blue); border-radius: 50%; animation: turn 0.8s linear infinite; }
    @keyframes turn { to { transform: rotate(1turn); } }
  `,
})
export class StateView {
  readonly kind = input<'loading' | 'error' | 'empty'>('empty');
  readonly title = input('Nothing here yet');
  readonly text = input('');
  readonly retry = output<void>();
}