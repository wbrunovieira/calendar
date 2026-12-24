/**
 * All-day events of one day, shown above the time grid.
 */

import type { ReactNode } from 'react';
import { ALL_DAY_ROW_HEIGHT } from '@/constants/timeSlotView';

interface AllDayRowProps {
  /** The most all-day events on any visible day: every column reserves it so the hours line up. */
  rows: number;
  children?: ReactNode;
}

export function AllDayRow({ rows, children }: AllDayRowProps) {
  if (rows === 0) return null;
  // Without flex-shrink-0 the tall grid below squeezes this row to 0px (jsdom can't show that).
  return (
    <div
      data-testid="all-day-row"
      className="flex-shrink-0 overflow-hidden"
      style={{ height: `${rows * ALL_DAY_ROW_HEIGHT}px` }}
    >
      {children}
    </div>
  );
}

interface AllDayEventChipProps {
  title: string;
  color?: string;
  icon?: string;
  isCompleted: boolean;
  onEdit?: (e: React.MouseEvent) => void;
  onToggleExecution: (e: React.MouseEvent) => void;
  onDelete: (e: React.MouseEvent) => void;
}

export function AllDayEventChip({
  title,
  color,
  icon,
  isCompleted,
  onEdit,
  onToggleExecution,
  onDelete,
}: AllDayEventChipProps) {
  const toggleLabel = isCompleted ? 'Marcar como não realizado' : 'Marcar como realizado';
  return (
    <div className="px-0.5 pb-1" style={{ height: `${ALL_DAY_ROW_HEIGHT}px` }}>
      <div
        className={`h-full flex items-center gap-1 rounded px-1.5 text-xs text-white ${
          isCompleted ? 'opacity-60' : ''
        }`}
        style={{ backgroundColor: color || '#6b7280' }}
      >
        <button type="button" title={toggleLabel} aria-label={toggleLabel} onClick={onToggleExecution}>
          {isCompleted ? '☑' : '☐'}
        </button>
        {icon && <span className="flex-shrink-0">{icon}</span>}
        <button
          type="button"
          title={title}
          onClick={onEdit}
          className={`flex-1 min-w-0 truncate text-left font-semibold ${isCompleted ? 'line-through' : ''}`}
        >
          {title}
        </button>
        <button type="button" title="Deletar" aria-label="Deletar" onClick={onDelete}>
          ×
        </button>
      </div>
    </div>
  );
}
