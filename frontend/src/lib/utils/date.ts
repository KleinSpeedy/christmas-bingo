export function formatDateTime(value: string): string {
	return new Intl.DateTimeFormat('de-DE', {
		dateStyle: 'medium',
		timeStyle: 'short'
	}).format(new Date(value));
}
