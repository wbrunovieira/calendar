import { describe, expect, it } from 'vitest';
import { isAllDayEvent } from './allDayEvents';

describe('isAllDayEvent', () => {
  it.each([
    ['00:00', undefined, true],
    ['00:00', null, true],
    ['00:00', '', true],
    ['00:00', '01:00', false],
    ['09:00', undefined, false],
  ])('startTime %s, endTime %s -> %s', (startTime, endTime, expected) => {
    expect(isAllDayEvent({ startTime, endTime })).toBe(expected);
  });
});
