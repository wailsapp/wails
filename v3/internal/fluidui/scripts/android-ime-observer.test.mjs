import assert from 'node:assert/strict';
import test from 'node:test';
import { timedCommand, waitForAndroidKeyboard, observeKeyboardWithFailureEvidence } from './android-ime-observer.mjs';

test('full command duration is separate from the returned visibility field', async () => {
  let time = 0;
  const clock = { now: () => time, monotonic: () => time };
  const durations = [500, 4400];
  const probe = () => timedCommand(() => {
    time += durations.shift();
    return 'mImeWindowVis=0\nmInputShown=true';
  }, clock);
  const initial = await waitForAndroidKeyboard(true, { probe, now: clock.now,
    sleep: async ms => { time += ms; } });
  assert.equal(initial.matched, false);
  assert.equal(initial.timeoutMS, 5000);
  assert.deepEqual(initial.samples.map(s => [s.command.startElapsedMS,
    s.command.endElapsedMS, s.command.durationMS]), [[0, 500, 500], [600, 5000, 4400]]);
  assert.ok(initial.samples.every(s => s.command.outputBytes === Buffer.byteLength('mImeWindowVis=0\nmInputShown=true')));
  assert.equal(initial.samples[1].command.finishedAt, '1970-01-01T00:00:05.000Z');

  // A later visible result is attribution, not a replacement for the failure.
  const saved = JSON.stringify(initial);
  const late = await waitForAndroidKeyboard(true, {
    probe: () => timedCommand(() => { time += 100; return 'mImeWindowVis=0x3\nmInputShown=true'; }, clock),
    now: clock.now, sleep: async ms => { time += ms; },
  });
  assert.equal(late.matched, true);
  assert.equal(initial.matched, false);
  assert.equal(JSON.stringify(initial), saved);
});

test('a matching slow dump discloses deadline overrun without changing legacy matching', async () => {
  let time = 0;
  const clock = { now: () => time, monotonic: () => time };
  const observed = await waitForAndroidKeyboard(true, {
    probe: () => timedCommand(() => { time += 6000; return 'mImeWindowVis=3'; }, clock),
    now: clock.now, sleep: async () => assert.fail('matching observation must not poll again'),
  });
  assert.equal(observed.matched, true);
  assert.equal(observed.returnedWithinDeadline, false);
  assert.equal(observed.samples[0].command.durationMS, 6000);
});

test('command failures retain identity and timing without becoming visibility results', () => {
  const error = new Error('adb command failed');
  assert.throws(() => timedCommand(() => { throw error; }), caught => caught === error);
  assert.ok(error.commandTiming.startedAt);
  assert.ok(error.commandTiming.finishedAt);
  const frozen = Object.freeze(new Error('frozen adb failure'));
  assert.throws(() => timedCommand(() => { throw frozen; }), caught => caught === frozen);
  assert.throws(() => timedCommand(() => { throw 'primitive failure'; }), caught => caught === 'primitive failure');
});

test('observation failure attempts every capture and preserves the original error', async () => {
  const original = Object.freeze(new Error('initial dumpsys timed out'));
  const report = {}, calls = [];
  await assert.rejects(observeKeyboardWithFailureEvidence({
    observe: async () => { throw original; }, report,
    captures: [['screen', async () => { calls.push('screen'); throw new Error('capture failed'); }],
      ['windows', async () => { calls.push('windows'); report.windowCaptured = true; }],
      ['dom', async () => { calls.push('dom'); }]],
  }), error => error === original);
  assert.deepEqual(calls, ['screen', 'windows', 'dom']);
  assert.equal(report.observationError.error, String(original));
  assert.equal(report.failureCaptureErrors.length, 1);
  assert.equal(report.failureCaptureErrors[0].name, 'screen');
  assert.equal(report.windowCaptured, true);
  assert.equal(Object.hasOwn(report, 'keyboard'), false, 'observation error invented a keyboard state');
});

test('successful observations retain their result and do not run failure captures', async () => {
  const result = { matched: true, samples: [{ elapsedMS: 123 }] }, report = {};
  const got = await observeKeyboardWithFailureEvidence({
    observe: async () => result, report,
    captures: [['unexpected', async () => assert.fail('success ran failure capture')]],
  });
  assert.equal(got, result);
  assert.deepEqual(report, {});
});
