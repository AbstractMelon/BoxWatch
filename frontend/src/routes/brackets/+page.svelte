<script lang="ts">
	import { page } from '$app/stores';
	import { onMount } from 'svelte';
	import {
		api,
		type Event as EventType,
		type WeightClass,
		type Bracket,
		type BracketEntryWithBot,
		type MatchWithDetails,
		type BotWithDetails,
		createWebSocket,
		type WSMessage,
		getBracketTypeLabel
	} from '$lib/api';
	import {
		GitBranch,
		Plus,
		Trash2,
		Play,
		Trophy,
		Shuffle,
		ChevronRight,
		Settings,
		UserPlus,
		X
	} from 'lucide-svelte';

	let events = $state<EventType[]>([]);
	let selectedEventId = $state('');
	let weightClasses = $state<WeightClass[]>([]);
	let selectedClassId = $state('');
	let brackets = $state<Bracket[]>([]);
	let selectedBracket = $state<Bracket | null>(null);
	let bracketEntries = $state<BracketEntryWithBot[]>([]);
	let matches = $state<MatchWithDetails[]>([]);
	let availableBots = $state<BotWithDetails[]>([]);
	let loading = $state(true);

	// Create bracket modal
	let showCreateModal = $state(false);
	let newBracketName = $state('');
	let newBracketType = $state<'single_elimination' | 'double_elimination' | 'round_robin'>('single_elimination');
	let seedingMethod = $state<'random' | 'by_record' | 'manual'>('random');

	onMount(() => {
		const urlEventId = $page.url.searchParams.get('event');
		const urlClassId = $page.url.searchParams.get('class');

		(async () => {
			try {
				events = await api.getEvents();
				if (urlEventId) {
					selectedEventId = urlEventId;
				} else if (events.length > 0) {
					const activeEvent = events.find((e) => e.status === 'active');
					selectedEventId = activeEvent?.id || events[0].id;
				}

				if (selectedEventId) {
					await loadWeightClasses();
					if (urlClassId) {
						selectedClassId = urlClassId;
					}
					await loadBrackets();
				}
			} catch (err) {
				console.error('Failed to load:', err);
			} finally {
				loading = false;
			}
		})();

		const ws = createWebSocket((msg: WSMessage) => {
			if (msg.type === 'bracket_update' || msg.type === 'match_update') {
				loadBrackets();
			}
		});

		return () => ws.close();
	});

	async function loadWeightClasses() {
		if (!selectedEventId) return;
		weightClasses = await api.getWeightClasses(selectedEventId);
	}

	async function loadBrackets() {
		if (!selectedEventId) return;
		try {
			brackets = await api.getBrackets({
				eventId: selectedEventId,
				weightClassId: selectedClassId || undefined
			});
			if (brackets.length > 0 && !selectedBracket) {
				await selectBracket(brackets[0]);
			}
		} catch (err) {
			console.error('Failed to load brackets:', err);
		}
	}

	async function loadAvailableBots() {
		if (!selectedBracket) return;
		try {
			availableBots = await api.getBots({ weightClassId: selectedBracket.weight_class_id });
		} catch (err) {
			console.error('Failed to load bots:', err);
		}
	}

	async function selectBracket(bracket: Bracket) {
		selectedBracket = bracket;
		try {
			const [entriesData, matchesData] = await Promise.all([
				api.getBracketEntries(bracket.id),
				api.getMatches({ bracketId: bracket.id })
			]);
			bracketEntries = entriesData;
			matches = matchesData;
			await loadAvailableBots();
		} catch (err) {
			console.error('Failed to load bracket details:', err);
		}
	}

	async function addBotToEntry(botId: string) {
		if (!selectedBracket) return;
		try {
			const entry = await api.addBracketEntry(selectedBracket.id, {
				bot_id: botId,
				seed: bracketEntries.length + 1
			}) as BracketEntryWithBot;
			bracketEntries = [...bracketEntries, entry];
		} catch (err) {
			console.error('Failed to add bot to bracket:', err);
		}
	}

	async function removeEntry(entryId: string) {
		if (!selectedBracket) return;
		try {
			await api.removeBracketEntry(selectedBracket.id, entryId);
			bracketEntries = bracketEntries.filter((e) => e.id !== entryId);
		} catch (err) {
			console.error('Failed to remove entry:', err);
		}
	}

	// Get bots not yet in bracket
	const botsNotInBracket = $derived(
		availableBots.filter((bot) => !bracketEntries.some((e) => e.bot_id === bot.id))
	);

	async function handleEventChange() {
		loading = true;
		selectedClassId = '';
		selectedBracket = null;
		brackets = [];
		bracketEntries = [];
		matches = [];
		availableBots = [];
		await loadWeightClasses();
		await loadBrackets();
		loading = false;
	}

	async function handleClassChange() {
		selectedBracket = null;
		bracketEntries = [];
		matches = [];
		availableBots = [];
		await loadBrackets();
	}

	async function createBracket() {
		if (!selectedEventId || !selectedClassId || !newBracketName.trim()) return;

		try {
			const bracket = await api.createBracket({
				event_id: selectedEventId,
				weight_class_id: selectedClassId,
				name: newBracketName.trim(),
				type: newBracketType
			});
			brackets = [...brackets, bracket];
			await selectBracket(bracket);
			showCreateModal = false;
			newBracketName = '';
		} catch (err) {
			console.error('Failed to create bracket:', err);
		}
	}

	async function generateBracket() {
		if (!selectedBracket) return;
		try {
			await api.generateBracketMatches(selectedBracket.id);
			await selectBracket(selectedBracket);
		} catch (err) {
			console.error('Failed to generate bracket:', err);
		}
	}

	async function deleteBracket(bracket: Bracket) {
		if (!confirm(`Delete bracket "${bracket.name}"?`)) return;
		try {
			await api.deleteBracket(bracket.id);
			brackets = brackets.filter((b) => b.id !== bracket.id);
			if (selectedBracket?.id === bracket.id) {
				selectedBracket = null;
				bracketEntries = [];
				matches = [];
			}
		} catch (err) {
			console.error('Failed to delete bracket:', err);
		}
	}

	// Winners bracket matches (not in loss bracket)
	const winnerMatches = $derived(matches.filter((m) => !m.is_loss_bracket));
	const loserMatches = $derived(matches.filter((m) => m.is_loss_bracket));

	// Get unique rounds from matches
	const winnersRounds = $derived([...new Set(winnerMatches.map(m => m.round))].sort((a, b) => a - b));
	const losersRounds = $derived([...new Set(loserMatches.map(m => m.round))].sort((a, b) => a - b));

	// Find the match that feeds into a given match slot (winner advances)
	function getFeederMatch(matchId: string, slot: number): MatchWithDetails | null {
		// Find a match whose next_match_id points to this match and next_match_slot matches
		return matches.find(m => m.next_match_id === matchId && m.next_match_slot === slot) || null;
	}

	// Find loser feeders (for losers bracket - comes from winners bracket losses)
	function getLoserFeeders(matchId: string): MatchWithDetails[] {
		// Find matches in winners bracket whose loss_next_match_id points to this match
		return winnerMatches.filter(m => m.loss_next_match_id === matchId);
	}

	// Get display name for a slot (bot name or "Winner/Loser of M#")
	function getSlotDisplayName(match: MatchWithDetails, slot: 1 | 2, isLossBracket = false): string {
		const botName = slot === 1 ? match.bot1_name : match.bot2_name;
		if (botName) return botName;

		// Try to find the feeder match (winner advances here)
		const feederMatch = getFeederMatch(match.id, slot);
		if (feederMatch) {
			return `Winner of M${feederMatch.match_number}`;
		}

		// For losers bracket, check if this slot comes from a winners bracket loser
		if (isLossBracket) {
			const loserFeeders = getLoserFeeders(match.id);
			if (loserFeeders.length === 1) {
				// Single loser feeds in - could be either slot
				return `Loser of M${loserFeeders[0].match_number}`;
			} else if (loserFeeders.length >= 2) {
				// Multiple losers feed in - match them to slots
				const idx = slot - 1;
				if (loserFeeders[idx]) {
					return `Loser of M${loserFeeders[idx].match_number}`;
				}
			}
		}

		return 'TBD';
	}

	function getMatchesByRound(round: number, isLossBracket = false): MatchWithDetails[] {
		const filtered = isLossBracket ? loserMatches : winnerMatches;
		// Use a Set to ensure uniqueness by match ID
		const seen = new Set<string>();
		return filtered
			.filter((m) => {
				if (m.round !== round) return false;
				if (seen.has(m.id)) return false;
				seen.add(m.id);
				return true;
			})
			.sort((a, b) => a.match_number - b.match_number);
	}

	function getMaxRound(isLossBracket = false) {
		const filtered = isLossBracket ? loserMatches : winnerMatches;
		if (filtered.length === 0) return 0;
		return Math.max(...filtered.map((m) => m.round));
	}

	function getRoundName(round: number, maxRound: number, isLossBracket = false) {
		if (isLossBracket) {
			const diff = maxRound - round;
			if (diff === 0) return 'Losers Final';
			return `Losers Round ${round}`;
		}
		const diff = maxRound - round;
		if (diff === 0) return 'Finals';
		if (diff === 1) return 'Semifinals';
		if (diff === 2) return 'Quarterfinals';
		return `Round ${round}`;
	}

	// Calculate match height and spacing for proper alignment
	const MATCH_HEIGHT = 80;
	const MATCH_GAP = 16;

	function getFirstRoundMatchCount(isLossBracket = false) {
		const rounds = isLossBracket ? losersRounds : winnersRounds;
		if (rounds.length === 0) return 0;
		return getMatchesByRound(rounds[0], isLossBracket).length;
	}

	function getMatchTopOffset(matchIndex: number, round: number, isLossBracket = false) {
		const rounds = isLossBracket ? losersRounds : winnersRounds;
		const firstRound = rounds[0] || 1;
		const roundOffset = round - firstRound;
		const firstRoundCount = getFirstRoundMatchCount(isLossBracket);
		const baseHeight = MATCH_HEIGHT + MATCH_GAP;
		const totalHeight = firstRoundCount * baseHeight;
		
		// Calculate how many matches in this round
		const currentRoundMatches = getMatchesByRound(round, isLossBracket);
		const matchesInRound = currentRoundMatches.length;
		
		if (matchesInRound === 1) {
			// Single match - center it in the total height
			return (totalHeight - MATCH_HEIGHT) / 2;
		}
		
		// Each successive round has half the matches, so spacing doubles
		const multiplier = Math.pow(2, roundOffset);
		// Center the match in its "slot"
		const slotHeight = baseHeight * multiplier;
		const offset = matchIndex * slotHeight + (slotHeight - MATCH_HEIGHT) / 2;
		return offset;
	}

	function getTotalBracketHeight(isLossBracket = false) {
		const firstRoundCount = getFirstRoundMatchCount(isLossBracket);
		return Math.max(firstRoundCount * (MATCH_HEIGHT + MATCH_GAP), MATCH_HEIGHT + MATCH_GAP);
	}
</script>

<div class="p-6">
	<div class="header mb-6">
		<h1 class="header-title">Brackets</h1>
		<div class="flex items-center gap-3">
			<select class="form-select" bind:value={selectedEventId} onchange={handleEventChange}>
				<option value="">Select Event</option>
				{#each events as event}
					<option value={event.id}>{event.name}</option>
				{/each}
			</select>
			<select class="form-select" bind:value={selectedClassId} onchange={handleClassChange}>
				<option value="">All Weight Classes</option>
				{#each weightClasses as wc}
					<option value={wc.id}>{wc.name}</option>
				{/each}
			</select>
		</div>
	</div>

	{#if loading}
		<div class="flex items-center justify-center py-12">
			<div class="spinner"></div>
		</div>
	{:else}
		<div class="grid gap-6 lg:grid-cols-4">
			<!-- Brackets List -->
			<div class="card lg:col-span-1">
				<div class="card-header">
					<h2 class="font-semibold">Brackets</h2>
					{#if selectedClassId}
						<button class="btn btn-sm btn-primary" onclick={() => (showCreateModal = true)}>
							<Plus size={16} />
						</button>
					{/if}
				</div>
				<div class="card-body p-0">
					{#if brackets.length === 0}
						<div class="p-4 text-center text-gray-400">
							{#if selectedClassId}
								<p class="mb-3">No brackets yet</p>
								<button class="btn btn-primary btn-sm" onclick={() => (showCreateModal = true)}>
									<Plus size={16} />
									Create Bracket
								</button>
							{:else}
								<p>Select a weight class</p>
							{/if}
						</div>
					{:else}
						<div class="divide-y divide-gray-700">
							{#each brackets as bracket}
								<div
									role="button"
									tabindex="0"
									class="w-full p-3 text-left transition-colors hover:bg-gray-800 cursor-pointer {selectedBracket?.id === bracket.id ? 'bg-gray-800' : ''}"
									onclick={() => selectBracket(bracket)}
									onkeydown={(e) => e.key === 'Enter' && selectBracket(bracket)}
								>
									<div class="flex items-center justify-between">
										<div>
											<div class="font-medium">{bracket.name}</div>
											<div class="text-sm text-gray-400">
												{getBracketTypeLabel(bracket.type)}
											</div>
										</div>
										<div class="flex items-center gap-2">
											<span
												class="badge {bracket.status === 'draft' ? 'badge-gray' : ''} {bracket.status === 'active' ? 'badge-info' : ''} {bracket.status === 'completed' ? 'badge-success' : ''}"
											>
												{bracket.status}
											</span>
											<button
												class="text-gray-400 hover:text-red-400"
												onclick={(e) => {
													e.stopPropagation();
													deleteBracket(bracket);
												}}
											>
												<Trash2 size={16} />
											</button>
										</div>
									</div>
								</div>
							{/each}
						</div>
					{/if}
				</div>
			</div>

			<!-- Bracket View -->
			<div class="lg:col-span-3">
				{#if selectedBracket}
					<div class="card mb-4">
						<div class="card-header">
							<div>
								<h2 class="text-lg font-semibold">{selectedBracket.name}</h2>
								<p class="text-sm text-gray-400">{getBracketTypeLabel(selectedBracket.type)}</p>
							</div>
							<div class="flex gap-2">
								{#if bracketEntries.length >= 2}
									<select class="form-select" bind:value={seedingMethod}>
										<option value="random">Random Seeding</option>
										<option value="by_record">Seed by Record</option>
										<option value="manual">Manual Seeding</option>
									</select>
									<button class="btn btn-primary" onclick={generateBracket}>
										<Shuffle size={18} />
										Generate
									</button>
								{/if}
							</div>
						</div>
					</div>

					<!-- Bracket Entries Management -->
					{#if matches.length === 0}
						<div class="grid gap-4 mb-4 lg:grid-cols-2">
							<!-- Current Entries -->
							<div class="card">
								<div class="card-header">
									<h3 class="font-semibold">Bots in Bracket ({bracketEntries.length})</h3>
								</div>
								<div class="card-body p-0">
									{#if bracketEntries.length === 0}
										<div class="p-4 text-center text-gray-400">
											Add bots to this bracket
										</div>
									{:else}
										<div class="divide-y divide-gray-700">
											{#each bracketEntries as entry, i}
												<div class="flex items-center justify-between p-3">
													<div class="flex items-center gap-3">
														<span class="text-sm font-mono text-gray-400">#{i + 1}</span>
														<span>{entry.bot_name}</span>
														{#if entry.team_name}
															<span class="text-sm text-gray-400">({entry.team_name})</span>
														{/if}
													</div>
													<button
														class="btn btn-sm btn-danger"
														onclick={() => removeEntry(entry.id)}
													>
														<X size={14} />
													</button>
												</div>
											{/each}
										</div>
									{/if}
								</div>
							</div>

							<!-- Available Bots -->
							<div class="card">
								<div class="card-header">
									<h3 class="font-semibold">Available Bots ({botsNotInBracket.length})</h3>
								</div>
								<div class="card-body p-0 max-h-80 overflow-y-auto">
									{#if botsNotInBracket.length === 0}
										<div class="p-4 text-center text-gray-400">
											{#if availableBots.length === 0}
												No bots in this weight class
											{:else}
												All bots added to bracket
											{/if}
										</div>
									{:else}
										<div class="divide-y divide-gray-700">
											{#each botsNotInBracket as bot}
												<div class="flex items-center justify-between p-3">
													<div>
														<span>{bot.name}</span>
														{#if bot.team_name}
															<span class="text-sm text-gray-400">({bot.team_name})</span>
														{/if}
													</div>
													<button
														class="btn btn-sm btn-primary"
														onclick={() => addBotToEntry(bot.id)}
													>
														<UserPlus size={14} />
														Add
													</button>
												</div>
											{/each}
										</div>
									{/if}
								</div>
							</div>
						</div>

						{#if bracketEntries.length < 2}
							<div class="card">
								<div class="empty-state">
									<GitBranch size={48} class="mx-auto mb-4 opacity-50" />
									<h3 class="mb-2 text-lg font-medium">Add Bots to Generate Bracket</h3>
									<p class="text-gray-400">
										You need at least 2 bots to generate a bracket
									</p>
								</div>
							</div>
						{:else}
							<div class="card">
								<div class="empty-state">
									<GitBranch size={48} class="mx-auto mb-4 opacity-50" />
									<h3 class="mb-2 text-lg font-medium">Ready to Generate</h3>
									<p class="mb-4 text-gray-400">
										{bracketEntries.length} bots in bracket
									</p>
									<button class="btn btn-primary" onclick={generateBracket}>
										<Shuffle size={18} />
										Generate Bracket
									</button>
								</div>
							</div>
						{/if}
					{:else}
						<!-- Professional Bracket Visualization -->
						{@const maxWinnersRound = getMaxRound(false)}
						{@const maxLosersRound = getMaxRound(true)}
						{@const bracketHeight = getTotalBracketHeight(false)}

						<!-- Winners Bracket -->
						<div class="bracket-section mb-8">
							{#if loserMatches.length > 0}
								<h3 class="text-lg font-semibold mb-4 text-green-400">Winners Bracket</h3>
							{/if}
							<div class="bracket-wrapper">
								<div class="bracket-container">
									{#each winnersRounds as round (round)}
										{@const roundMatches = getMatchesByRound(round, false)}
										<div class="bracket-round">
											<div class="round-header">
												{getRoundName(round, maxWinnersRound, false)}
											</div>
											<div class="round-matches" style="height: {bracketHeight}px;">
												{#each roundMatches as match, matchIdx (match.id)}
													{@const topOffset = getMatchTopOffset(matchIdx, round, false)}
													{@const slot1Name = getSlotDisplayName(match, 1, false)}
													{@const slot2Name = getSlotDisplayName(match, 2, false)}
													<div 
														class="bracket-match"
														style="top: {topOffset}px;"
													>
														<!-- Connector lines -->
														{#if round < maxWinnersRound}
															<div class="connector-right">
																<div class="connector-line-h"></div>
																<div class="connector-line-v {matchIdx % 2 === 0 ? 'to-bottom' : 'to-top'}"></div>
															</div>
														{/if}
														{#if round > winnersRounds[0]}
															<div class="connector-left"></div>
														{/if}
														
														<!-- Match card -->
														<div class="match-box {match.status === 'in_progress' ? 'match-active' : ''} {match.status === 'completed' ? 'match-completed' : ''}">
															<div 
																class="match-slot match-slot-top {match.winner_id && match.winner_id === match.bot1_id ? 'slot-winner' : ''} {match.winner_id && match.winner_id !== match.bot1_id ? 'slot-loser' : ''}"
															>
																<span class="slot-seed">M{match.match_number}</span>
																<span class="slot-name" title={slot1Name}>
																	{slot1Name}
																</span>
																{#if match.winner_id === match.bot1_id}
																	<Trophy size={12} class="slot-trophy" />
																{/if}
															</div>
															<div 
																class="match-slot match-slot-bottom {match.winner_id && match.winner_id === match.bot2_id ? 'slot-winner' : ''} {match.winner_id && match.winner_id !== match.bot2_id ? 'slot-loser' : ''}"
															>
																<span class="slot-seed"></span>
																<span class="slot-name" title={slot2Name}>
																	{slot2Name}
																</span>
																{#if match.winner_id === match.bot2_id}
																	<Trophy size={12} class="slot-trophy" />
																{/if}
															</div>
															{#if match.status !== 'completed' && match.bot1_name && match.bot2_name}
																<a href="/matches?match={match.id}" class="match-play-btn" title="Run Match">
																	<Play size={12} />
																</a>
															{/if}
														</div>
													</div>
												{/each}
											</div>
										</div>
									{/each}
									
									<!-- Champion display -->
									{#if winnerMatches.find(m => m.round === maxWinnersRound)?.winner_name}
										{@const finalMatch = winnerMatches.find(m => m.round === maxWinnersRound)}
										<div class="bracket-round champion-round">
											<div class="round-header">Champion</div>
											<div class="round-matches" style="height: {bracketHeight}px;">
												<div class="bracket-match" style="top: {getMatchTopOffset(0, maxWinnersRound, false)}px;">
													<div class="connector-left"></div>
													<div class="champion-box">
														<Trophy size={24} class="text-yellow-400 mb-2" />
														<div class="champion-name">{finalMatch?.winner_name}</div>
													</div>
												</div>
											</div>
										</div>
									{/if}
								</div>
							</div>
						</div>

						<!-- Losers Bracket (Double Elimination) -->
						{#if loserMatches.length > 0}
							{@const losersBracketHeight = getTotalBracketHeight(true)}
							<div class="bracket-section">
								<h3 class="text-lg font-semibold mb-4 text-red-400">Losers Bracket</h3>
								<div class="bracket-wrapper">
									<div class="bracket-container">
										{#each losersRounds as round (round)}
											{@const roundMatches = getMatchesByRound(round, true)}
											<div class="bracket-round">
												<div class="round-header losers">
													{getRoundName(round, maxLosersRound, true)}
												</div>
												<div class="round-matches" style="height: {losersBracketHeight}px;">
													{#each roundMatches as match, matchIdx (match.id)}
														{@const topOffset = getMatchTopOffset(matchIdx, round, true)}
														{@const slot1Name = getSlotDisplayName(match, 1, true)}
														{@const slot2Name = getSlotDisplayName(match, 2, true)}
														<div 
															class="bracket-match"
															style="top: {topOffset}px;"
														>
															{#if round < maxLosersRound}
																<div class="connector-right losers">
																	<div class="connector-line-h"></div>
																	<div class="connector-line-v {matchIdx % 2 === 0 ? 'to-bottom' : 'to-top'}"></div>
																</div>
															{/if}
															{#if round > losersRounds[0]}
																<div class="connector-left losers"></div>
															{/if}
															
															<div class="match-box losers {match.status === 'in_progress' ? 'match-active' : ''} {match.status === 'completed' ? 'match-completed' : ''}">
																<div 
																	class="match-slot match-slot-top {match.winner_id && match.winner_id === match.bot1_id ? 'slot-winner' : ''} {match.winner_id && match.winner_id !== match.bot1_id ? 'slot-loser' : ''}"
																>
																	<span class="slot-seed">M{match.match_number}</span>
																	<span class="slot-name" title={slot1Name}>
																		{slot1Name}
																	</span>
																	{#if match.winner_id === match.bot1_id}
																		<Trophy size={12} class="slot-trophy" />
																	{/if}
																</div>
																<div 
																	class="match-slot match-slot-bottom {match.winner_id && match.winner_id === match.bot2_id ? 'slot-winner' : ''} {match.winner_id && match.winner_id !== match.bot2_id ? 'slot-loser' : ''}"
																>
																	<span class="slot-seed"></span>
																	<span class="slot-name" title={slot2Name}>
																		{slot2Name}
																	</span>
																	{#if match.winner_id === match.bot2_id}
																		<Trophy size={12} class="slot-trophy" />
																	{/if}
																</div>
																{#if match.status !== 'completed' && match.bot1_name && match.bot2_name}
																	<a href="/matches?match={match.id}" class="match-play-btn" title="Run Match">
																		<Play size={12} />
																	</a>
																{/if}
															</div>
														</div>
													{/each}
												</div>
											</div>
										{/each}
									</div>
								</div>
							</div>
						{/if}
					{/if}
				{:else}
					<div class="card">
						<div class="empty-state">
							<GitBranch size={48} class="mx-auto mb-4 opacity-50" />
							<h3 class="mb-2 text-lg font-medium">Select a Bracket</h3>
							<p class="text-gray-400">Choose a bracket from the list to view</p>
						</div>
					</div>
				{/if}
			</div>
		</div>
	{/if}
</div>

<!-- Create Bracket Modal -->
{#if showCreateModal}
	<!-- svelte-ignore a11y_no_static_element_interactions a11y_interactive_supports_focus -->
	<div
		class="modal-overlay"
		role="dialog"
		aria-modal="true"
		tabindex="-1"
		onclick={() => (showCreateModal = false)}
		onkeydown={(e) => e.key === 'Escape' && (showCreateModal = false)}
	>
		<!-- svelte-ignore a11y_click_events_have_key_events a11y_no_noninteractive_element_interactions -->
		<div class="modal" onclick={(e) => e.stopPropagation()}>
			<div class="modal-header">
				<h3 class="text-lg font-semibold">Create Bracket</h3>
			</div>
			<div class="modal-body">
				<div class="form-group">
					<label class="form-label" for="bracketName">Bracket Name</label>
					<input
						type="text"
						id="bracketName"
						class="form-input"
						placeholder="e.g., Main Tournament"
						bind:value={newBracketName}
					/>
				</div>
				<div class="form-group">
					<label class="form-label" for="bracketType">Bracket Type</label>
					<select id="bracketType" class="form-select" bind:value={newBracketType}>
						<option value="single_elimination">Single Elimination</option>
						<option value="double_elimination">Double Elimination</option>
						<option value="round_robin">Round Robin</option>
					</select>
				</div>
			</div>
			<div class="modal-footer">
				<button class="btn btn-secondary" onclick={() => (showCreateModal = false)}>Cancel</button>
				<button class="btn btn-primary" onclick={createBracket}>Create Bracket</button>
			</div>
		</div>
	</div>
{/if}

<style>
	.bracket-section {
		background: var(--dark-light);
		border-radius: 0.75rem;
		border: 1px solid var(--dark-lighter);
		padding: 1.5rem;
	}

	.bracket-wrapper {
		overflow-x: auto;
		padding-bottom: 1rem;
	}

	.bracket-container {
		display: flex;
		gap: 0;
		min-width: max-content;
	}

	.bracket-round {
		display: flex;
		flex-direction: column;
		min-width: 200px;
	}

	.champion-round {
		min-width: 150px;
	}

	.round-header {
		text-align: center;
		font-size: 0.75rem;
		font-weight: 600;
		text-transform: uppercase;
		letter-spacing: 0.05em;
		color: var(--gray);
		padding: 0.5rem;
		margin-bottom: 0.5rem;
		background: var(--dark);
		border-radius: 0.375rem;
		margin-left: 40px;
		margin-right: 40px;
	}

	.round-header.losers {
		color: #f87171;
	}

	.round-matches {
		position: relative;
	}

	.bracket-match {
		position: absolute;
		left: 40px;
		width: calc(100% - 80px);
		height: 80px;
	}

	.match-box {
		position: relative;
		background: var(--dark);
		border: 1px solid var(--dark-lighter);
		border-radius: 0.5rem;
		overflow: hidden;
		height: 100%;
		display: flex;
		flex-direction: column;
		transition: all 0.2s;
	}

	.match-box:hover {
		border-color: var(--primary);
	}

	.match-box.match-active {
		border-color: var(--primary);
		box-shadow: 0 0 0 2px rgba(59, 130, 246, 0.3);
	}

	.match-box.match-completed {
		border-color: var(--success);
	}

	.match-box.losers {
		border-color: rgba(239, 68, 68, 0.3);
	}

	.match-box.losers:hover {
		border-color: var(--danger);
	}

	.match-slot {
		flex: 1;
		display: flex;
		align-items: center;
		padding: 0 0.625rem;
		font-size: 0.8125rem;
		gap: 0.5rem;
		transition: background 0.2s;
	}

	.match-slot-top {
		border-bottom: 1px solid var(--dark-lighter);
	}

	.slot-seed {
		font-size: 0.625rem;
		color: var(--gray);
		font-family: monospace;
		min-width: 1.5rem;
	}

	.slot-name {
		flex: 1;
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
	}

	:global(.slot-trophy) {
		color: #fbbf24;
		flex-shrink: 0;
	}

	.slot-winner {
		background: rgba(34, 197, 94, 0.15);
		font-weight: 600;
	}

	.slot-loser {
		opacity: 0.5;
	}

	.match-play-btn {
		position: absolute;
		right: 0.375rem;
		top: 50%;
		transform: translateY(-50%);
		width: 1.5rem;
		height: 1.5rem;
		display: flex;
		align-items: center;
		justify-content: center;
		background: var(--primary);
		color: white;
		border-radius: 50%;
		opacity: 0;
		transition: opacity 0.2s;
	}

	.match-box:hover .match-play-btn {
		opacity: 1;
	}

	/* Connector lines */
	.connector-left {
		position: absolute;
		left: -40px;
		top: 50%;
		width: 40px;
		height: 2px;
		background: var(--dark-lighter);
	}

	.connector-left.losers {
		background: rgba(239, 68, 68, 0.3);
	}

	.connector-right {
		position: absolute;
		right: -40px;
		top: 50%;
		width: 40px;
		display: flex;
		align-items: center;
	}

	.connector-line-h {
		width: 20px;
		height: 2px;
		background: var(--dark-lighter);
	}

	.connector-line-v {
		position: absolute;
		left: 20px;
		width: 2px;
		background: var(--dark-lighter);
	}

	.connector-line-v.to-bottom {
		top: 0;
		height: calc(50% + 48px);
	}

	.connector-line-v.to-top {
		bottom: 0;
		height: calc(50% + 48px);
	}

	.connector-right.losers .connector-line-h,
	.connector-right.losers .connector-line-v {
		background: rgba(239, 68, 68, 0.3);
	}

	/* Champion box */
	.champion-box {
		background: linear-gradient(135deg, rgba(251, 191, 36, 0.2), rgba(245, 158, 11, 0.1));
		border: 2px solid #fbbf24;
		border-radius: 0.5rem;
		height: 100%;
		display: flex;
		flex-direction: column;
		align-items: center;
		justify-content: center;
		padding: 1rem;
	}

	.champion-name {
		font-weight: 700;
		font-size: 1rem;
		text-align: center;
		color: #fbbf24;
	}

	/* Responsive */
	@media (max-width: 768px) {
		.bracket-round {
			min-width: 160px;
		}

		.round-header {
			margin-left: 20px;
			margin-right: 20px;
		}

		.bracket-match {
			left: 20px;
			width: calc(100% - 40px);
		}

		.connector-left {
			left: -20px;
			width: 20px;
		}

		.connector-right {
			right: -20px;
			width: 20px;
		}

		.connector-line-h {
			width: 10px;
		}

		.connector-line-v {
			left: 10px;
		}
	}
</style>
