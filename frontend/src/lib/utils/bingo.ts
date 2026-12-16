import type { PlayCard } from '../api/play';

export function winningIndexes(cards: PlayCard[]): number[] {
	const checked = new Set(cards.filter((card) => card.checked).map((card) => card.position));
	const winners = new Set<number>();
	const addCompleted = (indexes: number[]) => {
		if (indexes.every((index) => checked.has(index))) {
			indexes.forEach((index) => winners.add(index));
		}
	};

	for (let line = 0; line < 5; line++) {
		addCompleted(Array.from({ length: 5 }, (_, cell) => line * 5 + cell));
		addCompleted(Array.from({ length: 5 }, (_, cell) => cell * 5 + line));
	}
	addCompleted(Array.from({ length: 5 }, (_, cell) => cell * 6));
	addCompleted(Array.from({ length: 5 }, (_, cell) => cell * 4 + 4));

	return [...winners].sort((a, b) => a - b);
}
