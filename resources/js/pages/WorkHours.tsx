import { Form, Head, Link, router, usePage } from '@inertiajs/react';
import { useState } from 'react';

interface Entry {
    startMinute: number;
    endMinute: number;
    breakMinutes: number;
    sickMinutes: number;
}

interface Totals {
    worked: number;
    sick: number;
    balance: number;
}

interface Day {
    day: string;
    weekend: boolean;
    holiday: string;
    entry: Entry | null;
    totals: Totals;
}

interface Props {
    today: string;
    selected: string;
    previous: string;
    next: string;
    weekNumber: number;
    year: number;
    days: Day[];
    weekTotals: Totals;
    yearTotals: Totals;
    weekReady: boolean;
    yearReady: boolean;
    dailyTarget: number;
}

const inputClass =
    'w-full min-w-0 rounded-lg border border-stone-300 bg-white px-3 py-2.5 text-stone-950 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-emerald-800';
const secondaryButton =
    'inline-flex items-center justify-center rounded-lg border border-stone-300 bg-white px-3 py-2 text-sm font-medium text-stone-800 hover:bg-stone-100';
const dayFormatter = new Intl.DateTimeFormat('en-GB', {
    weekday: 'long',
    day: 'numeric',
    month: 'short',
    timeZone: 'UTC',
});

function hoursURL(day: string) {
    return `/hours?day=${encodeURIComponent(day)}`;
}

function clockTime(minutes: number) {
    return `${String(Math.floor(minutes / 60)).padStart(2, '0')}:${String(minutes % 60).padStart(2, '0')}`;
}

function duration(minutes: number) {
    const absolute = Math.abs(minutes);
    return `${Math.floor(absolute / 60)}h ${String(absolute % 60).padStart(2, '0')}m`;
}

function Balance({ minutes }: { minutes: number }) {
    const sign = minutes < 0 ? '−' : minutes > 0 ? '+' : '';
    const color = minutes < 0 ? 'bg-rose-100 text-rose-900' : 'bg-emerald-50 text-emerald-900';
    return (
        <span className={`inline-flex rounded-md px-2 py-1 font-medium tabular-nums ${color}`}>
            {sign}
            {duration(minutes)}
        </span>
    );
}

function TotalCard({ label, totals, ready }: { label: string; totals: Totals; ready: boolean }) {
    return (
        <article className="rounded-xl border border-stone-200 bg-white p-5 sm:p-6">
            <h2 className="text-sm font-medium text-stone-600">{label}</h2>
            <p className="mt-2 text-3xl font-semibold tracking-tight tabular-nums">{duration(totals.worked)}</p>
            <div className="mt-3 flex flex-wrap items-center gap-2 text-sm text-stone-600">
                <span>Balance</span>
                {ready ? <Balance minutes={totals.balance} /> : <span>Pending holiday data</span>}
            </div>
            <p className="mt-2 text-sm text-stone-600">Sick leave {duration(totals.sick)}</p>
        </article>
    );
}

export default function WorkHours(props: Props) {
    return <HoursPanel key={props.selected} {...props} />;
}

type SickLeave = 'none' | 'partial' | 'full';

function HoursPanel(props: Props) {
    const {
        today,
        selected,
        previous,
        next,
        weekNumber,
        year,
        days,
        weekTotals,
        yearTotals,
        weekReady,
        yearReady,
        dailyTarget,
    } = props;
    const selectedDay = days.find((day) => day.day === selected);
    const entry = selectedDay?.entry;
    const hasShift = entry && entry.startMinute !== entry.endMinute;
    const canLogSick = selectedDay && !selectedDay.weekend && !selectedDay.holiday;
    const [sickLeave, setSickLeave] = useState<SickLeave>(
        entry?.sickMinutes === dailyTarget ? 'full' : entry?.sickMinutes ? 'partial' : 'none',
    );
    const leave = canLogSick ? sickLeave : 'none';
    const saved = usePage().flash.saved;

    return (
        <main className="min-h-dvh bg-stone-100 text-stone-950">
            <Head title="Work hours" />
            <div className="mx-auto flex max-w-6xl flex-col gap-6 px-4 py-7 sm:px-8 sm:py-10">
                <header className="flex items-center justify-between gap-4">
                    <h1 className="font-serif text-4xl tracking-tight sm:text-5xl">Work hours</h1>
                    <Form action="/logout" method="post">
                        <button type="submit" className={secondaryButton}>
                            Sign out
                        </button>
                    </Form>
                </header>

                <section aria-label="Hours totals" className="grid gap-3 sm:grid-cols-2">
                    <TotalCard label={`Week ${weekNumber} · Hours worked`} totals={weekTotals} ready={weekReady} />
                    <TotalCard label={`${year} · Hours worked`} totals={yearTotals} ready={yearReady} />
                </section>
                {(!weekReady || !yearReady) && (
                    <p role="status" className="rounded-lg bg-amber-50 p-3 text-sm text-amber-950">
                        Norwegian holiday data is pending.{' '}
                        <Link href={hoursURL(selected)} className="font-medium underline">
                            Refresh totals
                        </Link>
                    </p>
                )}

                <section className="rounded-xl border border-stone-200 bg-white p-5 sm:p-6">
                    <div className="mb-4 flex flex-wrap items-center justify-between gap-2">
                        <h2 className="text-lg font-semibold">{entry ? 'Edit hours' : 'Log hours'}</h2>
                        {typeof saved === 'string' && (
                            <p role="status" className="text-sm font-medium text-emerald-800">
                                {saved}
                            </p>
                        )}
                    </div>
                    <Form
                        key={`${selected}:${entry?.startMinute}:${entry?.endMinute}:${entry?.breakMinutes}`}
                        action="/hours"
                        method="post"
                    >
                        {({ errors, processing }) => (
                            <>
                                <input type="hidden" name="day" value={selected} />
                                {selectedDay?.holiday && (
                                    <p className="mb-3 text-sm font-medium text-rose-800">{selectedDay.holiday}</p>
                                )}
                                {canLogSick && (
                                    <div className="mb-4 grid gap-3 sm:grid-cols-2">
                                        <label className="grid gap-1.5 text-sm font-medium">
                                            Sick leave
                                            <select
                                                className={inputClass}
                                                value={leave}
                                                onChange={(event) =>
                                                    setSickLeave(event.currentTarget.value as SickLeave)
                                                }
                                            >
                                                <option value="none">None</option>
                                                <option value="full">Full day</option>
                                                <option value="partial">Partial day</option>
                                            </select>
                                        </label>
                                        {leave === 'partial' && (
                                            <label className="grid gap-1.5 text-sm font-medium">
                                                Sick leave (min)
                                                <input
                                                    type="number"
                                                    name="sickMinutes"
                                                    className={inputClass}
                                                    min={1}
                                                    max={dailyTarget - 1}
                                                    defaultValue={
                                                        entry?.sickMinutes && entry.sickMinutes < dailyTarget
                                                            ? entry.sickMinutes
                                                            : undefined
                                                    }
                                                    required
                                                />
                                            </label>
                                        )}
                                    </div>
                                )}
                                {leave === 'full' && <input type="hidden" name="sickMinutes" value={dailyTarget} />}
                                {leave === 'partial' && (
                                    <p className="mb-3 text-sm text-stone-600">
                                        Leave both shift times blank if you did not work.
                                    </p>
                                )}
                                <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-[1.4fr_1fr_1fr_1fr_auto]">
                                    <label className="grid gap-1.5 text-sm font-medium">
                                        Date
                                        <input
                                            type="date"
                                            className={inputClass}
                                            defaultValue={selected}
                                            onChange={(event) => {
                                                if (event.currentTarget.validity.valid && event.currentTarget.value) {
                                                    router.get(
                                                        hoursURL(event.currentTarget.value),
                                                        {},
                                                        { preserveScroll: true },
                                                    );
                                                }
                                            }}
                                        />
                                    </label>
                                    <fieldset
                                        disabled={leave === 'full'}
                                        className={leave === 'full' ? 'hidden' : 'contents'}
                                    >
                                        <label className="grid gap-1.5 text-sm font-medium">
                                            Start time
                                            <input
                                                type="time"
                                                name="start"
                                                className={inputClass}
                                                defaultValue={
                                                    hasShift ? clockTime(entry.startMinute) : entry ? '' : '08:00'
                                                }
                                                required={leave === 'none'}
                                            />
                                        </label>
                                        <label className="grid gap-1.5 text-sm font-medium">
                                            End time
                                            <input
                                                type="time"
                                                name="end"
                                                className={inputClass}
                                                defaultValue={
                                                    hasShift ? clockTime(entry.endMinute) : entry ? '' : '16:00'
                                                }
                                                required={leave === 'none'}
                                            />
                                        </label>
                                        <label className="grid gap-1.5 text-sm font-medium">
                                            Break (min)
                                            <input
                                                type="number"
                                                name="breakMinutes"
                                                className={inputClass}
                                                min={0}
                                                max={1439}
                                                defaultValue={entry?.breakMinutes ?? 30}
                                                required
                                            />
                                        </label>
                                    </fieldset>
                                    <button
                                        type="submit"
                                        disabled={processing}
                                        className="self-end rounded-lg bg-emerald-900 px-5 py-2.5 text-sm font-semibold text-white hover:bg-emerald-800 disabled:opacity-60"
                                    >
                                        {processing ? 'Saving…' : 'Save hours'}
                                    </button>
                                </div>
                                {Object.values(errors).length > 0 && (
                                    <ul role="alert" className="mt-3 space-y-1 text-sm text-rose-800">
                                        {Object.entries(errors).map(([field, error]) => (
                                            <li key={field}>{error}</li>
                                        ))}
                                    </ul>
                                )}
                            </>
                        )}
                    </Form>
                </section>

                <section className="overflow-hidden rounded-xl border border-stone-200 bg-white">
                    <div className="flex flex-wrap items-center justify-between gap-3 p-5 sm:px-6">
                        <div>
                            <h2 className="text-lg font-semibold">Week {weekNumber}</h2>
                            <p className="mt-0.5 text-sm text-stone-600">
                                Regular workday target {duration(dailyTarget)}
                            </p>
                        </div>
                        <nav aria-label="Choose week" className="flex flex-wrap gap-2">
                            <Link href={hoursURL(previous)} className={secondaryButton}>
                                Previous week
                            </Link>
                            <Link href={hoursURL(today)} className={secondaryButton}>
                                Today
                            </Link>
                            <Link href={hoursURL(next)} className={secondaryButton}>
                                Next week
                            </Link>
                        </nav>
                    </div>
                    <div className="overflow-x-auto">
                        <table className="w-full min-w-174 border-collapse text-left text-sm tabular-nums">
                            <thead className="border-y border-stone-200 bg-stone-100 text-stone-700">
                                <tr>
                                    <th scope="col" className="py-3 pr-3 pl-5 sm:pl-6">
                                        Day
                                    </th>
                                    <th scope="col" className="px-3 py-3">
                                        Start
                                    </th>
                                    <th scope="col" className="px-3 py-3">
                                        End
                                    </th>
                                    <th scope="col" className="px-3 py-3">
                                        Break
                                    </th>
                                    <th scope="col" className="px-3 py-3">
                                        Worked
                                    </th>
                                    <th scope="col" className="px-3 py-3">
                                        Sick leave
                                    </th>
                                    <th scope="col" className="px-3 py-3">
                                        Balance
                                    </th>
                                    <th scope="col" className="px-3 py-3">
                                        <span className="sr-only">Actions</span>
                                    </th>
                                </tr>
                            </thead>
                            <tbody className="divide-y divide-stone-200">
                                {days.map(({ day, weekend, holiday, entry, totals }) => (
                                    <tr key={day} className={holiday ? 'bg-rose-50' : weekend ? 'bg-stone-100' : ''}>
                                        <th
                                            scope="row"
                                            className="py-3 pr-3 pl-5 font-medium whitespace-nowrap sm:pl-6"
                                        >
                                            <time dateTime={day}>
                                                {dayFormatter.format(new Date(`${day}T00:00:00Z`))}
                                            </time>
                                            {day === today && (
                                                <span className="ml-2 text-xs font-semibold text-emerald-800">
                                                    Today
                                                </span>
                                            )}
                                            {holiday && (
                                                <span className="mt-0.5 block text-xs font-medium text-rose-800">
                                                    {holiday}
                                                </span>
                                            )}
                                        </th>
                                        <td className="px-3 py-3">
                                            {entry && totals.worked ? clockTime(entry.startMinute) : '—'}
                                        </td>
                                        <td className="px-3 py-3">
                                            {entry && totals.worked ? clockTime(entry.endMinute) : '—'}
                                        </td>
                                        <td className="px-3 py-3">
                                            {entry && totals.worked ? `${entry.breakMinutes} min` : '—'}
                                        </td>
                                        <td className="px-3 py-3">{entry ? duration(totals.worked) : '—'}</td>
                                        <td className="px-3 py-3 whitespace-nowrap">
                                            {totals.sick === dailyTarget
                                                ? 'Full day'
                                                : totals.sick
                                                  ? duration(totals.sick)
                                                  : '—'}
                                        </td>
                                        <td className="px-3 py-3 whitespace-nowrap">
                                            {weekReady && (entry || holiday) ? (
                                                <Balance minutes={totals.balance} />
                                            ) : (
                                                '—'
                                            )}
                                        </td>
                                        <td className="py-3 pr-5 pl-3 text-right sm:pr-6">
                                            <Link
                                                href={hoursURL(day)}
                                                aria-label={`${entry ? 'Edit' : 'Log'} hours for ${day}`}
                                                className="font-medium text-emerald-900 underline-offset-4 hover:underline"
                                            >
                                                {entry ? 'Edit' : 'Log'}
                                            </Link>
                                        </td>
                                    </tr>
                                ))}
                            </tbody>
                        </table>
                    </div>
                </section>
            </div>
        </main>
    );
}
