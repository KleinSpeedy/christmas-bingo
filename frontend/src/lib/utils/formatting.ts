export function avatarInitials(username: string): string {
	return username
		.trim()
		.split(/\s+/)
		.slice(0, 2)
		.map((part) => part[0] ?? '')
		.join('')
		.toUpperCase();
}

export function countdownParts(seconds: number): {
	days: number;
	hours: string;
	minutes: string;
	seconds: string;
} {
	const safeSeconds = Math.max(0, Math.floor(seconds));
	const part = (value: number) => String(value).padStart(2, '0');
	return {
		days: Math.floor(safeSeconds / 86400),
		hours: part(Math.floor(safeSeconds / 3600) % 24),
		minutes: part(Math.floor((safeSeconds % 3600) / 60)),
		seconds: part(safeSeconds % 60)
	};
}

export function secondsUntil(value: string, now = Date.now()): number {
	const start = new Date(value).getTime();
	return Number.isFinite(start) ? Math.max(0, Math.floor((start - now) / 1000)) : 0;
}
