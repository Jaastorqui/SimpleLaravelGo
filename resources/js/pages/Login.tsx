import { Form, Head } from '@inertiajs/react';

const inputClass =
    'mt-2 w-full rounded-lg border border-stone-300 bg-white px-3 py-2.5 text-stone-950 outline-offset-2 focus-visible:outline-stone-700';

interface Props {
    prefillTestLogin: boolean;
}

export default function Login({ prefillTestLogin }: Props) {
    return (
        <main className="grid min-h-dvh place-items-center bg-stone-100 px-6 py-12 text-stone-950">
            <Head title="Sign in" />
            <section className="w-full max-w-sm rounded-2xl border border-stone-200 bg-white p-8 shadow-sm">
                <h1 className="font-serif text-4xl">Sign in</h1>
                <Form action="/login" method="post" resetOnError={['password']} className="mt-7 flex flex-col gap-5">
                    {({ errors, processing }) => (
                        <>
                            <div>
                                <label htmlFor="username" className="text-sm font-medium">
                                    Username
                                </label>
                                <input
                                    id="username"
                                    name="username"
                                    autoComplete="username"
                                    defaultValue={prefillTestLogin ? 'admin' : ''}
                                    required
                                    className={inputClass}
                                    aria-invalid={Boolean(errors.username)}
                                    aria-describedby={errors.username ? 'username-error' : undefined}
                                />
                                {errors.username && (
                                    <p id="username-error" role="alert" className="mt-2 text-sm text-red-700">
                                        {errors.username}
                                    </p>
                                )}
                            </div>
                            <div>
                                <label htmlFor="password" className="text-sm font-medium">
                                    Password
                                </label>
                                <input
                                    id="password"
                                    type="password"
                                    name="password"
                                    autoComplete="current-password"
                                    defaultValue={prefillTestLogin ? 'password' : ''}
                                    required
                                    className={inputClass}
                                    aria-invalid={Boolean(errors.password)}
                                    aria-describedby={errors.password ? 'password-error' : undefined}
                                />
                                {errors.password && (
                                    <p id="password-error" role="alert" className="mt-2 text-sm text-red-700">
                                        {errors.password}
                                    </p>
                                )}
                            </div>
                            <button
                                type="submit"
                                disabled={processing}
                                className="rounded-lg bg-stone-900 px-4 py-2.5 text-sm font-medium text-white hover:bg-stone-700 disabled:opacity-60"
                            >
                                {processing ? 'Signing in…' : 'Sign in'}
                            </button>
                        </>
                    )}
                </Form>
            </section>
        </main>
    );
}
