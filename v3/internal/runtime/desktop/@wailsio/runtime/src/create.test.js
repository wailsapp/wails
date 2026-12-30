// Creation functions used by generated bindings.
import { describe, expect, it } from "vitest";
import * as Create from "./create";

describe("Create", () => {
    it("Any returns its input", () => {
        const o = {};
        expect(Create.Any(o)).toBe(o);
    });

    it("ByteSlice maps null and undefined to an empty string", () => {
        expect([null, undefined, "aGk="].map(Create.ByteSlice)).toEqual(["", "", "aGk="]);
    });

    it("Array converts in place and maps null to []", () => {
        const source = [1, 2];
        expect(Create.Array((x) => x * 2)(source)).toBe(source);
        expect(source).toEqual([2, 4]);
        expect(Create.Array((x) => x)(null)).toEqual([]);
        expect(Create.Array(Create.Any)(null)).toEqual([]);
        expect(Create.Array(Create.Any)(source)).toBe(source);
        // Only null is normalised: undefined is handled differently per element type.
        expect(Create.Array(Create.Any)(undefined)).toBeUndefined();
        expect(() => Create.Array((x) => x)(undefined)).toThrow(TypeError);
    });

    it("Map converts values in place and never applies the key creator", () => {
        const source = { a: 1 };
        const key = () => { throw new Error("key creator called"); };
        expect(Create.Map(key, (v) => v + 1)(source)).toBe(source);
        expect(source).toEqual({ a: 2 });
        expect(Create.Map(key, (v) => v)(null)).toEqual({});
        expect(Create.Map(key, Create.Any)(null)).toEqual({});
        expect(Create.Map(key, Create.Any)(source)).toBe(source);
    });

    it("Nullable", () => {
        expect(Create.Nullable(Create.Any)).toBe(Create.Any);
        const double = Create.Nullable((x) => x * 2);
        expect(double(null)).toBeNull();
        expect(double(3)).toBe(6);
    });

    it("Struct converts only the fields that are present", () => {
        expect(Create.Struct({ a: Create.Any })).toBe(Create.Any);
        expect(Create.Struct({})).toBe(Create.Any);
        const make = Create.Struct({ a: Create.Any, when: Create.DateFromTime, missing: () => 1 });
        const source = { a: 1, when: "2024-01-02T03:04:05Z", extra: true };
        const result = make(source);
        expect(result).toBe(source);
        expect(result.when.toISOString()).toBe("2024-01-02T03:04:05.000Z");
        expect(result).not.toHaveProperty("missing");
        expect(() => make(null)).toThrow(TypeError);
    });
});
