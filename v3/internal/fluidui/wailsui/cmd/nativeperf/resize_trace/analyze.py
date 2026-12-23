#!/usr/bin/env python3
"""Join bounded runtime/trace regions to native X11 resize acknowledgements."""

import argparse
import collections
import json
import pathlib
import re
import statistics
import sys


class TraceError(ValueError):
    pass


HEADER = re.compile(r"^M=\S+ P=\S+ G=(-?\d+) (\w+) Time=(\d+)\b")
QUOTED = r'"(?:\\.|[^"\\])*"'
FIELDS = re.compile(r'(\w+)=(' + QUOTED + r'|\S+)')


def require(condition, message):
    if not condition:
        raise TraceError(message)


def integer(value, name):
    require(type(value) is int, f"{name} must be an integer")
    return value


def parse_runtime(text):
    regions, logs, partials, stacks = [], [], [], collections.defaultdict(list)
    last_time = -1
    lines = text.splitlines() if isinstance(text, str) else text
    for number, line in enumerate(lines, 1):
        header = HEADER.match(line)
        if not header:
            require(not (line.startswith("M=") and "fluidui." in line),
                    f"unrecognized runtime event at line {number}")
            continue
        goroutine, kind, timestamp = header.groups()
        timestamp = int(timestamp)
        require(timestamp >= last_time, "runtime events are not time ordered")
        last_time = timestamp
        fields = dict(FIELDS.findall(line))
        if kind not in ("RegionBegin", "RegionEnd", "Log"):
            continue
        try:
            if kind == "Log":
                category = json.loads(fields["Category"])
                if category.startswith("fluidui."):
                    logs.append({"time": timestamp, "goroutine": int(goroutine),
                                 "category": category,
                                 "message": json.loads(fields["Message"])})
                continue
            name = json.loads(fields["Type"])
        except (KeyError, json.JSONDecodeError) as error:
            raise TraceError(f"invalid runtime event at line {number}") from error
        stack = stacks[int(goroutine)]
        if kind == "RegionBegin":
            stack.append({"name": name, "start": timestamp,
                          "goroutine": int(goroutine), "depth": len(stack)})
        else:
            if not stack:
                if name.startswith("fluidui."):
                    partials.append({"name": name, "start": None, "end": timestamp,
                                     "goroutine": int(goroutine)})
                continue
            require(stack[-1]["name"] == name,
                    f"crossed runtime region end {name!r} at line {number}")
            region = stack.pop()
            region["end"] = timestamp
            if name.startswith("fluidui."):
                regions.append(region)
    for stack in stacks.values():
        partials.extend(dict(region, end=None) for region in stack
                        if region["name"].startswith("fluidui."))
    require(logs, "no fluidui runtime events found; use go tool trace -d=parsed")
    return regions, logs, partials


def align_clock(sidecar, logs):
    require(sidecar.get("clock") == "CLOCK_MONOTONIC", "unsupported native clock")
    anchors = sidecar.get("anchors")
    require(isinstance(anchors, list) and len(anchors) == 2,
            "exactly start/end clock anchors are required")
    clock_logs = [event for event in logs if event["category"] == "fluidui.clock"]
    require(len(clock_logs) == 2, "exactly two runtime clock logs are required")
    by_id = {event["message"]: event["time"] for event in clock_logs}
    require(set(by_id) == {"start", "end"}, "duplicate or unknown runtime clock anchor")
    intervals, native = [], {}
    for anchor in anchors:
        name = anchor.get("id")
        require(name in by_id and name not in native, "duplicate or unknown sidecar anchor")
        before = integer(anchor.get("before_ns"), "anchor before_ns")
        after = integer(anchor.get("after_ns"), "anchor after_ns")
        require(0 < before <= after, "invalid native anchor bracket")
        intervals.append((before - by_id[name], after - by_id[name]))
        native[name] = (before, after)
    require(by_id["start"] < by_id["end"] and native["start"][1] < native["end"][0],
            "clock anchors are not ordered")
    lower, upper = max(a for a, _ in intervals), min(b for _, b in intervals)
    require(lower <= upper, "clock brackets have no constant-offset intersection")
    offset = 0 if lower <= 0 <= upper else (lower + upper) // 2
    return {"clock": "CLOCK_MONOTONIC", "offset_ns": offset,
            "offset_interval_ns": [lower, upper],
            "alignment_uncertainty_ns": max(offset - lower, upper - offset),
            "runtime_start_ns": by_id["start"], "runtime_end_ns": by_id["end"],
            "native_start_ns": by_id["start"] + offset,
            "native_end_ns": by_id["end"] + offset,
            "anchor_bracket_widths_ns": [b - a for a, b in native.values()]}


def runtime_payload(event):
    try:
        value = json.loads(event["message"])
    except (TypeError, json.JSONDecodeError) as error:
        raise TraceError(f"invalid {event['category']} JSON") from error
    require(isinstance(value, dict), f"{event['category']} payload must be an object")
    for key in ("width", "height"):
        require(integer(value.get(key), key) > 0, f"{key} must be positive")
    return value


def union_length(intervals):
    end, total = None, 0
    for left, right in sorted(intervals):
        if end is None or left > end:
            total += right - left
        elif right > end:
            total += right - end
        end = right if end is None else max(end, right)
    return total


def clipped(interval, start, end):
    left, right = max(interval[0], start), min(interval[1], end)
    return (left, right) if left < right else None


def region_times(regions, start, end):
    groups = collections.defaultdict(list)
    counts = collections.Counter()
    intervals = []
    for region in regions:
        interval = clipped((region["start"], region["end"]), start, end)
        if interval:
            groups[region["goroutine"]].append((region, interval))
            intervals.append(interval)
        if start <= region["start"] < end:
            counts[region["name"]] += 1
    by_goroutine = {}
    for goroutine, spans in groups.items():
        points = sorted({point for _, interval in spans for point in interval})
        totals = collections.Counter()
        for left, right in zip(points, points[1:]):
            active = [region for region, interval in spans
                      if interval[0] <= left and interval[1] >= right]
            if active:
                deepest = max(active, key=lambda region: region["depth"])
                totals[deepest["name"]] += right - left
        by_goroutine[str(goroutine)] = dict(totals)
    points = sorted({start, end, *(point for interval in intervals for point in interval)})
    concurrency = collections.Counter()
    for left, right in zip(points, points[1:]):
        active = sum(any(interval[0] <= left and interval[1] >= right for _, interval in spans)
                     for spans in groups.values())
        concurrency[str(active)] += right - left
    return by_goroutine, dict(counts), intervals, dict(concurrency)


def stats(values):
    if not values:
        return {"n": 0}
    ordered = sorted(values)
    return {"n": len(values), "median_ns": statistics.median(ordered),
            "p95_ns": ordered[int(.95 * (len(ordered) - 1))], "max_ns": ordered[-1]}


def native_swaps(events):
    pending, swaps = {}, []
    for event in events:
        if event["kind"] == "swap-start":
            require(event["id"] not in pending, "overlapping native swap calls")
            pending[event["id"]] = event
        elif event["kind"] == "swap-end":
            require(event["id"] in pending, "native swap end has no start")
            begin = pending.pop(event["id"])
            require(begin["mono_ns"] <= event["mono_ns"], "reversed native swap call")
            swaps.append({"start": begin["mono_ns"], "end": event["mono_ns"],
                          "surface": event["id"], "tid": event.get("tid")})
    require(not pending, "native trace has unfinished swap calls")
    return swaps


def native_polls(events, tid, start, end):
    pending, polls, partials = collections.defaultdict(list), [], []
    for event in events:
        if event.get("tid") != tid:
            continue
        kind, separator, boundary = event["kind"].rpartition("-")
        if not separator or kind not in ("poll", "ppoll") or boundary not in ("start", "end"):
            continue
        stack = pending[kind]
        if boundary == "start":
            stack.append(event)
        elif stack:
            begin = stack.pop()
            require(begin["id"] == event["id"], "native poll descriptor counts differ")
            polls.append({"kind": kind, "start": begin["mono_ns"], "end": event["mono_ns"]})
        else:
            partials.append({"kind": kind, "start": None, "end": event["mono_ns"]})
    for kind, stack in pending.items():
        partials.extend({"kind": kind, "start": event["mono_ns"], "end": None} for event in stack)
    for partial in partials:
        left = partial["start"] if partial["start"] is not None else float("-inf")
        right = partial["end"] if partial["end"] is not None else float("inf")
        require(right <= start or left >= end, "unfinished native poll overlaps measured resizing")
    return polls, partials


def clipped_intervals(spans, start, end):
    return [interval for span in spans
            if (interval := clipped((span["start"], span["end"]), start, end))]


def classify_swaps(swaps, frames, configurations, uncertainty):
    for frame in frames:
        require(not any(abs(frame["time"] - swap["end"]) <= uncertainty for swap in swaps),
                "clock uncertainty makes frame/swap ordering ambiguous")
        require(not any(abs(frame["time"] - event["mono_ns"]) <= uncertainty
                        for event in configurations),
                "clock uncertainty makes configure/frame ordering ambiguous")
    previous_swap, previous_size, frame_index = -1, None, 0
    for swap in swaps:
        eligible = []
        while frame_index < len(frames) and frames[frame_index]["time"] <= swap["end"]:
            frame = frames[frame_index]
            if frame["time"] > previous_swap:
                eligible.append(frame)
            frame_index += 1
        frame = eligible[-1] if eligible else None
        swap["classification"] = "cached"
        if frame:
            prior = [event for event in configurations if event["mono_ns"] <= frame["time"]]
            require(prior, "application frame has no preceding native configure")
            configure = prior[-1]
            require((configure["width"], configure["height"]) ==
                    (frame["width"], frame["height"]), "native and application frame sizes differ")
            if frame["repainted"]:
                size = frame["width"], frame["height"]
                swap["classification"] = "new_size" if size != previous_size else "same_size_repaint"
                previous_size = size
            swap["frame"] = frame
        previous_swap = swap["end"]


def analyze(parsed, clock, native, driver):
    regions, logs, partials = parse_runtime(parsed)
    alignment = align_clock(clock, logs)
    offset = alignment["offset_ns"]
    relevant = [event for event in logs if event["category"] != "fluidui.clock"]
    boundary_regions = [dict(region) for region in regions
                        if region["start"] < alignment["runtime_start_ns"] or
                        region["end"] > alignment["runtime_end_ns"]]
    for region in regions + boundary_regions:
        region["start"] += offset
        region["end"] += offset
    for partial in partials:
        for boundary in ("start", "end"):
            if partial[boundary] is not None:
                partial[boundary] += offset
    frames, sizes = [], []
    for event in relevant:
        if event["category"] in ("fluidui.frame", "fluidui.layout-size"):
            payload = runtime_payload(event)
            payload["time"] = event["time"] + offset
            if event["category"] == "fluidui.frame":
                require(type(payload.get("repainted")) is bool, "frame repainted must be boolean")
                require(integer(payload.get("draw_ns"), "draw_ns") >= 0, "negative draw duration")
                frames.append(payload)
            else:
                sizes.append(payload)
    require(frames and sizes, "runtime frame and layout-size logs are required")
    pid = integer(driver.get("pid"), "driver pid")
    window = integer(driver.get("window"), "driver window")
    counters = driver.get("counter_ids")
    require(isinstance(counters, list) and counters, "driver has no sync counter")
    counter = integer(counters[0], "sync counter")
    events = [event for event in native if event.get("pid") == pid]
    require(events, "no native events for driver PID")
    for event in events:
        require(integer(event.get("mono_ns"), "native mono_ns") > 0,
                "native event has no CLOCK_MONOTONIC timestamp")
        integer(event.get("id"), "native event id")
    events.sort(key=lambda event: event["mono_ns"])
    requests = [event for event in events
                if event["kind"] == "sync-request" and event["id"] == window]
    require(len(requests) >= 2, "no sustained native resize requests")
    require(len({event["value"] for event in requests}) == len(requests), "duplicate resize request ID")
    acknowledgements = [event for event in events
                        if event["kind"] == "sync-set-counter" and event["id"] == counter]
    for event in requests + acknowledgements:
        integer(event.get("value"), "native sync counter value")
    matched = []
    for request in requests:
        matches = [event for event in acknowledgements if event["value"] == request["value"]]
        require(len(matches) == 1, f"resize {request['value']} has {len(matches)} counter acknowledgements")
        acknowledgement = matches[0]
        require(request["mono_ns"] <= acknowledgement["mono_ns"], "counter acknowledgement precedes request")
        matched.append((request, acknowledgement))
    start, end = matched[0][0]["mono_ns"], matched[-1][1]["mono_ns"]
    require(alignment["native_start_ns"] < start < end < alignment["native_end_ns"],
            "clock coverage does not contain the full resize interval")
    for partial in partials:
        left = partial["start"] if partial["start"] is not None else float("-inf")
        right = partial["end"] if partial["end"] is not None else float("inf")
        require(right <= start or left >= end,
                f"unfinished runtime region {partial['name']!r} overlaps measured resizing")
    for (_, previous), (request, _) in zip(matched, matched[1:]):
        require(previous["mono_ns"] <= request["mono_ns"], "resize requests overlap acknowledgement intervals")
    configurations = [event for event in events if event["kind"] == "configure" and event["id"] == window]
    require(configurations, "no native configure events for the window")
    swaps = native_swaps(events)
    active_swaps = [swap for swap in swaps if start <= swap["end"] <= end]
    require(len({swap["surface"] for swap in active_swaps}) == 1, "ambiguous native swap surfaces")
    threads = {integer(event.get("tid"), "native render tid") for event in requests}
    threads.update(integer(swap["tid"], "native swap tid") for swap in active_swaps)
    require(len(threads) == 1, "ambiguous native render/request threads")
    tid = next(iter(threads))
    polls, partial_polls = native_polls(events, tid, start, end)
    classify_swaps(swaps, frames, configurations, alignment["alignment_uncertainty_ns"])
    rows = []
    for request, acknowledgement in matched:
        left, right = request["mono_ns"], acknowledgement["mono_ns"]
        current = [swap for swap in swaps if left <= swap["end"] <= right]
        new = [swap for swap in current if swap["classification"] == "new_size"]
        require(len(new) == 1, f"resize {request['value']} contains {len(new)} new-size swaps")
        by_goroutine, counts, intervals, concurrency = region_times(regions, left, right)
        swap_intervals = clipped_intervals(current, left, right)
        poll_intervals = clipped_intervals(polls, left, right)
        frame = new[0]["frame"]
        preceding_sizes = [size for size in sizes if size["time"] <= frame["time"]]
        require(preceding_sizes and (preceding_sizes[-1]["width"], preceding_sizes[-1]["height"]) ==
                (frame["width"], frame["height"]), "layout and repainted frame sizes differ")
        rows.append({"resize_id": request["value"], "request_ns": left, "counter_enqueue_ns": right,
                     "request_to_counter_enqueue_ns": right - left,
                     "new_size_swap_ns": new[0]["end"], "width": frame["width"], "height": frame["height"],
                     "frame_draw_submission_ns": frame["draw_ns"], "stage_starts": counts,
                     "exclusive_region_wall_ns_by_goroutine": by_goroutine,
                     "region_goroutine_concurrency_wall_ns": concurrency,
                     "region_wall_union_ns": union_length(intervals),
                     "swap_call_wall_ns": union_length(swap_intervals),
                     "poll_call_wall_ns": union_length(poll_intervals),
                     "untraced_wall_ns": right - left - union_length(intervals + swap_intervals + poll_intervals),
                     "swap_classifications": dict(collections.Counter(swap["classification"] for swap in current))})
    gaps = []
    for previous, following in zip(matched, matched[1:]):
        left, right = previous[1]["mono_ns"], following[0]["mono_ns"]
        _, counts, intervals, concurrency = region_times(regions, left, right)
        swap_intervals = clipped_intervals(swaps, left, right)
        poll_intervals = clipped_intervals(polls, left, right)
        gaps.append({"previous_resize_id": previous[0]["value"],
                     "following_resize_id": following[0]["value"],
                     "start_ns": left, "end_ns": right, "wall_ns": right - left,
                     "region_wall_union_ns": union_length(intervals), "stage_starts": counts,
                     "region_goroutine_concurrency_wall_ns": concurrency,
                     "swap_call_wall_ns": union_length(swap_intervals),
                     "poll_call_wall_ns": union_length(poll_intervals),
                     "untraced_wall_ns": right - left - union_length(intervals + swap_intervals + poll_intervals)})
    return {"schema": 1, "clock_alignment": alignment,
            "interpretation": ["Region wall time includes blocked and scheduled-out time; it is not CPU time.",
                               "Nested regions are exclusive within each goroutine; concurrent goroutines remain separate.",
                               "Swap call duration includes native work and waits; it does not establish physical presentation.",
                               "Poll call duration includes syscall work, blocking and scheduling; the wake reason is unknown.",
                               "Untraced and between-request time is unattributed, not assumed compositor wait.",
                               "Counter timestamps observe enqueue calls, not receipt by the window manager."],
            "pid": pid, "tid": tid, "window": window, "requests": len(rows),
            "boundary_truncations": partials,
            "native_poll_boundary_truncations": partial_polls,
            "regions_crossing_clock_anchors": boundary_regions,
            "active_ns": end - start,
            "new_size_swap_rate_hz": len(rows) * 1e9 / (end - start),
            "swap_classifications": dict(collections.Counter(swap["classification"] for swap in active_swaps)),
            "summary": {field: stats([row[field] for row in rows]) for field in
                        ("request_to_counter_enqueue_ns", "frame_draw_submission_ns", "region_wall_union_ns",
                         "swap_call_wall_ns", "poll_call_wall_ns", "untraced_wall_ns")},
            "between_request_ns": stats([gap["wall_ns"] for gap in gaps]),
            "between_requests": gaps, "resizes": rows}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    for name in ("parsed", "clock", "native", "driver"):
        parser.add_argument("--" + name, type=pathlib.Path, required=True)
    parser.add_argument("--output", type=pathlib.Path)
    options = parser.parse_args()
    try:
        native = [json.loads(line) for line in options.native.read_text().splitlines() if line.strip()]
        with options.parsed.open() as parsed:
            report = analyze(parsed, json.loads(options.clock.read_text()),
                             native, json.loads(options.driver.read_text()))
    except (OSError, KeyError, TypeError, ValueError) as error:
        print(f"resize trace rejected: {error}", file=sys.stderr)
        return 1
    serialized = json.dumps(report, indent=2) + "\n"
    if options.output:
        options.output.write_text(serialized)
    else:
        print(serialized, end="")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
