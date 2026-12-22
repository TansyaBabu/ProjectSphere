import { Component, computed, input } from '@angular/core';

const COLORS = ['#0b63ce', '#0e8a7e', '#7a4fd0', '#c2410c', '#be185d', '#0f766e', '#4d6a00', '#1d4ed8'];

/** Initials in a colored circle. The same name always gets the same color. The name itself is shown next to it, so this is hidden from screen readers. */
@Component({
  selector: 'app-avatar',
  template: `{{ initials() }}`,
  host: { 'aria-hidden': 'true', '[style.background]': 'color()', '[style.--size.px]': 'size()', '[class.dim]': 'dim()' },
  styles: `
    :host {
      display: inline-grid;
      flex: none;
      place-items: center;
      width: var(--size);
      height: var(--size);
      border-radius: 50%;
      color: #fff;
      font: 700 calc(var(--size) * 0.38) / 1 var(--font);
      letter-spacing: 0.02em;
      user-select: none;
    }
    :host(.dim) { filter: grayscale(1); opacity: 0.55; }
  `,
})
export class Avatar {
  readonly name = input.required<string>();
  readonly size = input(32);
  readonly dim = input(false);
  protected readonly initials = computed(() => {
    const parts = this.name().trim().split(/\s+/).filter(Boolean);
    return ((parts[0]?.[0] ?? '') + (parts.length > 1 ? parts[parts.length - 1][0] : '')).toUpperCase();
  });
  protected readonly color = computed(() => {
    let hash = 0;
    for (const ch of this.name()) {
      hash = (hash * 31 + ch.charCodeAt(0)) | 0;
    }
    return COLORS[Math.abs(hash) % COLORS.length];
  });
}