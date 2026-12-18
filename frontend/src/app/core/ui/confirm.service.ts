import { Injectable, signal } from '@angular/core';

export interface ConfirmRequest {
  title: string;
  message: string;
  action: string;
  danger?: boolean;
}

/** Asks before something that cannot be undone. */
@Injectable({ providedIn: 'root' })
export class ConfirmService {
  private resolve?: (yes: boolean) => void;
  private readonly current = signal<ConfirmRequest | null>(null);
  readonly request = this.current.asReadonly();

  ask(request: ConfirmRequest): Promise<boolean> {
    this.answer(false);
    this.current.set(request);
    return new Promise((resolve) => (this.resolve = resolve));
  }
  answer(yes: boolean): void {
    this.current.set(null);
    this.resolve?.(yes);
    this.resolve = undefined;
  }
}
