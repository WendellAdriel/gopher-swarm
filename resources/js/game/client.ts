import { decodeFrame, type Frame, type ServerMessage } from './protocol';

export interface GameClient {
    steer(angle: number, throttle: number): void;
    respawn(): void;
    swarm(): void;
    close(): void;
}

interface Handlers {
    onFrame(frame: Frame): void;
    onMessage(message: ServerMessage): void;
    onClose(reason: string): void;
}

/**
 * Opens the game socket, joins as `name`, and streams frames and messages to
 * the handlers. Steering is sent at most once per server tick.
 */
export function connect(path: string, name: string, tickRate: number, handlers: Handlers): GameClient {
    const steerEvery = 1000 / tickRate;
    const scheme = location.protocol === 'https:' ? 'wss' : 'ws';
    const socket = new WebSocket(`${scheme}://${location.host}${path}`);
    socket.binaryType = 'arraybuffer';

    let pending: { angle: number; throttle: number } | null = null;
    let steeredAt = 0;

    const send = (message: object) => {
        if (socket.readyState === WebSocket.OPEN) {
            socket.send(JSON.stringify(message));
        }
    };

    const flushSteering = () => {
        if (pending === null || performance.now() - steeredAt < steerEvery) {
            return;
        }
        send({ type: 'steer', ...pending });
        pending = null;
        steeredAt = performance.now();
    };
    const steering = setInterval(flushSteering, steerEvery);

    socket.onopen = () => send({ type: 'join', name });
    socket.onmessage = (event: MessageEvent<ArrayBuffer | string>) => {
        if (typeof event.data === 'string') {
            handlers.onMessage(JSON.parse(event.data) as ServerMessage);
            return;
        }

        const frame = decodeFrame(event.data);
        if (frame !== null) {
            handlers.onFrame(frame);
        }
    };
    socket.onclose = (event) => {
        clearInterval(steering);
        handlers.onClose(event.reason || 'Disconnected from the arena.');
    };

    return {
        steer(angle, throttle) {
            pending = { angle, throttle };
            flushSteering();
        },
        respawn: () => send({ type: 'respawn' }),
        swarm: () => send({ type: 'swarm' }),
        close() {
            clearInterval(steering);
            socket.close();
        },
    };
}
