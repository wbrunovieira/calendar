import { beforeEach, describe, expect, it, vi } from 'vitest';
import { render, screen } from '@testing-library/react';
import { TimeSlotView } from './TimeSlotView';
import { ALL_DAY_ROW_HEIGHT } from '@/constants/timeSlotView';
import type { Event } from '@/types/calendar';

vi.mock('@/hooks/useEventsStats', () => ({ useEventsStats: () => ({ stats: [] }) }));

const allDay = (id: string, day: string, calendarId = 'cal-1') =>
  ({
    id,
    calendarId,
    title: id,
    startTime: '00:00',
    startDate: `${day}T00:00:00.000Z`,
    isRecurring: false,
    isActive: true,
  }) as Event;

function renderDays(events: Event[]) {
  render(
    <TimeSlotView
      days={[14, 15, 16].map((day) => new Date(2026, 9, day))}
      events={events}
      categories={[]}
      categoryTypes={[]}
      selectedCalendars={['cal-1']}
      onDeleteClick={() => {}}
      daysOfWeekFull={['Dom', 'Seg', 'Ter', 'Qua', 'Qui', 'Sex', 'Sab']}
      monthNames={Array(12).fill('Mes')}
    />,
  );
  return screen.queryAllByTestId('all-day-row').map((row) => row.style.height);
}

describe('TimeSlotView all-day row', () => {
  beforeEach(() => {
    vi.spyOn(console, 'log').mockImplementation(() => {});
  });

  it('gives the hour labels and every day the height of the busiest visible day', () => {
    const heights = renderDays([
      allDay('a', '2026-10-14'),
      allDay('b', '2026-10-14'),
      allDay('c', '2026-10-15'),
      allDay('outside the view', '2026-10-20'),
      allDay('hidden 1', '2026-10-14', 'cal-2'),
    ]);
    expect(heights).toEqual(Array(4).fill(`${2 * ALL_DAY_ROW_HEIGHT}px`));
    expect(screen.queryByText('hidden 1')).toBeNull();
  });

  it('takes no space when no visible day has an all-day event', () => {
    expect(renderDays([allDay('outside the view', '2026-10-20')])).toEqual([]);
  });
});
