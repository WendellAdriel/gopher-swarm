export interface Gopher {
    id: number;
    x: number;
    y: number;
    r: number;
    hue: number;
    human: boolean;
    self: boolean;
    name: string;
}

export interface Pellet {
    x: number;
    y: number;
    hue: number;
}

export interface Frame {
    tick: number;
    self: number;
    cameraX: number;
    cameraY: number;
    selfRadius: number;
    gophers: Gopher[];
    pellets: Pellet[];
    receivedAt: number;
}

export interface Leader {
    name: string;
    mass: number;
    bot: boolean;
}

export interface Stats {
    players: number;
    bots: number;
    goroutines: number;
    heapBytes: number;
    rssBytes: number;
    cpuPercent: number;
    cpus: number;
    stepMicros: number;
    tickRate: number;
    bytesPerSecond: number;
    framesPerSecond: number;
    uptimeSeconds: number;
    goVersion: string;
    leaderboard: Leader[];
}

export type ServerMessage =
    | { type: 'welcome'; id: number; name: string; world: number; tickRate: number }
    | ({ type: 'stats' } & Stats)
    | { type: 'eaten'; by: string }
    | { type: 'swarm'; released: number };

const frameState = 1;
const flagHuman = 1;
const flagSelf = 2;
const fixedPointScale = 16;
const names = new TextDecoder();

/** Decodes a binary state frame; the layout is documented in arena/frame.go. */
export function decodeFrame(buffer: ArrayBuffer): Frame | null {
    const view = new DataView(buffer);
    let offset = 0;

    const u8 = () => view.getUint8(offset++);
    const u16 = () => {
        const value = view.getUint16(offset, true);
        offset += 2;
        return value;
    };
    const u32 = () => {
        const value = view.getUint32(offset, true);
        offset += 4;
        return value;
    };
    const position = () => u16() / fixedPointScale;

    if (u8() !== frameState) {
        return null;
    }

    const tick = u32();
    const self = u32();
    const cameraX = position();
    const cameraY = position();
    const selfRadius = position();
    const gopherCount = u16();
    const pelletCount = u16();

    const gophers: Gopher[] = [];
    for (let i = 0; i < gopherCount; i++) {
        const id = u32();
        const x = position();
        const y = position();
        const r = position();
        const hue = u8();
        const flags = u8();
        const human = (flags & flagHuman) !== 0;
        let name = '';
        if (human) {
            const length = u8();
            name = names.decode(new Uint8Array(buffer, offset, length));
            offset += length;
        }
        gophers.push({ id, x, y, r, hue, human, self: (flags & flagSelf) !== 0, name });
    }

    const pellets: Pellet[] = [];
    for (let i = 0; i < pelletCount; i++) {
        pellets.push({ x: position(), y: position(), hue: u8() });
    }

    return { tick, self, cameraX, cameraY, selfRadius, gophers, pellets, receivedAt: performance.now() };
}
