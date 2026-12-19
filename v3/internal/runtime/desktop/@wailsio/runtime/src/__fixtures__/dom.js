// A deliberately small DOM shim: only what the runtime sources touch.
// It is plain JavaScript so that tsc (allowJs: false) never emits it.

export class FakeEventTarget {
    listeners = [];

    addEventListener(type, fn, options) {
        const opts = typeof options === "boolean" ? { capture: options } : options ?? {};
        if (opts.signal?.aborted) return;
        if (this.listeners.some((l) => l.type === type && l.fn === fn && l.capture === !!opts.capture)) return;
        const entry = { type, fn, capture: !!opts.capture, once: !!opts.once };
        this.listeners.push(entry);
        opts.signal?.addEventListener("abort", () => this.drop(entry));
    }

    removeEventListener(type, fn) {
        this.listeners = this.listeners.filter((l) => l.type !== type || l.fn !== fn);
    }

    drop(entry) {
        this.listeners = this.listeners.filter((l) => l !== entry);
    }

    dispatchEvent(event) {
        if (!Object.prototype.hasOwnProperty.call(event, "target")) {
            Object.defineProperty(event, "target", { value: this, configurable: true });
        }
        Object.defineProperty(event, "currentTarget", { value: this, configurable: true });
        for (const entry of [...this.listeners]) {
            if (entry.type !== event.type) continue;
            if (entry.once) this.drop(entry);
            if (typeof entry.fn === "function") entry.fn.call(this, event);
            else entry.fn.handleEvent(event);
        }
        return !event.defaultPrevented;
    }
}

/** Build a plain event object whose methods record what the runtime did with it. */
export function makeEvent(type, props = {}) {
    return {
        type,
        defaultPrevented: false,
        propagationStopped: false,
        preventDefault() { this.defaultPrevented = true; },
        stopPropagation() { this.propagationStopped = true; },
        stopImmediatePropagation() { this.propagationStopped = true; },
        ...props,
    };
}

export class Node extends FakeEventTarget {
    parentNode = null;
    childNodes = [];

    get parentElement() {
        return this.parentNode instanceof Element ? this.parentNode : null;
    }

    appendChild(child) {
        child.parentNode = this;
        this.childNodes.push(child);
        return child;
    }

    contains(other) {
        for (let n = other; n; n = n.parentNode) {
            if (n === this) return true;
        }
        return false;
    }
}

class ClassList {
    set = new Set();
    add(name) { this.set.add(name); }
    remove(name) { this.set.delete(name); }
    contains(name) { return this.set.has(name); }
    [Symbol.iterator]() { return this.set[Symbol.iterator](); }
}

export class Element extends Node {
    attrs = new Map();
    classList = new ClassList();
    /** Own computed-style properties; unset ones are inherited from the parent. */
    css = {};
    style = { cursor: "" };
    rect = { left: 0, top: 0, right: 0, bottom: 0, width: 0, height: 0 };
    clientWidth = 0;
    clientHeight = 0;

    constructor(tagName = "div") {
        super();
        this.tagName = tagName.toUpperCase();
    }

    get id() { return this.getAttribute("id") ?? ""; }
    get attributes() { return [...this.attrs].map(([name, value]) => ({ name, value })); }
    getAttribute(name) { return this.attrs.get(name) ?? null; }
    setAttribute(name, value) { this.attrs.set(name, String(value)); }
    hasAttribute(name) { return this.attrs.has(name); }
    getBoundingClientRect() { return this.rect; }

    matches(selector) {
        return selector.split(",").some((part) => {
            const s = part.trim();
            if (s === "*") return true;
            const attr = /^\[([\w-]+)\]$/.exec(s);
            if (!attr) throw new Error(`unsupported selector: ${s}`);
            return this.hasAttribute(attr[1]);
        });
    }

    closest(selector) {
        for (let el = this; el; el = el.parentElement) {
            if (el.matches(selector)) return el;
        }
        return null;
    }

    querySelectorAll(selector) {
        const found = [];
        const walk = (node) => {
            for (const child of node.childNodes) {
                if (child instanceof Element && child.matches(selector)) found.push(child);
                walk(child);
            }
        };
        walk(this);
        return found;
    }
}

export class HTMLElement extends Element {
    isContentEditable = false;
}
export class HTMLInputElement extends HTMLElement {
    readOnly = false;
    disabled = false;
    constructor() { super("input"); }
}
export class HTMLTextAreaElement extends HTMLElement {
    readOnly = false;
    disabled = false;
    constructor() { super("textarea"); }
}

export class MouseEvent {
    constructor(type) {
        this.type = type;
        this.buttons = 0;
    }
}

export function element(tag, { attrs = {}, css = {}, ...props } = {}, parent) {
    const el = tag === "input" ? new HTMLInputElement()
        : tag === "textarea" ? new HTMLTextAreaElement()
            : new HTMLElement(tag);
    for (const [k, v] of Object.entries(attrs)) el.setAttribute(k, v);
    Object.assign(el.css, css);
    Object.assign(el, props);
    parent?.appendChild(el);
    return el;
}

export function createDocument({ readyState = "complete" } = {}) {
    const document = new Node();
    document.readyState = readyState;
    document.documentElement = element("html", {}, document);
    document.head = element("head", {}, document.documentElement);
    document.body = element("body", {}, document.documentElement);
    document.createElement = (tag) => element(tag);
    document.hit = null;
    document.elementFromPoint = () => document.hit;
    return document;
}

export function createWindow() {
    const window = new FakeEventTarget();
    Object.assign(window, {
        name: "",
        location: new URL("http://wails.localhost"),
        innerWidth: 800,
        innerHeight: 600,
        devicePixelRatio: 1,
        selection: null,
        frames_: [],
        // Late binding so that vi.useFakeTimers() applies.
        intervals: [],
        setInterval: (...args) => {
            const id = setInterval(...args);
            window.intervals.push(id);
            return id;
        },
        clearInterval: (...args) => clearInterval(...args),
        requestAnimationFrame: (fn) => window.frames_.push(fn),
        getSelection: () => window.selection,
        getComputedStyle(el) {
            return {
                get display() { return el.css.display ?? "block"; },
                get visibility() { return el.css.visibility ?? "visible"; },
                get contentVisibility() { return el.css.contentVisibility ?? "visible"; },
                getPropertyValue(name) {
                    for (let n = el; n; n = n.parentElement) {
                        if (name in n.css) return n.css[name];
                    }
                    return "";
                },
            };
        },
    });
    window.top = window;
    window.runFrames = () => {
        for (const fn of window.frames_.splice(0)) fn();
    };
    return window;
}
