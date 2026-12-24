import { beforeEach, describe, expect, it, vi } from 'vitest';
import { fireEvent, render, screen } from '@testing-library/react';
import TimeSlotDayColumn from './TimeSlotDayColumn';
import type { Event } from '@/types/calendar';

function makeEvent(id: string, startTime: string, endTime?: string, extra: Partial<Event> = {}): Event {
  return {
    id,
    calendarId: 'cal-1',
    title: `title ${id}`,
    startTime,
    endTime,
    startDate: '2026-10-16T00:00:00.000Z',
    isRecurring: false,
    isActive: true,
    ...extra,
  } as Event;
}

const handlers = {
  onDragOver: vi.fn(),
  onDrop: vi.fn(),
  onTimeSlotClick: vi.fn(),
  onEventDragStart: vi.fn(),
  onEventDragEnd: vi.fn(),
  onEventResizeStart: vi.fn(),
  onEventToggleExecution: vi.fn(),
  onEventEdit: vi.fn(),
  onEventDelete: vi.fn(),
};

function renderColumn(dayEvents: Event[], allDayRows: number, daysCount = 7) {
  return render(
    <TimeSlotDayColumn
      date={new Date(2026, 9, 16)}
      dayIndex={0}
      isToday={false}
      dayEvents={dayEvents}
      allDayRows={allDayRows}
      categories={[]}
      categoryTypes={[]}
      hours={[6, 7, 8]}
      daysCount={daysCount}
      daysOfWeek={['D', 'S', 'T', 'Q', 'Q', 'S', 'S']}
      daysOfWeekFull={['Dom', 'Seg', 'Ter', 'Qua', 'Qui', 'Sex', 'Sab']}
      monthNames={Array(12).fill('Mes')}
      isResizing={false}
      justResized={false}
      {...handlers}
    />,
  );
}

describe('TimeSlotDayColumn all-day events', () => {
  beforeEach(() => {
    vi.clearAllMocks();
    vi.spyOn(console, 'log').mockImplementation(() => {});
  });

  it.each([1, 3, 7])('shows an all-day event above the time grid (%i days)', (daysCount) => {
    renderColumn([makeEvent('trip', '00:00')], 1, daysCount);
    expect(screen.getByTestId('all-day-row')).toContainElement(screen.getByText('title trip'));
  });

  it('keeps timed events in the grid, at full width beside an all-day event', () => {
    const { container } = renderColumn([makeEvent('trip', '00:00'), makeEvent('gym', '00:30', '08:00')], 1);
    const card = container.querySelector<HTMLElement>('[data-event-id="gym"]')!;
    expect(screen.getByTestId('all-day-row')).not.toContainElement(card);
    expect(card.style.width).toBe('100%');
  });

  it('reserves the same height on a day without all-day events, so hours stay aligned', () => {
    const { unmount } = renderColumn([makeEvent('a', '00:00'), makeEvent('b', '00:00')], 2);
    const busy = screen.getByTestId('all-day-row').style.height;
    unmount();
    renderColumn([], 2);
    expect(screen.getByTestId('all-day-row').style.height).toBe(busy);
    expect(parseInt(busy, 10)).toBeGreaterThan(0);
  });

  it('renders no all-day row when no visible day needs one', () => {
    renderColumn([makeEvent('gym', '07:00', '08:00')], 0);
    expect(screen.queryByTestId('all-day-row')).toBeNull();
  });

  it('edits, completes and deletes without opening the new-event form', () => {
    const event = makeEvent('occ-2026-10-16', '00:00', undefined, { originalEventId: 'master' });
    renderColumn([event], 1);
    fireEvent.click(screen.getByText(event.title));
    fireEvent.click(screen.getByTitle('Marcar como realizado'));
    fireEvent.click(screen.getByTitle('Deletar'));
    expect(handlers.onEventEdit).toHaveBeenCalledTimes(1);
    expect(handlers.onEventEdit.mock.calls[0][0]).toBe(event);
    expect(handlers.onEventToggleExecution).toHaveBeenCalledTimes(1);
    expect(handlers.onEventToggleExecution.mock.calls[0][0]).toBe('master');
    expect(handlers.onEventToggleExecution.mock.calls[0][2]).toBe(false);
    expect(handlers.onEventDelete).toHaveBeenCalledTimes(1);
    expect(handlers.onTimeSlotClick).not.toHaveBeenCalled();
  });

  it('shows an all-day event as completed on the day it was completed', () => {
    const executions = [{ executionDate: '2026-10-16', completed: true }] as Event['executions'];
    renderColumn([makeEvent('trip', '00:00', undefined, { executions })], 1);
    expect(screen.getByTitle('Marcar como não realizado')).toBeInTheDocument();
  });
});
