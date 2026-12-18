import { Component, input } from '@angular/core';
import { FormControl, FormGroup, NonNullableFormBuilder, Validators } from '@angular/forms';

import { Tenant, TenantInput } from '../../core/models/models';
import { phone, required, website } from '../../core/ui/validators';
import { FORM_KIT } from '../../shared/form-kit';

export type TenantForm = FormGroup<{ [K in keyof TenantInput]: FormControl<string> }>;

export function tenantForm(fb: NonNullableFormBuilder, t?: Tenant): TenantForm {
  return fb.group({
    name: [t?.name ?? '', [required, Validators.maxLength(120)]],
    contact_name: [t?.contact_name ?? '', [required, Validators.maxLength(120)]],
    contact_email: [t?.contact_email ?? '', [required, Validators.email]],
    contact_phone: [t?.contact_phone ?? '', phone],
    address: [t?.address ?? '', Validators.maxLength(300)],
    website: [t?.website ?? '', website],
  });
}

/** The fields of an organization, shared by the platform area and the organization's own page. */
@Component({
  selector: 'app-tenant-fields',
  imports: [...FORM_KIT],
  template: `
    <div class="form" [formGroup]="form()">
      <app-field label="Organization name" [control]="form().controls.name"><input class="control" formControlName="name" /></app-field>
      <div class="form-row">
        <app-field label="Contact person" [control]="form().controls.contact_name"><input class="control" formControlName="contact_name" /></app-field>
        <app-field label="Contact email" [control]="form().controls.contact_email"><input class="control" type="email" formControlName="contact_email" /></app-field>
        <app-field label="Contact phone" [optional]="true" [control]="form().controls.contact_phone"><input class="control" type="tel" formControlName="contact_phone" /></app-field>
        <app-field label="Website" [optional]="true" [control]="form().controls.website"><input class="control" type="url" formControlName="website" placeholder="https://" /></app-field>
      </div>
      <app-field label="Address" [optional]="true" [control]="form().controls.address"><input class="control" formControlName="address" /></app-field>
    </div>
  `,
})
export class TenantFields {
  readonly form = input.required<TenantForm>();
}
