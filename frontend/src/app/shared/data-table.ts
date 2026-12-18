import { NgTemplateOutlet } from '@angular/common';
import { Component, Directive, TemplateRef, computed, contentChildren, inject, input } from '@angular/core';

import { ListStore } from '../core/ui/list-store';
import { StateView } from './state-view';

export interface Column {
  key: string;
  label: string;
  /** Name of the server-side sort. Leave out for columns that cannot be sorted. */
  sort?: string;
  end?: boolean;
}

/** Marks the template of one column: <ng-template appCell="name" [appCellOf]="list.items()" let-row>. */
@Directive({ selector: 'ng-template[appCell]' })
export class Cell<T> {
  readonly name = input.required<string>({ alias: 'appCell' });
  readonly appCellOf = input.required<T[]>();
  readonly template = inject<TemplateRef<{ $implicit: T }>>(TemplateRef);

  static ngTemplateContextGuard<T>(_dir: Cell<T>, _ctx: unknown): _ctx is { $implicit: T } {
    return true;
  }
}

/** Table over a ListStore with sorting, paging and all states. On phones each row becomes a block. */
@Component({
  selector: 'app-table',
  imports: [NgTemplateOutlet, StateView],
  templateUrl: './data-table.html',
  styleUrl: './data-table.scss',
})
export class DataTable<T extends { id: string }> {
  readonly store = input.required<ListStore<T>>();
  readonly columns = input.required<Column[]>();
  readonly caption = input.required<string>();
  readonly emptyTitle = input('Nothing here yet');
  readonly emptyText = input('');

  private readonly cells = contentChildren<Cell<T>>(Cell);
  protected readonly templates = computed(() => new Map(this.cells().map((c) => [c.name(), c.template])));
  protected readonly first = computed(() => (this.store().page() - 1) * this.store().pageSize + 1);
  protected readonly last = computed(() => this.first() + this.store().items().length - 1);

  protected ariaSort(column: Column): string | null {
    const sort = this.store().sort();
    if (!column.sort || sort?.key !== column.sort) {
      return null;
    }
    return sort.order === 'asc' ? 'ascending' : 'descending';
  }
}
