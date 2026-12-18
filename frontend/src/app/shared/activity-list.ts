import { DatePipe } from '@angular/common';
import { Component, input } from '@angular/core';

import { AuditEntry } from '../core/models/models';

/** Short list of recent events. */
@Component({
  selector: 'app-activity-list',
  imports: [DatePipe],
  template: `
    <ul>
      @for (e of entries(); track e.id) {
        <li>
          <span>{{ e.summary }}</span>
          <span class="muted">{{ e.actor_name }}, {{ e.created_at | date: 'd MMM, HH:mm' }}</span>
        </li>
      } @empty {
        <li class="muted">No activity yet.</li>
      }
    </ul>
  `,
  styles: `
    li { display: grid; padding: 10px 20px; border-bottom: 1px solid var(--line); overflow-wrap: anywhere; }
    li:last-child { border-bottom: 0; }
    li .muted { font-size: 13px; }
  `,
})
export class ActivityList {
  readonly entries = input.required<AuditEntry[]>();
}
