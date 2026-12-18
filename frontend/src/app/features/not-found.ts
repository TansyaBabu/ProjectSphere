import { Component } from '@angular/core';
import { RouterLink } from '@angular/router';

import { StateView } from '../shared/state-view';

@Component({
  selector: 'app-not-found',
  imports: [RouterLink, StateView],
  template: `<app-state title="This page does not exist" text="The address may be wrong, or the page was removed."><a class="btn" routerLink="/">Go to the start page</a></app-state>`,
})
export class NotFound {}
