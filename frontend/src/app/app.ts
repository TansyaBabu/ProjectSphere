import { Component } from '@angular/core';
import { RouterOutlet } from '@angular/router';

import { ConfirmHost, ToastHost } from './shared/hosts';

@Component({
  selector: 'app-root',
  imports: [RouterOutlet, ConfirmHost, ToastHost],
  template: `<router-outlet /><app-confirm-host /><app-toast-host />`,
})
export class App {}
