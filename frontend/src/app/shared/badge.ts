import { Component, computed, input } from '@angular/core';

import { PRIORITY_LABELS, PROJECT_STATUS_LABELS, TASK_STATUS_LABELS } from '../core/models/labels';

const LABELS: Record<string, string> = {
  ...PROJECT_STATUS_LABELS, ...TASK_STATUS_LABELS, ...PRIORITY_LABELS, inactive: 'Inactive',
};
const TONES: Record<string, string> = {
  active: 'green', done: 'green', completed: 'green',
  in_progress: 'blue', planning: 'blue',
  in_review: 'violet',
  blocked: 'red', critical: 'red',
  on_hold: 'amber', high: 'amber',
};

/** Status or priority. The text carries the meaning; color only supports it. */
@Component({
  selector: 'app-badge',
  template: `{{ label() }}`,
  host: { '[attr.data-tone]': 'tone()' },
  styles: `
    :host { display: inline-flex; align-items: center; gap: 6px; padding: 2px 10px 2px 8px; border-radius: 999px; background: #eaeef3; color: #3c4e61; font-size: 12.5px; font-weight: 600; line-height: 1.6; white-space: nowrap; }
    :host::before { content: ''; width: 7px; height: 7px; border-radius: 50%; background: currentColor; opacity: 0.85; }
    :host([data-tone='green']) { background: var(--green-wash); color: var(--green); }
    :host([data-tone='blue']) { background: var(--blue-wash); color: var(--blue-dark); }
    :host([data-tone='violet']) { background: var(--violet-wash); color: var(--violet); }
    :host([data-tone='amber']) { background: var(--amber-wash); color: var(--amber); }
    :host([data-tone='red']) { background: var(--red-wash); color: var(--red); }
  `,
})
export class Badge {
  readonly value = input.required<string>();
  protected readonly label = computed(() => LABELS[this.value()] ?? this.value());
  protected readonly tone = computed(() => TONES[this.value()] ?? 'plain');
}