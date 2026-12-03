import { Form, Link } from '@inertiajs/react';
import { useEffect, useRef, useState } from 'react';

import laravel from '../../images/laravel.svg';
import sky from '../../images/sky.webp';

interface Props {
    laravelVersion: string;
    signedInName: string;
}

const docs = 'https://laravel.com/go/docs';

export default function Welcome({ laravelVersion, signedInName }: Props) {
    return (
        <>
            <div className="relative flex min-h-screen flex-col items-center justify-center overflow-hidden bg-white text-[#706f6c]">
                <Terrain />

                <nav aria-label="Account" className="absolute top-6 right-6 flex items-center gap-3 text-sm">
                    {signedInName ? (
                        <>
                            <Link href="/hours" className="rounded-lg bg-white px-3 py-2 text-stone-900">
                                Work hours
                            </Link>
                            <Form action="/logout" method="post">
                                <button
                                    type="submit"
                                    className="rounded-lg bg-stone-900 px-4 py-2 font-medium text-white hover:bg-stone-700"
                                >
                                    Sign out
                                </button>
                            </Form>
                        </>
                    ) : (
                        <Link
                            href="/login"
                            className="rounded-lg bg-stone-900 px-4 py-2 font-medium text-white hover:bg-stone-700"
                        >
                            Sign in
                        </Link>
                    )}
                </nav>

                <footer className="absolute inset-x-0 bottom-6 flex items-center justify-center gap-4">
                    <img
                        src={laravel}
                        alt="Laravel"
                        title={`Laravel for Go v${laravelVersion}`}
                        className="h-6 w-auto opacity-65"
                    />
                    <a
                        href={docs}
                        target="_blank"
                        className="font-medium text-zinc-450 underline decoration-zinc-500/30 underline-offset-4 transition hover:decoration-zinc-500 text-[11px]"
                    >
                        Documentation
                    </a>
                </footer>
            </div>
        </>
    );
}

/** Draws the WebGPU terrain, keeping the sky image for browsers without WebGPU. */
function Terrain() {
    const canvas = useRef<HTMLCanvasElement>(null);
    const [rendering, setRendering] = useState(false);

    useEffect(() => {
        let stop: (() => void) | undefined;
        let cancelled = false;

        import('../welcome/terrain')
            .then(({ renderTerrain }) => renderTerrain(canvas.current!))
            .then((dispose) => {
                if (cancelled) return dispose();
                stop = dispose;
                setRendering(true);
            })
            .catch(() => undefined);

        return () => {
            cancelled = true;
            stop?.();
        };
    }, []);

    return (
        <>
            {!rendering && (
                <div
                    className="absolute inset-0 bg-cover bg-top bg-no-repeat opacity-20"
                    style={{ backgroundImage: `url(${sky})` }}
                />
            )}
            <canvas ref={canvas} aria-hidden className="pointer-events-none absolute inset-0 size-full" />
        </>
    );
}
