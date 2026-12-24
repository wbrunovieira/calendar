/**
 * All-day events, whether synced from Google or created through the API, are stored as starting at
 * 00:00 with no end time.
 */
export function isAllDayEvent(event: { startTime: string; endTime?: string | null }): boolean {
  return event.startTime === '00:00' && !event.endTime;
}
