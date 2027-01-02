// The sentences of a schedule, as internal/when reads them. They are always in
// English: only what is shown is in the language of the person.
import { list, many, now, t } from './i18n/text';

export type Kind = 'day' | 'weekday' | 'week' | 'month' | 'often' | 'hand';
export type Times = {
	kind: Kind;
	/** 03:00 */
	at: string;
	/** Of the week, when it is only on some. */
	days: string[];
	/** Of the month. */
	day: number;
	/** 15 minutes, hour, 2 hours */
	often: string;
	/** Written by hand, for what the form does not have. */
	hand: string;
};

/** Each one in English: t() is for where it is shown. */
export const kinds: [Kind, string][] = [
	['day', 'Every day'],
	['weekday', 'From Monday to Friday'],
	['week', 'On some days of the week'],
	['month', 'Every month'],
	['often', 'Every few minutes or hours'],
	['hand', 'Written by hand']
];
export const days = [
	'monday',
	'tuesday',
	'wednesday',
	'thursday',
	'friday',
	'saturday',
	'sunday'
] as const;
/** What fits in an hour or in a day without a shorter wait at the end. */
export const waits = [
	...[5, 10, 15, 20, 30].map((n) => `${n} minutes`),
	'hour',
	...[2, 3, 4, 6, 8, 12].map((n) => `${n} hours`)
];

export const usual = (): Times => ({
	kind: 'day',
	at: '03:00',
	days: ['monday'],
	day: 1,
	often: '15 minutes',
	hand: ''
});

export function write(t: Times): string {
	switch (t.kind) {
		case 'day':
		case 'weekday':
			return `every ${t.kind} at ${t.at}`;
		case 'week':
			return `every ${days.filter((d) => t.days.includes(d)).join(', ')} at ${t.at}`;
		case 'month':
			return `every month on day ${t.day} at ${t.at}`;
		case 'often':
			return `every ${t.often}`;
	}
	return t.hand.trim();
}

/** Back to the form. What it does not have stays as it was written. */
export function read(text: string): Times {
	const t = usual();
	const often = /^every (?:(\d+) )?(minute|hour)s?$/.exec(text);
	if (often) {
		const n = Number(often[1] ?? 1);
		return { ...t, kind: 'often', often: n === 1 ? often[2] : `${n} ${often[2]}s` };
	}
	const timed = /^every (.+) at (\d{1,2}:\d\d)$/.exec(text);
	if (timed) {
		const at = timed[2].padStart(5, '0');
		const month = /^month on day (\d+)$/.exec(timed[1]);
		if (month) return { ...t, kind: 'month', day: Number(month[1]), at };
		if (timed[1] === 'day' || timed[1] === 'weekday') return { ...t, kind: timed[1], at };
		const some = timed[1].split(/, ?/);
		if (some.every((d) => (days as readonly string[]).includes(d)))
			return { ...t, kind: 'week', days: some, at };
	}
	return { ...t, kind: 'hand', hand: text };
}

/** Mon, or Monday, in the language of the person. */
export const dayName = (day: string, weekday: 'short' | 'long') =>
	new Intl.DateTimeFormat(now.locale(), { weekday, timeZone: 'UTC' })
		// The first of January of 2024 was a monday.
		.format(Date.UTC(2024, 0, 1 + days.indexOf(day as (typeof days)[number])))
		.replace('.', '');

/** Every 15 minutes, every hour: one of the waits, as it is shown. */
export function everyText(often: string) {
	const [, n = '1', unit] = /^(?:(\d+) )?(minute|hour)s?$/.exec(often) ?? [];
	if (n === '1') return unit === 'hour' ? t('Every hour') : t('Every minute');
	return t('Every {time}', {
		time: unit === 'hour' ? many(Number(n), 'hour') : many(Number(n), 'minute')
	});
}

/** A sentence as it is shown. One that the form does not have stays as it is. */
export function timesText(text: string): string {
	if (now.locale() === 'en') return text;
	const { kind, at, day, days: some, often } = read(text);
	switch (kind) {
		case 'day':
			return t('every day at {at}', { at });
		case 'weekday':
			return t('every weekday at {at}', { at });
		case 'week':
			return t('every {days} at {at}', { days: list(some.map((d) => dayName(d, 'long'))), at });
		case 'month':
			return t('every month on day {day} at {at}', { day, at });
		case 'often':
			return everyText(often);
	}
	return text;
}

/** The name that a schedule of this task could have. */
export function nameFor(task: string, taken: string[]): string {
	const name = task
		.toLowerCase()
		.replace(/[^a-z0-9_-]+/g, '-')
		.replace(/^[-_]+|-+$/g, '')
		.slice(0, 60);
	if (!name || !taken.includes(name)) return name;
	let n = 2;
	while (taken.includes(`${name}-${n}`)) n++;
	return `${name}-${n}`;
}

/** How far a clock is from UTC, like -03:00. */
export function zoneOf(d: Date): string {
	const min = -d.getTimezoneOffset();
	const two = (n: number) => String(Math.floor(n)).padStart(2, '0');
	return `${min < 0 ? '-' : '+'}${two(Math.abs(min) / 60)}:${two(Math.abs(min) % 60)}`;
}
