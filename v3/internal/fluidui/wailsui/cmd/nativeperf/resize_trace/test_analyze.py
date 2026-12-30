import copy
import json
import unittest

import analyze


def fixture():
    lines = []

    def event(timestamp, kind, fields, goroutine=7):
        lines.append((timestamp, f"M=1 P=0 G={goroutine} {kind} Time={timestamp} {fields}"))

    def log(timestamp, category, value):
        message = value if isinstance(value, str) else json.dumps(value)
        event(timestamp, "Log", f"Category={json.dumps(category)} Message={json.dumps(message)}")

    def region(start, end, name):
        event(start, "RegionBegin", f"Task=0 Type={json.dumps(name)}")
        event(end, "RegionEnd", f"Task=0 Type={json.dumps(name)}")

    log(100, "fluidui.clock", "start")
    log(2000, "fluidui.clock", "end")
    region(550, 900, "fluidui.surface")
    region(560, 570, "fluidui.app-layout")
    region(570, 620, "fluidui.layout")
    region(630, 730, "fluidui.update")
    region(640, 680, "fluidui.snapshot")
    region(680, 710, "fluidui.publish")
    region(740, 850, "fluidui.draw")
    region(800, 830, "fluidui.submit")
    log(565, "fluidui.layout-size", {"width": 1100, "height": 760})
    log(890, "fluidui.frame", {"width": 1100, "height": 760, "repainted": True, "draw_ns": 110})
    log(1000, "fluidui.frame", {"width": 1100, "height": 760, "repainted": False, "draw_ns": 0})
    region(1150, 1400, "fluidui.surface")
    region(1160, 1200, "fluidui.layout")
    region(1210, 1250, "fluidui.update")
    region(1260, 1370, "fluidui.draw")
    log(1165, "fluidui.layout-size", {"width": 1200, "height": 800})
    log(1390, "fluidui.frame", {"width": 1200, "height": 800, "repainted": True, "draw_ns": 110})
    parsed = "\n".join(line for _, line in sorted(lines, key=lambda item: item[0]))
    clock = {"clock": "CLOCK_MONOTONIC", "anchors": [
        {"id": "start", "before_ns": 1100, "after_ns": 1100},
        {"id": "end", "before_ns": 3000, "after_ns": 3000}]}
    driver = {"pid": 42, "window": 50, "counter_ids": [51, 52]}
    native = []

    def record(timestamp, kind, identifier, value=0, width=0, height=0):
        native.append({"pid": 42, "tid": 43, "mono_ns": timestamp, "at_ns": 10**12 + timestamp,
                       "kind": kind, "id": identifier, "value": value,
                       "width": width, "height": height})

    record(1400, "configure", 50, width=1100, height=760)
    record(1500, "sync-request", 50, value=10)
    record(1910, "swap-start", 77)
    record(1940, "swap-end", 77)
    record(1950, "sync-set-counter", 51, value=10)
    record(2020, "swap-start", 77)
    record(2030, "swap-end", 77)
    record(2100, "sync-request", 50, value=11)
    record(2101, "configure", 50, width=1200, height=800)
    record(2410, "swap-start", 77)
    record(2450, "swap-end", 77)
    record(2460, "sync-set-counter", 51, value=11)
    return parsed, clock, native, driver


class TraceAnalysisTests(unittest.TestCase):
    def test_runtime_parser_accepts_streamed_headers(self):
        parsed, clock, native, driver = fixture()
        report = analyze.analyze(iter(parsed.splitlines()), clock, native, driver)
        self.assertEqual(report["requests"], 2)

    def test_nested_exclusive_times_and_cached_swaps(self):
        report = analyze.analyze(*fixture())
        self.assertEqual(report["requests"], 2)
        self.assertEqual(report["swap_classifications"], {"new_size": 2, "cached": 1})
        row = report["resizes"][0]
        self.assertEqual(row["resize_id"], 10)
        self.assertEqual(row["request_to_counter_enqueue_ns"], 450)
        self.assertEqual(row["region_wall_union_ns"], 350)
        self.assertEqual(row["swap_call_wall_ns"], 30)
        self.assertEqual(row["untraced_wall_ns"], 70)
        self.assertEqual(row["exclusive_region_wall_ns_by_goroutine"], {"7": {
            "fluidui.surface": 80, "fluidui.app-layout": 10, "fluidui.layout": 50,
            "fluidui.update": 30, "fluidui.snapshot": 40, "fluidui.publish": 30,
            "fluidui.draw": 80, "fluidui.submit": 30}})
        self.assertEqual(report["between_request_ns"]["median_ns"], 150)

    def test_cross_goroutine_overlap_remains_a_union(self):
        parsed, clock, native, driver = fixture()
        lines = parsed.splitlines() + [
            'M=1 P=0 G=9 RegionBegin Time=450 Task=0 Type="fluidui.semantics"',
            'M=1 P=0 G=9 RegionEnd Time=600 Task=0 Type="fluidui.semantics"']
        lines.sort(key=lambda line: int(analyze.HEADER.match(line).group(3)))
        row = analyze.analyze("\n".join(lines), clock, native, driver)["resizes"][0]
        self.assertEqual(row["region_wall_union_ns"], 400)
        self.assertEqual(row["region_goroutine_concurrency_wall_ns"], {"0": 50, "1": 350, "2": 50})
        self.assertEqual(row["exclusive_region_wall_ns_by_goroutine"]["9"], {"fluidui.semantics": 100})
        self.assertEqual(row["untraced_wall_ns"], 20)

    def test_nested_poll_calls_are_not_double_counted(self):
        parsed, clock, native, driver = fixture()
        for timestamp, kind in [(1510, "poll-start"), (1520, "ppoll-start"),
                                (1530, "ppoll-end"), (1540, "poll-end"),
                                (1970, "poll-start"), (2080, "poll-end")]:
            native.append({"pid": 42, "tid": 43, "mono_ns": timestamp,
                           "kind": kind, "id": 3})
        report = analyze.analyze(parsed, clock, native, driver)
        self.assertEqual(report["resizes"][0]["poll_call_wall_ns"], 30)
        self.assertEqual(report["resizes"][0]["untraced_wall_ns"], 40)
        self.assertEqual(report["between_requests"][0]["poll_call_wall_ns"], 110)
        self.assertEqual(report["between_requests"][0]["untraced_wall_ns"], 40)

    def test_other_threads_polling_does_not_fill_main_thread_gaps(self):
        parsed, clock, native, driver = fixture()
        for timestamp, kind in [(1500, "poll-start"), (1950, "poll-end")]:
            native.append({"pid": 42, "tid": 99, "mono_ns": timestamp,
                           "kind": kind, "id": 3})
        self.assertEqual(analyze.analyze(parsed, clock, native, driver)["resizes"][0]["poll_call_wall_ns"], 0)

    def test_unfinished_main_thread_poll_is_rejected(self):
        parsed, clock, native, driver = fixture()
        native.append({"pid": 42, "tid": 43, "mono_ns": 1510, "kind": "poll-start", "id": 3})
        with self.assertRaisesRegex(analyze.TraceError, "unfinished native poll"):
            analyze.analyze(parsed, clock, native, driver)

    def test_clock_brackets_intersect(self):
        parsed, clock, native, driver = fixture()
        clock["anchors"][0].update(before_ns=1095, after_ns=1107)
        clock["anchors"][1].update(before_ns=2997, after_ns=3003)
        report = analyze.analyze(parsed, clock, native, driver)
        self.assertEqual(report["clock_alignment"]["offset_interval_ns"], [997, 1003])
        self.assertEqual(report["clock_alignment"]["offset_ns"], 1000)
        self.assertEqual(report["clock_alignment"]["alignment_uncertainty_ns"], 3)

    def test_clock_mismatch_is_rejected(self):
        parsed, clock, native, driver = fixture()
        clock["anchors"][1].update(before_ns=3100, after_ns=3101)
        with self.assertRaisesRegex(analyze.TraceError, "constant-offset"):
            analyze.analyze(parsed, clock, native, driver)

    def test_missing_counter_ack_is_rejected(self):
        parsed, clock, native, driver = fixture()
        native.pop()
        with self.assertRaisesRegex(analyze.TraceError, "0 counter acknowledgements"):
            analyze.analyze(parsed, clock, native, driver)

    def test_duplicate_counter_ack_is_rejected(self):
        parsed, clock, native, driver = fixture()
        native.append(copy.deepcopy(native[-1]))
        with self.assertRaisesRegex(analyze.TraceError, "2 counter acknowledgements"):
            analyze.analyze(parsed, clock, native, driver)

    def test_native_geometry_mismatch_is_rejected(self):
        parsed, clock, native, driver = fixture()
        native[0]["width"] = 999
        with self.assertRaisesRegex(analyze.TraceError, "native and application"):
            analyze.analyze(parsed, clock, native, driver)

    def test_missing_initial_native_configure_is_rejected(self):
        parsed, clock, native, driver = fixture()
        native.pop(0)
        with self.assertRaisesRegex(analyze.TraceError, "no preceding native configure"):
            analyze.analyze(parsed, clock, native, driver)

    def test_no_repaint_cannot_count_as_new_size(self):
        parsed, clock, native, driver = fixture()
        parsed = parsed.replace('\\"repainted\\": true', '\\"repainted\\": false')
        with self.assertRaisesRegex(analyze.TraceError, "0 new-size swaps"):
            analyze.analyze(parsed, clock, native, driver)

    def test_partial_regions_outside_resize_are_reported(self):
        parsed, clock, native, driver = fixture()
        lines = parsed.splitlines()
        lines.insert(0, 'M=1 P=0 G=9 RegionEnd Time=90 Task=0 Type="fluidui.surface"')
        lines.append('M=1 P=0 G=9 RegionBegin Time=2100 Task=0 Type="fluidui.surface"')
        report = analyze.analyze("\n".join(lines), clock, native, driver)
        self.assertEqual(len(report["boundary_truncations"]), 2)
        self.assertEqual(report["boundary_truncations"][0]["end"], 1090)
        self.assertEqual(report["boundary_truncations"][1]["start"], 3100)

    def test_partial_region_overlapping_resize_is_rejected(self):
        parsed, clock, native, driver = fixture()
        parsed += '\nM=1 P=0 G=9 RegionEnd Time=2100 Task=0 Type="fluidui.surface"'
        with self.assertRaisesRegex(analyze.TraceError, "overlaps measured resizing"):
            analyze.analyze(parsed, clock, native, driver)

    def test_crossed_regions_are_rejected(self):
        parsed, clock, native, driver = fixture()
        parsed = parsed.replace('RegionEnd Time=570 Task=0 Type="fluidui.app-layout"',
                                'RegionEnd Time=570 Task=0 Type="fluidui.surface"')
        with self.assertRaisesRegex(analyze.TraceError, "crossed runtime region"):
            analyze.analyze(parsed, clock, native, driver)

    def test_ambiguous_frame_order_is_rejected(self):
        parsed, clock, native, driver = fixture()
        clock["anchors"][0].update(before_ns=1000, after_ns=1200)
        clock["anchors"][1].update(before_ns=2900, after_ns=3100)
        with self.assertRaisesRegex(analyze.TraceError, "ordering ambiguous"):
            analyze.analyze(parsed, clock, native, driver)

    def test_other_pid_events_cannot_acknowledge_resize(self):
        parsed, clock, native, driver = fixture()
        native[-1]["pid"] = 99
        with self.assertRaisesRegex(analyze.TraceError, "0 counter acknowledgements"):
            analyze.analyze(parsed, clock, native, driver)


if __name__ == "__main__":
    unittest.main()
