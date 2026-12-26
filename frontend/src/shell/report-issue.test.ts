import { describe, expect, it } from 'vitest';
import { ISSUE_TRACKER_URL, issueUrl } from './report-issue';

describe('report issue', () => {
  it('builds a new-issue link with the diagnostics headings and no log content', () => {
    const url = new URL(issueUrl({ version: '1.2.3', os: 'darwin 15.6 (arm64)' }));
    expect(url.href.startsWith(ISSUE_TRACKER_URL)).toBe(true);
    const body = url.searchParams.get('body') ?? '';
    expect(body).toContain('Version: 1.2.3');
    expect(body).toContain('OS: darwin 15.6 (arm64)');
    expect(body).toContain('What happened');
    // The user pastes or attaches logs themselves; nothing is included for them.
    expect(body).not.toMatch(/level=|session start|Recent log lines/);
  });
});
