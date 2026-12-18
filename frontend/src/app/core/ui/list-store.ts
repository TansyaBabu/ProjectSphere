import { DestroyRef, computed, inject, signal } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { Observable, Subject, catchError, debounce, map, of, switchMap, timer } from 'rxjs';

import { Query } from '../api/api.service';
import { toApiError } from '../api/errors';
import { Page } from '../models/models';

export interface Sort {
  key: string;
  order: 'asc' | 'desc';
}

/**
 * State of one server-side list: filters, sorting, paging, loading and errors.
 * A newer request cancels the one before it, so late answers never overwrite
 * newer results. Create it in an injection context.
 */
export class ListStore<T> {
  readonly items = signal<T[]>([]);
  readonly total = signal(0);
  readonly loading = signal(true);
  readonly error = signal<string | null>(null);
  readonly page = signal(1);
  readonly sort = signal<Sort | null>(null);
  readonly filters = signal<Query>({});
  readonly filtered = computed(() => Object.values(this.filters()).some((v) => v !== '' && v !== null && v !== undefined));
  readonly pages = computed(() => Math.max(1, Math.ceil(this.total() / this.pageSize)));

  private readonly requests = new Subject<number>();

  constructor(load: (q: Query) => Observable<Page<T>>, options: { sort?: Sort; fixed?: Query } = {}, readonly pageSize = 20) {
    this.sort.set(options.sort ?? null);
    this.requests
      .pipe(
        debounce((ms) => timer(ms)),
        switchMap(() =>
          load({
            ...options.fixed,
            ...this.filters(),
            page: this.page(),
            page_size: this.pageSize,
            sort: this.sort()?.key,
            order: this.sort()?.order,
          }).pipe(
            map((page) => ({ page, error: null })),
            catchError((err: unknown) => of({ page: null, error: toApiError(err).message })),
          ),
        ),
        takeUntilDestroyed(inject(DestroyRef)),
      )
      .subscribe(({ page, error }) => {
        this.loading.set(false);
        this.error.set(error);
        if (page) {
          this.items.set(page.items);
          this.total.set(page.total);
          if (this.page() > this.pages()) {
            this.goTo(this.pages()); // the last row of the last page was removed
          }
        }
      });
    this.refresh();
  }

  refresh(delay = 0): void {
    this.loading.set(true);
    this.requests.next(delay);
  }
  filter(key: string, value: string | boolean | null): void {
    this.filters.update((f) => ({ ...f, [key]: value }));
    this.page.set(1);
    this.refresh(key === 'search' ? 300 : 0); // wait until typing pauses
  }
  clearFilters(): void {
    this.filters.set({});
    this.page.set(1);
    this.refresh();
  }
  toggleSort(key: string): void {
    const now = this.sort();
    this.sort.set({ key, order: now?.key === key && now.order === 'asc' ? 'desc' : 'asc' });
    this.page.set(1);
    this.refresh();
  }
  goTo(page: number): void {
    this.page.set(page);
    this.refresh();
  }
}
