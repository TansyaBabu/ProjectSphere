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
    li { position: relative; display: grid; padding: 11px 20px 11px 40px; border-bottom: 1px solid var(--line); overflow-wrap: anywhere; }
    li:not(.muted)::before { content: ''; position: absolute; left: 20px; top: 18px; width: 8px; height: 8px; border-radius: 50%; background: var(--cyan); box-shadow: 0 0 0 3px var(--cyan-wash); }
    li.muted { padding-left: 20px; }
    li:last-child { border-bottom: 0; }
    li .muted { font-size: 13px; }
  `,
})
export class ActivityList {
  readonly entries = input.required<AuditEntry[]>();
}