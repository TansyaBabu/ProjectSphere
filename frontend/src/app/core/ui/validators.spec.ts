import { FormControl, FormGroup } from '@angular/forms';

import { dateOrder, errorText, password, phone, projectCode, required } from './validators';

describe('validators', () => {
  it('treats spaces as empty', () => expect(required(new FormControl('   '))).toEqual({ required: true }));

  it.each([['Demo@1234', true], ['short1A', false], ['alllower123', false], ['ALLUPPER123', false], ['NoDigitsHere', false]])(
    'password %s', (value, ok) => expect(password(new FormControl(value)) === null).toBe(ok));

  it.each([['+91 20 5550 1200', true], ['', true], ['call me', false]])(
    'phone %s', (value, ok) => expect(phone(new FormControl(value)) === null).toBe(ok));

  it.each([['METRO', true], ['A1', true], ['1A', false], ['A', false], ['A-B', false]])(
    'project code %s', (value, ok) => expect(projectCode(new FormControl(value)) === null).toBe(ok));

  it('wants the end date on or after the start date', () => {
    const form = (a: string, b: string) => new FormGroup({ a: new FormControl(a), b: new FormControl(b) });
    expect(dateOrder('a', 'b')(form('2026-02-02', '2026-02-01'))).not.toBeNull();
    expect(dateOrder('a', 'b')(form('2026-02-02', '2026-02-02'))).toBeNull();
    expect(dateOrder('a', 'b')(form('2026-02-02', ''))).toBeNull();
  });

  it('prefers the words of the server', () => expect(errorText({ server: 'Code is taken' })).toBe('Code is taken'));
});
