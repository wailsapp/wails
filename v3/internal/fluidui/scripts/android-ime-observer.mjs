import assert from 'node:assert/strict';
import { performance } from 'node:perf_hooks';

// A full dumpsys can return long after the particular field was read. These
// timestamps bound the command, not the instant Android changed visibility.
export function timedCommand(run, clock = { now: Date.now, monotonic: () => performance.now() }) {
  const start = clock.now(), monotonicStart = clock.monotonic();
  const finish = () => ({ startedAt: new Date(start).toISOString(),
    finishedAt: new Date(clock.now()).toISOString(), durationMS: clock.monotonic() - monotonicStart });
  try {
    const value = run();
    return { value, command: { ...finish(), outputBytes: Buffer.byteLength(value) } };
  } catch (error) {
    if (error && (typeof error === 'object' || typeof error === 'function') && Object.isExtensible(error)) {
      error.commandTiming = finish();
    }
    throw error;
  }
}

export async function waitForAndroidKeyboard(expected, { probe, sleep,
  timeoutMS = 5000, now = Date.now }) {
  const started = now(), samples = [];
  do {
    const startElapsedMS = now() - started;
    const { value: state, command } = probe();
    const match = state.match(/mImeWindowVis=(0x[0-9a-f]+|\d+)/i);
    assert.ok(match, 'Android IME visibility field unavailable');
    const visibility = Number(match[1]), elapsedMS = now() - started;
    samples.push({ elapsedMS, visibility, requested: /mInputShown=true/.test(state),
      command: { ...command, startElapsedMS, endElapsedMS: elapsedMS } });
    // Keep the maintained polling rule: inspect the returned state before the
    // next deadline check. A slow command may overrun; disclose that separately.
    if (((visibility & 2) !== 0) === expected) {
      return { matched: true, samples, timeoutMS, returnedWithinDeadline: elapsedMS <= timeoutMS };
    }
    await sleep(100);
  } while (now() - started < timeoutMS);
  return { matched: false, samples, timeoutMS, returnedWithinDeadline: now() - started <= timeoutMS };
}

// Capture failures must neither hide the initial observation error nor prevent
// later independent evidence (for example window/insets state) being attempted.
export async function observeKeyboardWithFailureEvidence({ observe, captures, report }) {
  try { return await observe(); }
  catch (error) {
    report.observationError = { error: String(error), command: error?.commandTiming };
    report.failureCaptureErrors = [];
    for (const [name, capture] of captures) {
      try { await capture(); }
      catch (captureError) {
        report.failureCaptureErrors.push({ name, error: String(captureError), command: captureError?.commandTiming });
      }
    }
    throw error;
  }
}
