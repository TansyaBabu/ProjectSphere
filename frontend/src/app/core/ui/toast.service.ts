import { Injectable, signal } from '@angular/core';

export interface Toast {
  id: number;
  kind: 'success' | 'error';
  text: string;
}

/** Short messages about what just happened. */
@Injectable({ providedIn: 'root' })
export class ToastService {
  private next = 1;
  private readonly list = signal<Toast[]>([]);
  readonly toasts = this.list.asReadonly();

  success(text: string): void {
    this.add('success', text, 4000);
  }
  error(text: string): void {
    this.add('error', text, 8000);
  }
  dismiss(id: number): void {
    this.list.update((all) => all.filter((t) => t.id !== id));
  }

  private add(kind: Toast['kind'], text: string, ms: number): void {
    if (this.list().some((t) => t.kind === kind && t.text === text)) {
      return; // several failed calls at once need one message
    }
    const id = this.next++;
    this.list.update((all) => [...all, { id, kind, text }]);
    setTimeout(() => this.dismiss(id), ms);
  }
}
