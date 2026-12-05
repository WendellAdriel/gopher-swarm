import { useEffect, useState } from 'react';

interface Props {
    socketPath: string;
}

type SocketStatus = 'connecting' | 'open' | 'closed';

export default function Game({ socketPath }: Props) {
    const [status, setStatus] = useState<SocketStatus>('connecting');

    useEffect(() => {
        const scheme = location.protocol === 'https:' ? 'wss' : 'ws';
        const socket = new WebSocket(`${scheme}://${location.host}${socketPath}`);

        socket.onopen = () => socket.send('ping');
        socket.onmessage = (event) => {
            if (event.data === 'ping') {
                setStatus('open');
            }
        };
        socket.onclose = () => setStatus('closed');

        return () => socket.close();
    }, [socketPath]);

    return (
        <main className="flex min-h-screen items-center justify-center bg-slate-950 text-slate-200">
            <p className="font-mono text-sm">
                Gopher Swarm · socket <span data-socket-status>{status}</span>
            </p>
        </main>
    );
}
