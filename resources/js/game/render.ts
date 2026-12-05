import type { Frame, Gopher } from './protocol';

export interface World {
    size: number;
    tickRate: number;
    viewBase: number;
    viewPerRadius: number;
}

/** The two latest frames, indexed and ordered once per frame rather than on every paint. */
export interface Scene {
    previous: Map<number, Gopher>;
    current: Frame;
    previousCamera: { x: number; y: number };
    ordered: Gopher[];
}

const gridSpacing = 100;
const pelletRadius = 5;
const pelletColors = Array.from({ length: 256 }, (_, value) => hue(value, 70, 62));
const nameHeight = 22;
const maxPixelRatio = 2;

/** The canvas resolution: the screen's own, up to 2×, past which phones paint far more pixels for no visible gain. */
export function pixelRatio(): number {
    return Math.min(devicePixelRatio, maxPixelRatio);
}

export function prepareScene(previous: Frame | null, current: Frame): Scene {
    return {
        previous: new Map(previous?.gophers.map((gopher) => [gopher.id, gopher])),
        current,
        previousCamera: { x: previous?.cameraX ?? current.cameraX, y: previous?.cameraY ?? current.cameraY },
        ordered: [...current.gophers].sort((a, b) => Number(a.self) - Number(b.self) || a.r - b.r),
    };
}

/**
 * Draws the world between the previous and current frames, one tick behind
 * the server, so gophers glide instead of jumping 20 times a second.
 */
export function drawWorld(ctx: CanvasRenderingContext2D, world: World, scene: Scene, now: number) {
    const { current } = scene;
    const ratio = pixelRatio();
    const width = ctx.canvas.width / ratio;
    const height = ctx.canvas.height / ratio;
    const progress = Math.min(Math.max((now - current.receivedAt) / (1000 / world.tickRate), 0), 1);

    const cameraX = lerp(scene.previousCamera.x, current.cameraX, progress);
    const cameraY = lerp(scene.previousCamera.y, current.cameraY, progress);
    const view = world.viewBase + current.selfRadius * world.viewPerRadius;
    const scale = Math.max(width, height) / (2 * view);
    const screenX = (x: number) => (x - cameraX) * scale + width / 2;
    const screenY = (y: number) => (y - cameraY) * scale + height / 2;

    ctx.setTransform(ratio, 0, 0, ratio, 0, 0);
    ctx.fillStyle = '#0b1020';
    ctx.fillRect(0, 0, width, height);
    drawGrid(ctx, world.size, cameraX, cameraY, width, height, scale, screenX, screenY);

    const visible = (x: number, y: number, radius: number, below = 0) =>
        x + radius > 0 && x - radius < width && y + radius + below > 0 && y - radius < height;

    const pelletSize = pelletRadius * scale;
    for (const pellet of current.pellets) {
        const x = screenX(pellet.x);
        const y = screenY(pellet.y);
        if (visible(x, y, pelletSize)) {
            circle(ctx, x, y, pelletSize, pelletColors[pellet.hue]);
        }
    }

    for (const gopher of scene.ordered) {
        const last = scene.previous.get(gopher.id) ?? gopher;
        const x = screenX(lerp(last.x, gopher.x, progress));
        const y = screenY(lerp(last.y, gopher.y, progress));
        const radius = lerp(last.r, gopher.r, progress) * scale;
        // The ears reach past the body, and a human's name hangs below it.
        if (!visible(x, y, radius * 1.1, gopher.human ? nameHeight : 0)) {
            continue;
        }

        const dx = gopher.x - last.x;
        const dy = gopher.y - last.y;
        const moving = dx !== 0 || dy !== 0;
        drawGopher(
            ctx,
            gopher,
            x,
            y,
            radius,
            moving ? Math.cos(Math.atan2(dy, dx)) : 0,
            moving ? Math.sin(Math.atan2(dy, dx)) : 0,
        );
    }
}

function drawGrid(
    ctx: CanvasRenderingContext2D,
    size: number,
    cameraX: number,
    cameraY: number,
    width: number,
    height: number,
    scale: number,
    screenX: (x: number) => number,
    screenY: (y: number) => number,
) {
    const halfWidth = width / 2 / scale;
    const halfHeight = height / 2 / scale;
    const left = Math.max(0, Math.floor((cameraX - halfWidth) / gridSpacing) * gridSpacing);
    const right = Math.min(size, cameraX + halfWidth);
    const top = Math.max(0, Math.floor((cameraY - halfHeight) / gridSpacing) * gridSpacing);
    const bottom = Math.min(size, cameraY + halfHeight);

    ctx.strokeStyle = 'rgba(148, 163, 184, 0.08)';
    ctx.lineWidth = 1;
    ctx.beginPath();
    for (let x = left; x <= right; x += gridSpacing) {
        ctx.moveTo(screenX(x), screenY(top));
        ctx.lineTo(screenX(x), screenY(bottom));
    }
    for (let y = top; y <= bottom; y += gridSpacing) {
        ctx.moveTo(screenX(left), screenY(y));
        ctx.lineTo(screenX(right), screenY(y));
    }
    ctx.stroke();

    ctx.strokeStyle = 'rgba(0, 173, 216, 0.6)';
    ctx.lineWidth = 3;
    ctx.strokeRect(screenX(0), screenY(0), size * scale, size * scale);
}

function drawGopher(
    ctx: CanvasRenderingContext2D,
    gopher: Gopher,
    x: number,
    y: number,
    radius: number,
    lookX: number,
    lookY: number,
) {
    const outline = hue(gopher.hue, 55, 38);

    circle(ctx, x - radius * 0.62, y - radius * 0.72, radius * 0.26, outline);
    circle(ctx, x + radius * 0.62, y - radius * 0.72, radius * 0.26, outline);

    circle(ctx, x, y, radius, hue(gopher.hue, 65, 62));
    ctx.strokeStyle = gopher.self ? '#ffffff' : outline;
    ctx.lineWidth = gopher.self ? Math.max(2, radius * 0.08) : Math.max(1, radius * 0.05);
    ctx.stroke();

    for (const side of [-1, 1]) {
        const eyeX = x + side * radius * 0.34;
        const eyeY = y - radius * 0.18;
        circle(ctx, eyeX, eyeY, radius * 0.27, '#ffffff');
        circle(ctx, eyeX + lookX * radius * 0.1, eyeY + lookY * radius * 0.1, radius * 0.11, '#0f172a');
    }

    circle(ctx, x, y + radius * 0.3, radius * 0.2, hue(gopher.hue, 45, 80));
    ctx.fillStyle = '#ffffff';
    ctx.fillRect(x - radius * 0.09, y + radius * 0.42, radius * 0.18, radius * 0.16);

    if (gopher.human) {
        ctx.font = '600 13px "Instrument Sans", ui-sans-serif, system-ui, sans-serif';
        ctx.textAlign = 'center';
        ctx.lineWidth = 3;
        ctx.strokeStyle = 'rgba(11, 16, 32, 0.85)';
        ctx.strokeText(gopher.name, x, y + radius + 16);
        ctx.fillStyle = gopher.self ? '#facc15' : '#f8fafc';
        ctx.fillText(gopher.name, x, y + radius + 16);
    }
}

function circle(ctx: CanvasRenderingContext2D, x: number, y: number, radius: number, color: string) {
    ctx.beginPath();
    ctx.arc(x, y, Math.max(radius, 0.5), 0, Math.PI * 2);
    ctx.fillStyle = color;
    ctx.fill();
}

function hue(value: number, saturation: number, lightness: number): string {
    return `hsl(${Math.round((value / 256) * 360)} ${saturation}% ${lightness}%)`;
}

function lerp(from: number, to: number, progress: number): number {
    return from + (to - from) * progress;
}
