export interface Score {
    name: string;
    mass: number;
    seconds: number;
    eatenBy: string;
}

const width = 1200;
const height = 630;
const site = 'gopher-swarm.laravel.cloud';

/** The mass a gopher of the given radius has; the inverse of radius() in arena/player.go. */
export function massFromRadius(radius: number): number {
    return Math.max(0, ((radius - 4) / 4) ** 2);
}

/** Draws a 1200×630 card with the player's score, sized for social previews. */
export async function drawScoreCard(score: Score): Promise<Blob> {
    const canvas = document.createElement('canvas');
    canvas.width = width;
    canvas.height = height;
    const ctx = canvas.getContext('2d');
    if (!ctx) {
        throw new Error('This browser cannot draw the score card.');
    }

    const [icon] = await Promise.all([loadImage('/apple-touch-icon.png'), document.fonts.ready]);

    const background = ctx.createRadialGradient(width * 0.7, height * 0.4, 0, width * 0.7, height * 0.4, width * 0.8);
    background.addColorStop(0, '#13203f');
    background.addColorStop(1, '#0b1020');
    ctx.fillStyle = background;
    ctx.fillRect(0, 0, width, height);

    ctx.strokeStyle = 'rgba(148, 163, 184, 0.08)';
    ctx.lineWidth = 1;
    ctx.beginPath();
    for (let x = 0; x <= width; x += 60) {
        ctx.moveTo(x, 0);
        ctx.lineTo(x, height);
    }
    for (let y = 0; y <= height; y += 60) {
        ctx.moveTo(0, y);
        ctx.lineTo(width, y);
    }
    ctx.stroke();

    ctx.drawImage(icon, 80, 72, 96, 96);
    ctx.textBaseline = 'alphabetic';
    ctx.fillStyle = '#ffffff';
    ctx.font = '400 56px "Instrument Serif", ui-serif, Georgia, serif';
    ctx.fillText('Gopher Swarm', 200, 138);

    ctx.fillStyle = '#94a3b8';
    ctx.font = '500 34px "Instrument Sans", ui-sans-serif, system-ui, sans-serif';
    ctx.fillText(fit(ctx, score.name, width - 160), 80, 260);

    ctx.fillStyle = '#00ADD8';
    ctx.font = '600 150px "Instrument Sans", ui-sans-serif, system-ui, sans-serif';
    const mass = String(Math.round(score.mass));
    ctx.fillText(mass, 74, 410);
    const massWidth = ctx.measureText(mass).width;
    ctx.fillStyle = '#e2e8f0';
    ctx.font = '500 40px "Instrument Sans", ui-sans-serif, system-ui, sans-serif';
    ctx.fillText('mass', 74 + massWidth + 20, 410);

    ctx.fillStyle = '#cbd5e1';
    ctx.font = '400 32px "Instrument Sans", ui-sans-serif, system-ui, sans-serif';
    ctx.fillText(
        fit(ctx, `Survived ${formatDuration(score.seconds)} · eaten by ${score.eatenBy}`, width - 160),
        80,
        480,
    );

    ctx.fillStyle = '#facc15';
    ctx.font = '600 30px "Instrument Sans", ui-sans-serif, system-ui, sans-serif';
    ctx.fillText(`Can you beat it? ${site}`, 80, 560);

    return new Promise((resolve, reject) =>
        canvas.toBlob(
            (blob) => (blob ? resolve(blob) : reject(new Error('The score card could not be saved.'))),
            'image/png',
        ),
    );
}

function loadImage(src: string): Promise<HTMLImageElement> {
    return new Promise((resolve, reject) => {
        const image = new Image();
        image.onload = () => resolve(image);
        image.onerror = () => reject(new Error(`Could not load ${src}.`));
        image.src = src;
    });
}

/** Shortens text with an ellipsis until it fits maxWidth in the current font. */
function fit(ctx: CanvasRenderingContext2D, text: string, maxWidth: number): string {
    let fitted = text;
    while (fitted.length > 1 && ctx.measureText(fitted).width > maxWidth) {
        fitted = fitted.slice(0, -2) + '…';
    }

    return fitted;
}

function formatDuration(seconds: number): string {
    const whole = Math.max(1, Math.round(seconds));
    if (whole < 60) {
        return `${whole}s`;
    }

    return `${Math.floor(whole / 60)}m ${String(whole % 60).padStart(2, '0')}s`;
}
