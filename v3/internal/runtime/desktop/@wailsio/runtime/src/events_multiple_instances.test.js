import { expect, describe, it, afterEach, vi } from 'vitest';

afterEach(() => {
    delete window._wails;
    vi.restoreAllMocks();
    vi.resetModules();
});

describe('multiple runtime instances', () => {
    it('keeps listeners from an earlier instance alive', async () => {
        const first = await import('./events');
        const firstCallback = vi.fn();
        first.On('probe', firstCallback);

        vi.resetModules();
        const second = await import('./events');
        const secondCallback = vi.fn();
        second.On('probe', secondCallback);

        window._wails.dispatchWailsEvent({ name: 'probe', data: null });

        expect(firstCallback).toHaveBeenCalledTimes(1);
        expect(secondCallback).toHaveBeenCalledTimes(1);
    }, 1000);

    it('does not dispatch the same listener twice', async () => {
        const first = await import('./events');
        const callback = vi.fn();
        first.On('probe', callback);

        vi.resetModules();
        await import('./events');

        window._wails.dispatchWailsEvent({ name: 'probe', data: null });

        expect(callback).toHaveBeenCalledTimes(1);
    }, 1000);

    it('preserves a dispatcher installed before the runtime loaded', async () => {
        const previous = vi.fn();
        window._wails = { dispatchWailsEvent: previous };

        const events = await import('./events');
        const callback = vi.fn();
        events.On('probe', callback);

        window._wails.dispatchWailsEvent({ name: 'probe', data: null });

        expect(previous).toHaveBeenCalledTimes(1);
        expect(callback).toHaveBeenCalledTimes(1);
    }, 1000);

    it('still dispatches when the previous dispatcher throws', async () => {
        const error = new Error('boom');
        window._wails = {
            dispatchWailsEvent: () => {
                throw error;
            },
        };

        const events = await import('./events');
        const callback = vi.fn();
        events.On('probe', callback);
        const consoleError = vi.spyOn(console, 'error').mockImplementation(() => undefined);

        expect(() => window._wails.dispatchWailsEvent({ name: 'probe', data: null })).not.toThrow();
        expect(consoleError).toHaveBeenCalledWith(error);
        expect(callback).toHaveBeenCalledTimes(1);
    }, 1000);
});
