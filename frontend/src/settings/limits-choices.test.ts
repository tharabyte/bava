import { describe, expect, it } from 'vitest';
import { IDLE_CHOICES, WAIT_CHOICES, choicesWith, idleLabel, waitLabel } from './limits-choices';

describe('limits choices', () => {
  it('offers never and a few idle times, and a few waits', () => {
    expect(IDLE_CHOICES).toEqual([0, 15, 30, 60, 240]);
    expect(WAIT_CHOICES).toEqual([10, 30, 60, 120]);
  });

  it('labels idle minutes in plain words', () => {
    expect([0, 1, 15, 60, 90, 240].map(idleLabel)).toEqual(['Never', '1 minute', '15 minutes', '1 hour', '90 minutes', '4 hours']);
  });

  it('labels a wait in plain words', () => {
    expect([1, 10, 45, 60, 120, 90].map(waitLabel)).toEqual(['1 second', '10 seconds', '45 seconds', '1 minute', '2 minutes', '90 seconds']);
  });

  it('keeps a value set by hand among the choices, in order', () => {
    expect(choicesWith(WAIT_CHOICES, 45)).toEqual([10, 30, 45, 60, 120]);
    expect(choicesWith(WAIT_CHOICES, 30)).toEqual(WAIT_CHOICES);
  });
});
