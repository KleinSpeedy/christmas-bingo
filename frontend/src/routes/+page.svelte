<svelte:head>
	<title>Christmas Bingo – Feiertage gemeinsam erleben</title>
</svelte:head>

<section class="relative isolate overflow-hidden">
	<div class="absolute inset-0 -z-10 bg-linear-to-br from-cream via-amber-50 to-red-100/70"></div>
	<div class="absolute -right-20 top-16 -z-10 size-72 rounded-full bg-green-900/10 blur-3xl"></div>
	<div class="mx-auto grid min-h-[calc(100vh-73px)] max-w-6xl items-center gap-12 px-5 py-16 md:grid-cols-[1.1fr_0.9fr] md:py-24">
		<div class="max-w-2xl">
			<p class="mb-5 inline-flex items-center gap-2 rounded-full border border-green-900/15 bg-white/70 px-4 py-2 text-sm font-semibold text-green-900">
				<span aria-hidden="true">✦</span>
				Ein bisschen mehr Weihnachtszauber
			</p>
			<h1 class="text-5xl font-black leading-[1.05] tracking-tight text-red-900 sm:text-6xl lg:text-7xl">
				Christmas<br />Bingo
			</h1>
			<p class="mt-6 max-w-xl text-lg leading-8 text-red-950/75">
				Teilt die schönsten Weihnachtsmomente, sammelt Bingo-Punkte und macht aus den Feiertagen
				ein gemeinsames Spiel.
			</p>
			<div class="mt-9 flex flex-col gap-3 sm:flex-row">
				<a
					href="/register"
					class="rounded-xl bg-green-900 px-6 py-3.5 text-center font-bold text-white shadow-lg shadow-green-950/15 transition hover:-translate-y-0.5 hover:bg-green-950 focus:outline-none focus:ring-4 focus:ring-green-800/25"
				>
					Kostenlos registrieren
				</a>
				<a
					href="/login"
					class="rounded-xl border border-red-900/20 bg-white/80 px-6 py-3.5 text-center font-bold text-red-900 transition hover:border-red-900/40 hover:bg-white focus:outline-none focus:ring-4 focus:ring-red-800/15"
				>
					Ich habe schon ein Konto
				</a>
			</div>
			<p class="mt-7 text-sm text-red-950/55">Einfach mit Username starten – keine E-Mail nötig.</p>
		</div>

		<div class="mx-auto w-full max-w-md">
			<div class="rounded-4xl border border-white/80 bg-white/75 p-5 shadow-2xl shadow-red-950/10 backdrop-blur sm:p-7">
				<div class="mb-5 flex items-center justify-between">
					<div>
						<p class="text-sm font-bold uppercase tracking-[0.18em] text-green-900">Festliche Runde</p>
						<p class="mt-1 text-sm text-red-950/55">Deine Bingo-Karte wartet</p>
					</div>
					<span class="text-3xl" aria-hidden="true">✨</span>
				</div>
				<div class="grid grid-cols-5 gap-2.5">
					{#each ['Plätzchen gebacken', 'Lichterkette an', 'Weihnachtsfilm', 'Kakao getrunken', 'Schnee gesehen', 'Geschenk verpackt', 'Kerze angezündet', 'Tannenduft', 'Lieblingslied', 'Familienfoto', 'Weihnachtsmarkt', 'Gemeinsam gelacht', 'FREI', 'Wunsch erfüllt', 'Kaminfeuer', 'Festessen', 'Stern entdeckt', 'Karte geschrieben', 'Besuch bekommen', 'Warmes Getränk', 'Baum geschmückt', 'Gute Tat', 'Spiel gespielt', 'Winterspaziergang', 'Frohe Weihnachten'] as square, index}
						<div
							class={`flex aspect-square items-center justify-center rounded-xl p-1 text-center text-[0.65rem] font-semibold leading-tight sm:text-xs ${index === 12 ? 'bg-amber-500 text-red-950' : index % 4 === 0 ? 'bg-green-900 text-white' : 'bg-cream text-red-900 ring-1 ring-red-900/10'}`}
						>
							{square}
						</div>
					{/each}
				</div>
				<div class="mt-5 flex items-center justify-between rounded-xl bg-cream px-4 py-3">
					<span class="text-sm font-semibold text-red-950/70">Gemeinsam spielen</span>
					<span class="flex -space-x-2" aria-label="Drei Mitspieler">
						<span class="grid size-8 place-items-center rounded-full border-2 border-cream bg-red-900 text-xs font-bold text-white">L</span>
						<span class="grid size-8 place-items-center rounded-full border-2 border-cream bg-green-900 text-xs font-bold text-white">M</span>
						<span class="grid size-8 place-items-center rounded-full border-2 border-cream bg-amber-500 text-xs font-bold text-red-950">J</span>
					</span>
				</div>
			</div>
			<p class="mt-4 text-center text-xs text-red-950/45">25 Felder. Viele Erinnerungen. Ein Bingo.</p>
		</div>
	</div>
</section>
