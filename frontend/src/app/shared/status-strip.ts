import { Component, computed, input } from '@angular/core';

import { TASK_STATUSES, TASK_STATUS_LABELS } from '../core/models/labels';
import { TaskStatus } from '../core/models/models';

/** Tasks per status as one bar with a legend. */
@Component({
  selector: 'app-status-strip',
  template: `
    <div class="strip" aria-hidden="true">
      @for (s of parts(); track s.key) {
        @if (s.count) { <span [attr.data-status]="s.key" [style.flex-grow]="s.count"></span> }
      }
    </div>
    <ul>
      @for (s of parts(); track s.key) {
        <li><span class="dot" [attr.data-status]="s.key" aria-hidden="true"></span>{{ s.label }} <strong>{{ s.count }}</strong></li>
      }
    </ul>
  `,
  styles: `
    .strip { display: flex; gap: 3px; height: 14px; overflow: hidden; border-radius: 999px; background: var(--ground); }
    .strip span { flex-basis: 0; min-width: 4px; }
    ul { display: flex; flex-wrap: wrap; gap: 6px 20px; margin-top: 12px; font-size: 14px; }
    li { display: inline-flex; align-items: center; gap: 6px; }
    .dot { width: 10px; height: 10px; border-radius: 50%; }
    [data-status='todo'] { background: #8fa1b3; }
    [data-status='in_progress'] { background: var(--blue); }
    [data-status='in_review'] { background: #8a6fd1; }
    [data-status='blocked'] { background: var(--red); }
    [data-status='done'] { background: #2f9363; }
  `,
})
export class StatusStrip {
  readonly counts = input.required<Partial<Record<TaskStatus, number>>>();
  protected readonly parts = computed(() =>
    TASK_STATUSES.map((key) => ({ key, label: TASK_STATUS_LABELS[key], count: this.counts()[key] ?? 0 })),
  );
}