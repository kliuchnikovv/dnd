import { SessionSummary } from '../../net/sessionsClient';

// View-model helpers for SessionSelectScreen: maps SessionSummary → SessionRow
// (subtitle = relative time) separately from React for unit testing.
export type SessionRow = { chatId: string; caseId: string; subtitle: string };

export function relativeTime(fromUnix: number, nowUnix: number): string {
  const s = Math.max(0, nowUnix - fromUnix);
  if (s < 60) return 'just now';
  const m = Math.floor(s / 60);
  if (m < 60) return `${m}m ago`;
  const h = Math.floor(m / 60);
  if (h < 24) return `${h}h ago`;
  return `${Math.floor(h / 24)}d ago`;
}

export function toSessionRows(list: SessionSummary[], nowUnix: number): SessionRow[] {
  return list.map((s) => ({ chatId: s.chatId, caseId: s.caseId, subtitle: relativeTime(s.createdAt, nowUnix) }));
}
