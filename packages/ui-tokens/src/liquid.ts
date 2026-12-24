/**
 * The liquid of the design: drops joined by necks. The geometry and the springs are pure, so a
 * still picture and a frame of an animation are drawn by the same code.
 */

export type Point = readonly [number, number];

/** The paths of one frame: the liquid, its reflections, and the core of the running step. */
export interface Frame {
  body: string;
  glint: string;
  core: string;
}

const { PI } = Math;
const mix = (a: number, b: number, u: number) => a + (b - a) * u;
const clamp = (v: number, a: number, b: number) => Math.max(a, Math.min(b, v));
const num = (n: number) => Math.round(n * 100) / 100;

/** A disc as a path. A radius too small to be seen draws nothing. */
export function disc(x: number, y: number, r: number): string {
  if (r < 0.2) return '';
  const arc = `a${num(r)} ${num(r)} 0 1 1 `;
  return `M${num(x - r)} ${num(y)}${arc}${num(2 * r)} 0${arc}${num(-2 * r)} 0Z`;
}

/** An ellipse turned by `deg` degrees. */
export function oval(x: number, y: number, rx: number, ry: number, deg: number): string {
  const c = Math.cos((deg * PI) / 180) * rx;
  const s = Math.sin((deg * PI) / 180) * rx;
  const arc = `A${num(rx)} ${num(ry)} ${num(deg)} 1 1 `;
  const from = `${num(x - c)} ${num(y - s)}`;
  return `M${from}${arc}${num(x + c)} ${num(y + s)}${arc}${from}Z`;
}

/** The neck between two drops, `h` thick on each side of the axis. */
export function neck(a: Point, r1: number, b: Point, r2: number, h: number): string {
  const [x1, y1] = a;
  const d = Math.hypot(b[0] - x1, b[1] - y1);
  if (d <= Math.abs(r1 - r2) + 0.5 || h < 0.3) return '';
  const ux = (b[0] - x1) / d;
  const uy = (b[1] - y1) / d;
  const at = (along: number, across: number) =>
    `${num(x1 + ux * along - uy * across)} ${num(y1 + uy * along + ux * across)}`;
  const angle = (r: number) => Math.asin(clamp(clamp(h / r, 0, 1) * 0.5 + 0.45, 0, 0.99));
  let a1 = angle(r1);
  let a2 = angle(r2);
  const need = Math.min(r1, r2) * 0.3;
  // Close drops: open the angles until there is room for the neck.
  for (let i = 0; i < 8 && d - r1 * Math.cos(a1) - r2 * Math.cos(a2) < need; i++) {
    a1 = mix(a1, PI / 2, 0.35);
    a2 = mix(a2, PI / 2, 0.35);
  }
  const ax = r1 * Math.cos(a1);
  const ay = r1 * Math.sin(a1);
  const bx = d - r2 * Math.cos(a2);
  const by = r2 * Math.sin(a2);
  const m = (ax + bx) / 2;
  const k = (bx - ax) * 0.27;
  const e = Math.min(h, (ay + by) / 2);
  const side = (s: number) =>
    [
      at(ax, s * ay),
      at(ax + k * Math.sin(a1), s * (ay - k * Math.cos(a1))),
      at(m - k, s * e),
      at(m, s * e),
      at(m + k, s * e),
      at(bx - k * Math.sin(a2), s * (by - k * Math.cos(a2))),
      at(bx, s * by),
    ] as const;
  const t = side(-1);
  const u = side(1);
  return `M${t[0]}C${t[1]} ${t[2]} ${t[3]}C${t[4]} ${t[5]} ${t[6]}L${u[6]}C${u[5]} ${u[4]} ${u[3]}C${u[2]} ${u[1]} ${u[0]}Z`;
}

/** The arc of light on the upper left of a drop. */
export function glint(x: number, y: number, r: number): string {
  const q = r * 0.74;
  const at = (deg: number) =>
    `${num(x + q * Math.cos((deg * PI) / 180))} ${num(y + q * Math.sin((deg * PI) / 180))}`;
  return `M${at(196)}A${num(q)} ${num(q)} 0 0 1 ${at(238)}`;
}

/** A damped spring: a position and its speed. */
interface Spring {
  x: number;
  v: number;
}

/**
 * A row of drops. The liquid pours up to the step `k` (-1: none) and, while that step runs, pushes
 * towards the next one with a core inside.
 */
export class Chain {
  private h: number;
  private c: number;
  private z = 0;
  private v = 0;
  private w = 0;
  private t = 0;
  private awake = false;
  private readonly swell: Spring[];
  private readonly neckSwell: Spring[];

  constructor(
    private readonly points: readonly Point[],
    private readonly radius: number,
    private k: number,
    private live = false,
  ) {
    this.h = this.c = k;
    this.swell = points.map(() => ({ x: 0, v: 0 }));
    this.neckSwell = points.map(() => ({ x: 0, v: 0 }));
    this.snap();
  }

  set(k: number, live: boolean): void {
    if (k !== this.k || live !== this.live) this.awake = true;
    this.k = k;
    this.live = live;
  }

  /** Jumps to the final state. */
  snap(): void {
    this.h = this.c = this.k;
    this.z = this.live ? 1 : 0;
    this.v = this.w = 0;
    this.awake = false;
    for (const spring of [...this.swell, ...this.neckSwell]) spring.x = spring.v = 0;
  }

  /** Advances by `dt` seconds. False once nothing moves. */
  tick(dt: number): boolean {
    // A running last step has nothing to push towards.
    const pushes = this.live && this.k < this.points.length - 1;
    if (!this.awake && !pushes) return false;
    this.t += dt;
    const n = this.points.length;
    const beat = (this.t % 1.5) / 1.5;
    const push = pushes && beat < 0.36 ? 0.3 * Math.sin((beat / 0.36) * PI) : 0;
    const goal = this.k + push;
    const z = dt / 4;
    for (let i = 0; i < 4; i++) {
      const was = Math.floor(this.h + 1e-4);
      this.v += ((goal - this.h) * 120 - this.v * 12.5) * z;
      this.h = clamp(this.h + this.v * z, -1, n - 0.72);
      const now = Math.floor(this.h + 1e-4);
      // The liquid reaches a drop: it swells, and the neck behind it with it.
      if (now > was) this.bump(now);
      this.w += ((this.h - this.c) * 210 - this.w * 21) * z;
      this.c = Math.min(this.c + this.w * z, this.h + 0.04);
      for (const spring of [...this.swell, ...this.neckSwell]) {
        spring.v += (-spring.x * 330 - spring.v * 9.5) * z;
        spring.x += spring.v * z;
      }
    }
    this.z = clamp(this.z + (this.live ? 1 : -1) * dt * 5, 0, 1);
    let move = this.z === (this.live ? 1 : 0) ? 0 : 1;
    for (const spring of [...this.swell, ...this.neckSwell]) {
      move += Math.abs(spring.x) + Math.abs(spring.v) / 20;
    }
    move += Math.abs(goal - this.h) + Math.abs(this.v) + Math.abs(this.c - this.h);
    if (move < 0.004) {
      this.awake = false;
      if (!pushes) this.snap();
    }
    return true;
  }

  draw(): Frame {
    const { points, radius: R, h } = this;
    const f = Math.floor(h + 1e-4);
    const u = h - f;
    const thick = 0.6;
    const r = (i: number) => R * (1 + clamp(this.swell[i]?.x ?? 0, -0.3, 0.4) * 0.55);
    const g = (i: number) => R * (thick + clamp(this.neckSwell[i]?.x ?? 0, -0.3, 0.3) * 0.7);
    let body = '';
    let light = '';
    points.forEach((a, i) => {
      if (i > f) return;
      body += disc(a[0], a[1], r(i));
      light += glint(a[0], a[1], r(i));
      const next = points[i + 1];
      if (i < f && next) body += neck(a, r(i), next, r(i + 1), g(i));
    });
    if (u > 0.002) {
      const a = points[f];
      if (!a) {
        const first = points[0];
        if (f < 0 && first) body += disc(first[0], first[1], R * u);
      } else {
        // Past the last drop, the overshoot goes on in the same direction.
        const before = points[f - 1] ?? a;
        const b: Point = points[f + 1] ?? [a[0] * 2 - before[0], a[1] * 2 - before[1]];
        const x = mix(a[0], b[0], u);
        const y = mix(a[1], b[1], u);
        const k = Math.sin(PI * u);
        const head = R * (1 - 0.4 * k);
        body += disc(x, y, head) + neck(a, r(f), [x, y], head, R * (thick - 0.27 * k));
      }
    }
    return { body, glint: light, core: this.z > 0.02 ? this.core() : '' };
  }

  private bump(at: number): void {
    const reached = this.swell[at];
    if (!reached) return;
    reached.v += 5.2;
    const behind = this.neckSwell[at - 1];
    if (behind) behind.v += 6;
    const previous = this.swell[at - 1];
    if (previous) previous.v -= 1.6;
  }

  private core(): string {
    const { points, radius: R } = this;
    const n = points.length;
    const c = clamp(this.c, 0, n - 1);
    const i = Math.max(Math.min(Math.floor(c), n - 2), 0);
    const a = points[i];
    if (!a) return '';
    const b = points[i + 1] ?? a;
    const u = c - i;
    const k = Math.sin(PI * u);
    const on = clamp(this.c + 1, 0, 1) * this.z * (2 - this.z);
    const D = Math.hypot(b[0] - a[0], b[1] - a[1]);
    const w = this.h - Math.floor(this.h + 1e-4);
    // The core never leaves the liquid.
    const edge = this.h * D + R * (1 - 0.4 * Math.sin(PI * w)) * 0.84 - this.c * D;
    const ry = R * mix(0.74, 0.36, k) * on;
    const wide = Math.min((R * 0.74 * R * 0.74) / Math.max(ry, 1), R * 1.15);
    const rx = clamp(wide, 0, Math.max(edge, R * 0.5)) * on;
    return oval(
      mix(a[0], b[0], u),
      mix(a[1], b[1], u),
      Math.max(rx, 0.1),
      Math.max(ry, 0.1),
      (Math.atan2(b[1] - a[1], b[0] - a[0]) * 180) / PI,
    );
  }
}

/**
 * Two drops that attract each other: apart they reach for one another, joined they are one. With
 * `eager` they try harder, such as while an account is being connected.
 */
export class Pair {
  private g = 0;
  private v = 0;
  private t = 0;

  constructor(
    private readonly points: readonly [Point, Point],
    private readonly radius: number,
    private joined: boolean,
    private eager = false,
  ) {
    this.snap();
  }

  set(joined: boolean, eager: boolean): void {
    this.joined = joined;
    this.eager = eager;
  }

  snap(): void {
    this.g = this.joined ? 1 : 0.16;
    this.v = 0;
  }

  /** Advances by `dt` seconds. False once joined and still. */
  tick(dt: number): boolean {
    if (this.joined && this.g === 1 && this.v === 0) return false;
    this.t += dt;
    const period = this.eager ? 0.75 : 2.3;
    const beat = (this.t % period) / period;
    const pulse = beat < 0.5 ? (this.eager ? 0.2 : 0.24) * Math.sin(beat * 2 * PI) ** 2 : 0;
    const goal = this.joined ? 1 : (this.eager ? 0.2 : 0.1) + pulse;
    const z = dt / 4;
    for (let i = 0; i < 4; i++) {
      this.v += ((goal - this.g) * 150 - this.v * 8.5) * z;
      this.g += this.v * z;
      if (!this.joined) this.g = clamp(this.g, 0, 0.47);
    }
    if (this.joined && Math.abs(this.g - 1) + Math.abs(this.v) < 0.004) this.snap();
    return true;
  }

  draw(): Frame {
    const [a, b] = this.points;
    const R = this.radius;
    const g = Math.max(this.g, 0);
    const r = R * (1 + (this.joined ? (g - 1) * 0.16 : 0));
    const link = clamp((g - 0.47) / 0.53, 0, 1.6);
    let body = disc(a[0], a[1], r) + disc(b[0], b[1], r);
    if (link > 0) {
      body += neck(a, r, b, r, R * 0.62 * link + 2);
    } else {
      const reach = (p: Point, q: Point, share: number) => {
        const D = Math.hypot(q[0] - p[0], q[1] - p[1]);
        const l = (R * 0.62 + (D / 2 - R * 0.62) * g * 2 * share) / D;
        const x = mix(p[0], q[0], l);
        const y = mix(p[1], q[1], l);
        const tip = R * mix(0.4, 0.13, g * 2);
        return disc(x, y, tip) + neck(p, r, [x, y], tip, tip * 0.9);
      };
      body += reach(a, b, 1) + reach(b, a, 0.86);
    }
    return { body, glint: glint(a[0], a[1], r) + glint(b[0], b[1], r), core: '' };
  }
}
