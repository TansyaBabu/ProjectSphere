import { DatePipe } from '@angular/common';
import { Component, computed, input } from '@angular/core';
import { RouterLink } from '@angular/router';

import { Project } from '../core/models/models';

/** Share of the planned time that has passed, from 0 to 100, or null without both dates. */
export function elapsed(start: string | null, end: string | null, now = new Date()): number | null {
  if (!start || !end) {
    return null;
  }
  const from = Date.parse(start);
  const to = Date.parse(end) + 86_400_000; // the end day counts in full
  return Math.min(100, Math.max(0, Math.round(((now.getTime() - from) / (to - from)) * 100)));
}

/**
 * One project as a track from its start to its end date. The bar shows how much
 * work is done and the marker where today is: a marker far ahead of the bar
 * means the project is running late.
 */
@Component({
  selector: 'app-project-track',
  imports: [RouterLink, DatePipe],
  template: `
    @let p = project();
    <div class="top">
      @if (linked()) { <a class="strong-link" [routerLink]="link()">{{ p.name }}</a> } @else { <h2>Progress</h2> }
      <span class="count">{{ p.done_count }} of {{ p.task_count }} tasks done</span>
    </div>
    <div class="track" role="img" [attr.aria-label]="summary()">
      <span class="done" [class.behind]="behind()" [style.width.%]="p.progress"></span>
      @if (time(); as t) { <span class="today" [style.left.%]="t"></span> }
    </div>
    <div class="bottom">
      @if (p.start_date && p.end_date) {
        <span>{{ p.start_date | date: 'd MMM' }}</span>
        <span [class.late]="behind()">{{ behind() ? 'Behind schedule' : 'On schedule' }}</span>
        <span>{{ p.end_date | date: 'd MMM' }}</span>
      } @else {
        <span>No dates set</span>
      }
    </div>
  `,
  styles: `
    :host { display: block; }
    .top, .bottom { display: flex; justify-content: space-between; gap: 12px; }
    .count, .bottom { color: var(--ink-soft); font-size: 13px; }
    .count { white-space: nowrap; }
    .track { position: relative; height: 10px; margin: 10px 0 8px; border-radius: 999px; background: #e3eaf2; }
    .done { position: absolute; inset: 0 auto 0 0; border-radius: 999px; background: linear-gradient(90deg, var(--blue), #3b8ff0); }
    .done.behind { background: linear-gradient(90deg, var(--red), #e0564d); }
    .today { position: absolute; top: -5px; bottom: -5px; width: 3px; margin-left: -1px; border-radius: 2px; background: var(--ink); box-shadow: 0 0 0 2px var(--paper); }
  `,
})
export class ProjectTrack {
  readonly project = input.required<Project>();
  /** Off on the project's own page, where name and link are already there. */
  readonly linked = input(true);
  protected readonly link = computed(() => ['/app/projects', this.project().id]);
  protected readonly time = computed(() => elapsed(this.project().start_date, this.project().end_date));
  /** Fifteen points of slack, so a project is not called late over one open task. */
  protected readonly behind = computed(() => {
    const t = this.time();
    return t !== null && this.project().progress < 100 && t - this.project().progress > 15;
  });
  protected readonly summary = computed(() => {
    const t = this.time();
    return `${this.project().progress}% of tasks done` + (t === null ? '' : `, ${t}% of the time has passed`);
  });
}