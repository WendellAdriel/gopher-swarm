import type { Frame, Gopher } from './protocol';

const worldSize = 4000;
const tickMs = 50;
const viewBase = 800;
const viewPerRadius = 3;
const gridSpacing = 100;
const pelletRadius = 5;

interface Point {
    x: number;
    y: number;
}

/**
 * Draws the world between the previous and current frames, one tick behind
 * the server, so gophers glide instead of jumping 20 times a second.
 */
export function drawWorld(ctx: CanvasRenderingContext2D, previous: Frame | null, current: Frame, now: number) {
    const { width, height } = ctx.canvas;
    const progress = Math.min(Math.max((now - current.receivedAt) / tickMs, 0), 1);
    const before = new Map(previous?.gophers.map((gopher) => [gopher.id, gopher]));

    const camera = {
        x: lerp(previous?.cameraX ?? current.cameraX, current.cameraX, progress),
        y: lerp(previous?.cameraY ?? current.cameraY, current.cameraY, progress),
    };
    const view = viewBase + current.selfRadius * viewPerRadius;
    const scale = Math.max(width, height) / (2 * view);
    const toScreen = (x: number, y: number): Point => ({
        x: (x - camera.x) * scale + width / 2,
        y: (y - camera.y) * scale + height / 2,
    });

    ctx.fillStyle = '#0b1020';
    ctx.fillRect(0, 0, width, height);
    drawGrid(ctx, camera, scale, toScreen);

    for (const pellet of current.pellets) {
        const at = toScreen(pellet.x, pellet.y);
        circle(ctx, at, pelletRadius * scale, hue(pellet.hue, 70, 62));
    }

    const gophers = [...current.gophers].sort((a, b) => Number(a.self) - Number(b.self) || a.r - b.r);
    for (const gopher of gophers) {
        const last = before.get(gopher.id) ?? gopher;
        const x = lerp(last.x, gopher.x, progress);
        const y = lerp(last.y, gopher.y, progress);
        const facing = Math.atan2(gopher.y - last.y, gopher.x - last.x);
        drawGopher(ctx, gopher, toScreen(x, y), lerp(last.r, gopher.r, progress) * scale, facing);
    }
}

function drawGrid(
    ctx: CanvasRenderingContext2D,
    camera: Point,
    scale: number,
    toScreen: (x: number, y: number) => Point,
) {
    const { width, height } = ctx.canvas;
    const halfWidth = width / 2 / scale;
    const halfHeight = height / 2 / scale;
    const left = Math.max(0, Math.floor((camera.x - halfWidth) / gridSpacing) * gridSpacing);
    const right = Math.min(worldSize, camera.x + halfWidth);
    const top = Math.max(0, Math.floor((camera.y - halfHeight) / gridSpacing) * gridSpacing);
    const bottom = Math.min(worldSize, camera.y + halfHeight);

    ctx.strokeStyle = 'rgba(148, 163, 184, 0.08)';
    ctx.lineWidth = 1;
    ctx.beginPath();
    for (let x = left; x <= right; x += gridSpacing) {
        const from = toScreen(x, top);
        const to = toScreen(x, bottom);
        ctx.moveTo(from.x, from.y);
        ctx.lineTo(to.x, to.y);
    }
    for (let y = top; y <= bottom; y += gridSpacing) {
        const from = toScreen(left, y);
        const to = toScreen(right, y);
        ctx.moveTo(from.x, from.y);
        ctx.lineTo(to.x, to.y);
    }
    ctx.stroke();

    const corner = toScreen(0, 0);
    ctx.strokeStyle = 'rgba(0, 173, 216, 0.6)';
    ctx.lineWidth = 3;
    ctx.strokeRect(corner.x, corner.y, worldSize * scale, worldSize * scale);
}

function drawGopher(ctx: CanvasRenderingContext2D, gopher: Gopher, at: Point, radius: number, facing: number) {
    const body = hue(gopher.hue, 65, 62);
    const outline = hue(gopher.hue, 55, 38);
    const look = Number.isNaN(facing) ? { x: 0, y: 0 } : { x: Math.cos(facing), y: Math.sin(facing) };

    for (const side of [-1, 1]) {
        circle(ctx, { x: at.x + side * radius * 0.62, y: at.y - radius * 0.72 }, radius * 0.26, outline);
    }

    circle(ctx, at, radius, body);
    ctx.strokeStyle = gopher.self ? '#ffffff' : outline;
    ctx.lineWidth = gopher.self ? Math.max(2, radius * 0.08) : Math.max(1, radius * 0.05);
    ctx.stroke();

    for (const side of [-1, 1]) {
        const eye = { x: at.x + side * radius * 0.34, y: at.y - radius * 0.18 };
        circle(ctx, eye, radius * 0.27, '#ffffff');
        circle(ctx, { x: eye.x + look.x * radius * 0.1, y: eye.y + look.y * radius * 0.1 }, radius * 0.11, '#0f172a');
    }

    circle(ctx, { x: at.x, y: at.y + radius * 0.3 }, radius * 0.2, hue(gopher.hue, 45, 80));
    ctx.fillStyle = '#ffffff';
    ctx.fillRect(at.x - radius * 0.09, at.y + radius * 0.42, radius * 0.18, radius * 0.16);

    if (gopher.human) {
        ctx.font = '600 13px "Instrument Sans", ui-sans-serif, system-ui, sans-serif';
        ctx.textAlign = 'center';
        ctx.lineWidth = 3;
        ctx.strokeStyle = 'rgba(11, 16, 32, 0.85)';
        ctx.strokeText(gopher.name, at.x, at.y + radius + 16);
        ctx.fillStyle = gopher.self ? '#facc15' : '#f8fafc';
        ctx.fillText(gopher.name, at.x, at.y + radius + 16);
    }
}

function circle(ctx: CanvasRenderingContext2D, at: Point, radius: number, color: string) {
    ctx.beginPath();
    ctx.arc(at.x, at.y, Math.max(radius, 0.5), 0, Math.PI * 2);
    ctx.fillStyle = color;
    ctx.fill();
}

function hue(value: number, saturation: number, lightness: number): string {
    return `hsl(${Math.round((value / 256) * 360)} ${saturation}% ${lightness}%)`;
}

function lerp(from: number, to: number, progress: number): number {
    return from + (to - from) * progress;
}
