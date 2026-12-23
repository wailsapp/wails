#!/usr/bin/env python3
"""Summarize command-buffer timestamps; these are not hardware busy intervals."""
import argparse
from collections import defaultdict
import json
import math
from pathlib import Path
import statistics


def interval_union(intervals):
    total, end = 0.0, -math.inf
    for start, stop in sorted(intervals):
        total += max(0, stop - max(start, end))
        end = max(end, stop)
    return total


def distribution(values):
    values = sorted(values)
    if not values:
        raise ValueError('empty timing distribution')
    index = (len(values) - 1) * 0.95
    low = int(index)
    p95 = values[low] + (values[min(low + 1, len(values) - 1)] - values[low]) * (index - low)
    return {'count': len(values), 'mean_ms': statistics.mean(values) * 1000, 'median_ms': statistics.median(values) * 1000,
            'p95_ms': p95 * 1000, 'maximum_ms': values[-1] * 1000}


def summarize(report, warmup, duration):
    if report.get('schema') != 'fluidui-metal-command-buffer-v1':
        raise ValueError('unsupported report schema')
    if not report.get('timestamp_selectors_supported') or not report.get('rows'):
        raise ValueError('GPU timestamps were unavailable; no timing conclusion is valid')
    if warmup < 0 or duration <= 0 or not math.isfinite(warmup + duration):
        raise ValueError('warmup and duration must be finite, nonnegative/positive')
    rows = report['rows']
    groups = defaultdict(list)
    for row in rows:
        start, end = row['gpu_start_seconds'], row['gpu_end_seconds']
        if not math.isfinite(start + end) or start <= 0 or end < start:
            raise ValueError('invalid timestamp in report')
        groups[row['engine_frame']].append(row)
    origin = min(row['gpu_start_seconds'] for row in rows)
    low, high = origin + warmup, origin + warmup + duration
    if max(row['gpu_end_seconds'] for row in rows) < high:
        raise ValueError('capture does not cover requested warmup + analysis window')
    frame_unions, frame_spans, cb_durations, intervals = [], [], [], []
    incomplete, boundary, retained = 0, 0, []
    for frame, frame_rows in sorted(groups.items()):
        count = frame_rows[0]['frame_command_buffer_count']
        indices = {row['command_buffer_index'] for row in frame_rows}
        if len(frame_rows) != count or indices != set(range(count)) or any(row['frame_command_buffer_count'] != count for row in frame_rows):
            incomplete += 1
            continue
        spans = [(row['gpu_start_seconds'], row['gpu_end_seconds']) for row in frame_rows]
        if min(start for start, _ in spans) < low or max(end for _, end in spans) > high:
            boundary += 1
            continue
        retained.append(frame)
        frame_unions.append(interval_union(spans))
        frame_spans.append(max(end for _, end in spans) - min(start for start, _ in spans))
        cb_durations.extend(end - start for start, end in spans)
        intervals.extend(spans)
    return {
        'schema': 'fluidui-metal-command-buffer-summary-v1', 'pid': report['pid'],
        'args': report['args'], 'warmup_seconds': warmup, 'window_seconds': duration,
        'metric': 'Completed command-buffer execution timestamps; not GPU occupancy, active-channel busy time, or presentation latency.',
        'frame_scope': 'Ebitengine engine frames; may include non-presenting frames and both newly painted and cached draws.',
        'command_buffer_duration': distribution(cb_durations),
        'engine_frame_interval_union': distribution(frame_unions),
        'engine_frame_first_start_to_last_end': distribution(frame_spans),
        'all_retained_buffer_interval_union_ms': interval_union(intervals) * 1000,
        'engine_frames': retained, 'incomplete_frames_excluded': incomplete,
        'outside_or_boundary_frames_excluded': boundary,
        'invalid_timestamp_buffers': report['invalid_timestamp_buffers'],
        'capacity_dropped_buffers': report['capacity_dropped_buffers'],
        'pending_frames_at_stop': report['pending_frames_at_stop'],
        'pending_buffers_at_stop': report['pending_buffers_at_stop'],
        'stop_reason': report['stop_reason'],
    }


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('report', type=Path)
    parser.add_argument('--warmup', type=float, default=2)
    parser.add_argument('--duration', type=float, default=10)
    args = parser.parse_args()
    print(json.dumps(summarize(json.loads(args.report.read_text()), args.warmup, args.duration), indent=2))
