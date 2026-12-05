import { useEffect, useRef, useState, type FormEvent, type ReactNode } from 'react';

import { connect, type GameClient } from '../game/client';
import type { Frame, Stats } from '../game/protocol';
import { drawWorld, pixelRatio, prepareScene, type Scene, type World } from '../game/render';
import { drawScoreCard, massFromRadius, type Score } from '../game/scorecard';

interface FameEntry {
    name: string;
    mass: number;
}

interface Props {
    socketPath: string;
    world: World;
    hallOfFame: FameEntry[];
}

type Phase =
    | { kind: 'joining' }
    | { kind: 'playing' }
    | { kind: 'eaten'; score: Score }
    | { kind: 'closed'; reason: string };

const nameKey = 'gopher-swarm:name';

export default function Game({ socketPath, world, hallOfFame }: Props) {
    const canvas = useRef<HTMLCanvasElement>(null);
    const client = useRef<GameClient | null>(null);
    const latest = useRef<Frame | null>(null);
    const scene = useRef<Scene | null>(null);
    const life = useRef({ name: '', bornAt: 0, peakMass: 0 });
    const [name, setName] = useState('');
    const [playing, setPlaying] = useState(false);
    const [connection, setConnection] = useState(0);
    const [phase, setPhase] = useState<Phase>({ kind: 'joining' });
    const [stats, setStats] = useState<Stats | null>(null);
    const [swarmMessage, setSwarmMessage] = useState('');

    useEffect(() => setName(localStorage.getItem(nameKey) ?? ''), []);

    useEffect(() => {
        if (playing) {
            return;
        }
        const controller = new AbortController();
        fetch('/api/stats', { signal: controller.signal })
            .then((response) => response.json() as Promise<Stats>)
            .then(setStats)
            .catch(() => {});
        return () => controller.abort();
    }, [playing]);

    useEffect(() => {
        if (!playing) {
            return;
        }

        client.current = connect(socketPath, name, world.tickRate, {
            onFrame(frame) {
                scene.current = prepareScene(latest.current, frame);
                latest.current = frame;
                life.current.peakMass = Math.max(life.current.peakMass, massFromRadius(frame.selfRadius));
            },
            onMessage(message) {
                switch (message.type) {
                    case 'welcome':
                        life.current = { name: message.name, bornAt: performance.now(), peakMass: 0 };
                        setPhase({ kind: 'playing' });
                        break;
                    case 'stats':
                        setStats(message);
                        break;
                    case 'eaten':
                        setPhase({
                            kind: 'eaten',
                            score: {
                                name: life.current.name,
                                mass: life.current.peakMass,
                                seconds: (performance.now() - life.current.bornAt) / 1000,
                                eatenBy: message.by,
                            },
                        });
                        break;
                    case 'swarm':
                        setSwarmMessage(
                            message.released > 0 ? `${message.released} gophers released` : 'The swarm is at its limit',
                        );
                        break;
                }
            },
            onClose(reason) {
                setPhase({ kind: 'closed', reason });
            },
        });

        return () => client.current?.close();
    }, [playing, connection, socketPath, name, world.tickRate]);

    useEffect(() => {
        const element = canvas.current;
        if (!element || !playing) {
            return;
        }
        const ctx = element.getContext('2d');
        if (!ctx) {
            return;
        }

        let frameRequest = 0;
        const draw = (now: number) => {
            if (scene.current) {
                drawWorld(ctx, world, scene.current, now);
            }
            frameRequest = requestAnimationFrame(draw);
        };
        const resize = () => {
            element.width = innerWidth * pixelRatio();
            element.height = innerHeight * pixelRatio();
        };
        const steer = (event: PointerEvent) => {
            const dx = event.clientX - innerWidth / 2;
            const dy = event.clientY - innerHeight / 2;
            const throttle = Math.min(Math.hypot(dx, dy) / (Math.min(innerWidth, innerHeight) / 4), 1);
            client.current?.steer(Math.atan2(dy, dx), throttle);
        };

        resize();
        frameRequest = requestAnimationFrame(draw);
        addEventListener('resize', resize);
        element.addEventListener('pointermove', steer);
        element.addEventListener('pointerdown', steer);

        return () => {
            cancelAnimationFrame(frameRequest);
            removeEventListener('resize', resize);
            element.removeEventListener('pointermove', steer);
            element.removeEventListener('pointerdown', steer);
        };
    }, [playing, world]);

    useEffect(() => {
        if (!swarmMessage) {
            return;
        }
        const timeout = setTimeout(() => setSwarmMessage(''), 3000);
        return () => clearTimeout(timeout);
    }, [swarmMessage]);

    const join = (event: FormEvent) => {
        event.preventDefault();
        localStorage.setItem(nameKey, name);
        setPhase({ kind: 'joining' });
        setPlaying(true);
    };

    const respawn = () => {
        client.current?.respawn();
        life.current = { ...life.current, bornAt: performance.now(), peakMass: 0 };
        setPhase({ kind: 'playing' });
    };

    const rejoin = () => {
        latest.current = null;
        scene.current = null;
        setStats(null);
        setSwarmMessage('');
        setPhase({ kind: 'joining' });
        setConnection((count) => count + 1);
    };

    return (
        <div className="fixed inset-0 overflow-hidden bg-[#0b1020] font-sans text-slate-100 select-none">
            {playing && <canvas ref={canvas} className="absolute inset-0 h-full w-full touch-none" />}

            {!playing && (
                <JoinScreen name={name} onName={setName} onJoin={join} stats={stats} hallOfFame={hallOfFame} />
            )}

            {playing && <Meter stats={stats} />}
            {playing && <Leaderboard stats={stats} />}

            {playing && phase.kind !== 'closed' && (
                <div className="absolute bottom-6 left-1/2 flex -translate-x-1/2 flex-col items-center gap-2">
                    {swarmMessage && (
                        <p role="status" className="rounded-full bg-slate-900/80 px-3 py-1 text-xs text-sky-200">
                            {swarmMessage}
                        </p>
                    )}
                    <button
                        type="button"
                        onClick={() => client.current?.swarm()}
                        className="rounded-full bg-[#00ADD8] px-5 py-2 text-sm font-semibold text-slate-950 shadow-lg shadow-sky-500/20 transition hover:bg-sky-300"
                    >
                        Release the swarm
                    </button>
                </div>
            )}

            {phase.kind === 'eaten' && (
                <Overlay
                    title="You were eaten"
                    detail={`by ${phase.score.eatenBy} at mass ${Math.round(phase.score.mass)}`}
                    action="Play again"
                    onAction={respawn}
                >
                    <ShareScore score={phase.score} />
                </Overlay>
            )}
            {phase.kind === 'closed' && playing && (
                <Overlay title="Disconnected" detail={phase.reason} action="Rejoin" onAction={rejoin} />
            )}
        </div>
    );
}

function JoinScreen({
    name,
    onName,
    onJoin,
    stats,
    hallOfFame,
}: {
    name: string;
    onName: (name: string) => void;
    onJoin: (event: FormEvent) => void;
    stats: Stats | null;
    hallOfFame: FameEntry[];
}) {
    return (
        <main className="absolute inset-0 flex flex-col items-center justify-center-safe gap-8 overflow-y-auto bg-[radial-gradient(circle_at_center,#13203f,#0b1020_70%)] px-6 py-10">
            <form onSubmit={onJoin} className="flex w-full max-w-sm flex-col items-center gap-6 text-center">
                <div className="flex flex-col gap-2">
                    <h1 className="font-serif text-5xl text-white">Gopher Swarm</h1>
                    <p className="text-sm text-slate-400">
                        Every gopher is a goroutine. One tiny Laravel Go binary runs the whole world.
                    </p>
                </div>
                <input
                    value={name}
                    onChange={(event) => onName(event.target.value)}
                    maxLength={16}
                    placeholder="Your gopher's name"
                    aria-label="Your gopher's name"
                    className="w-full rounded-lg border border-slate-700 bg-slate-900/80 px-4 py-3 text-center text-base outline-none focus:border-[#00ADD8]"
                />
                <button
                    type="submit"
                    className="w-full rounded-lg bg-[#00ADD8] px-4 py-3 font-semibold text-slate-950 transition hover:bg-sky-300"
                >
                    Play
                </button>
                <p className="text-xs text-slate-500">
                    {stats
                        ? `${stats.players} players and ${stats.bots} bots online`
                        : 'Move with your mouse or finger. Eat pellets and smaller gophers.'}
                </p>
            </form>
            <HallOfFame scores={hallOfFame} />
        </main>
    );
}

/** The all-time best scores, shown in the lobby so players have something to beat. */
function HallOfFame({ scores }: { scores: FameEntry[] }) {
    return (
        <section aria-labelledby="hall-of-fame" className="w-full max-w-sm text-sm">
            <h2
                id="hall-of-fame"
                className="mb-2 text-center text-xs font-semibold tracking-wide text-[#00ADD8] uppercase"
            >
                Hall of fame
            </h2>
            {scores.length === 0 ? (
                <p className="text-center text-slate-500">No scores yet. Pick a name and be the first.</p>
            ) : (
                <ol className="flex flex-col gap-1 rounded-xl border border-slate-700/60 bg-slate-950/60 p-4">
                    {scores.map((score, index) => (
                        <li key={score.name} className="flex justify-between gap-3">
                            <span className="truncate text-slate-300">
                                {index + 1}. {score.name}
                            </span>
                            <span className="font-mono text-slate-100">{score.mass}</span>
                        </li>
                    ))}
                </ol>
            )}
        </section>
    );
}

function Meter({ stats }: { stats: Stats | null }) {
    const rows: [string, string][] = stats
        ? [
              ['Players', String(stats.players)],
              ['Bots', String(stats.bots)],
              ['Goroutines', String(stats.goroutines)],
              ['RAM (RSS)', formatBytes(stats.rssBytes)],
              ['Heap', formatBytes(stats.heapBytes)],
              ['CPU', `${stats.cpuPercent.toFixed(1)}% of one CPU`],
              ['Tick', `${stats.tickRate.toFixed(1)} Hz · ${Math.round(stats.stepMicros)} µs`],
              ['Out', `${formatBytes(stats.bytesPerSecond)}/s · ${stats.framesPerSecond} frames/s`],
          ]
        : [];

    return (
        <aside
            data-meter
            className="pointer-events-none absolute top-3 right-3 left-3 rounded-xl border border-slate-700/60 bg-slate-950/75 p-3 text-[11px] backdrop-blur sm:top-4 sm:right-auto sm:left-4 sm:w-72 sm:p-4 sm:text-xs"
        >
            <h2 className="mb-1 font-semibold tracking-wide text-[#00ADD8] uppercase sm:mb-2">Live meter</h2>
            {stats === null && <p className="text-slate-500">Measuring…</p>}
            <dl className="grid grid-cols-[auto_1fr] gap-x-3 gap-y-0.5 sm:gap-y-1">
                {rows.map(([label, value]) => (
                    <div key={label} className="contents">
                        <dt className="text-slate-400">{label}</dt>
                        <dd className="text-right font-mono text-slate-100">{value}</dd>
                    </div>
                ))}
            </dl>
            {stats && <p className="mt-2 text-[10px] text-slate-500">Laravel Go · {stats.goVersion}</p>}
        </aside>
    );
}

function Leaderboard({ stats }: { stats: Stats | null }) {
    return (
        <aside className="pointer-events-none absolute top-4 right-4 hidden w-52 rounded-xl border border-slate-700/60 bg-slate-950/75 p-4 text-xs backdrop-blur sm:block [@media(max-height:500px)]:hidden">
            <h2 className="mb-2 font-semibold tracking-wide text-[#00ADD8] uppercase">Leaderboard</h2>
            <ol className="flex flex-col gap-1">
                {stats?.leaderboard.map((leader, index) => (
                    <li key={`${leader.name}-${index}`} className="flex justify-between gap-2">
                        <span className={`truncate ${leader.bot ? 'text-slate-400' : 'text-yellow-300'}`}>
                            {index + 1}. {leader.name}
                        </span>
                        <span className="font-mono text-slate-200">{leader.mass}</span>
                    </li>
                ))}
            </ol>
        </aside>
    );
}

function Overlay({
    title,
    detail,
    action,
    onAction,
    children,
}: {
    title: string;
    detail: string;
    action: string;
    onAction: () => void;
    children?: ReactNode;
}) {
    return (
        <div className="absolute inset-0 flex items-center justify-center bg-slate-950/60">
            <div
                role="alertdialog"
                aria-modal="true"
                aria-labelledby="overlay-title"
                aria-describedby="overlay-detail"
                className="flex flex-col items-center gap-3 rounded-xl border border-slate-700 bg-slate-900/90 px-8 py-6 text-center"
            >
                <h2 id="overlay-title" className="text-2xl font-semibold">
                    {title}
                </h2>
                <p id="overlay-detail" className="text-sm text-slate-400">
                    {detail}
                </p>
                {children}
                <button
                    type="button"
                    autoFocus
                    onClick={onAction}
                    className="rounded-lg bg-[#00ADD8] px-5 py-2 font-semibold text-slate-950 transition hover:bg-sky-300"
                >
                    {action}
                </button>
            </div>
        </div>
    );
}

/** Previews the player's score card with buttons to download it or copy it for pasting into a post. */
function ShareScore({ score }: { score: Score }) {
    const [card, setCard] = useState<{ blob: Blob; url: string } | null>(null);
    const [status, setStatus] = useState('');
    const canCopy = typeof ClipboardItem !== 'undefined' && navigator.clipboard?.write !== undefined;

    useEffect(() => {
        let url = '';
        drawScoreCard(score)
            .then((blob) => {
                url = URL.createObjectURL(blob);
                setCard({ blob, url });
            })
            .catch(() => setStatus('The score card could not be drawn.'));

        return () => URL.revokeObjectURL(url);
    }, [score]);

    const copy = () => {
        if (!card) {
            return;
        }
        navigator.clipboard
            .write([new ClipboardItem({ 'image/png': card.blob })])
            .then(() => setStatus('Copied. Paste it into your post.'))
            .catch(() => setStatus('Copying was blocked. Download it instead.'));
    };

    const buttonClass =
        'rounded-lg border border-slate-600 px-4 py-2 text-sm font-semibold text-slate-100 transition hover:border-[#00ADD8] disabled:opacity-50';

    return (
        <div className="flex w-full max-w-xs flex-col items-center gap-2">
            {card && (
                <img src={card.url} alt={`Score card: mass ${Math.round(score.mass)}`} className="w-full rounded-lg" />
            )}
            <div className="flex gap-2">
                <a
                    href={card?.url}
                    download="gopher-swarm-score.png"
                    aria-disabled={!card}
                    className={`${buttonClass} ${card ? '' : 'pointer-events-none opacity-50'}`}
                >
                    Download
                </a>
                {canCopy && (
                    <button type="button" onClick={copy} disabled={!card} className={buttonClass}>
                        Copy image
                    </button>
                )}
            </div>
            {status && (
                <p role="status" className="text-xs text-slate-400">
                    {status}
                </p>
            )}
        </div>
    );
}

function formatBytes(bytes: number): string {
    if (bytes < 1024 * 1024) {
        return `${(bytes / 1024).toFixed(1)} KB`;
    }
    return `${(bytes / 1024 / 1024).toFixed(1)} MB`;
}
