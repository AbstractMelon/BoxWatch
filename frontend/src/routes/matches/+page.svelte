<script lang="ts">
	import { page } from '$app/stores';
	import { onMount, onDestroy } from 'svelte';
	import {
		api,
		type Event as EventType,
		type MatchWithDetails,
		type LiveMatchState,
		createWebSocket,
		type WSMessage,
		formatTime,
		getOutcomeLabel
	} from '$lib/api';
	import {
		Play,
		Pause,
		RotateCcw,
		Trophy,
		AlertTriangle,
		ChevronLeft,
		ChevronRight,
		Timer
	} from 'lucide-svelte';

	let events = $state<EventType[]>([]);
	let selectedEventId = $state('');
	let matches = $state<MatchWithDetails[]>([]);
	let currentMatch = $state<MatchWithDetails | null>(null);
	let liveState = $state<LiveMatchState | null>(null);
	let loading = $state(true);
	let ws: WebSocket | null = null;

	// Timer
	let timerInterval: number | null = null;
	let localTime = $state(180); // 3 minutes default

	const pendingMatches = $derived(matches.filter((m) => m.status === 'pending' || m.status === 'queued'));
	const completedMatches = $derived(matches.filter((m) => m.status === 'completed'));

	onMount(async () => {
		const urlEventId = $page.url.searchParams.get('event');
		const urlMatchId = $page.url.searchParams.get('match');

		try {
			events = await api.getEvents();
			
			// If we have a match ID but no event, try to load the match directly first
			if (urlMatchId && !urlEventId) {
				try {
					const match = await api.getMatch(urlMatchId);
					if (match && match.event_id) {
						selectedEventId = match.event_id;
						await loadMatches();
						await selectMatch(match);
					}
				} catch (err) {
					console.error('Failed to load match by ID:', err);
				}
			} else {
				if (urlEventId) {
					selectedEventId = urlEventId;
				} else if (events.length > 0) {
					const activeEvent = events.find((e) => e.status === 'active');
					selectedEventId = activeEvent?.id || events[0].id;
				}

				if (selectedEventId) {
					await loadMatches();
					if (urlMatchId) {
						const match = matches.find((m) => m.id === urlMatchId);
						if (match) await selectMatch(match);
					}
				}
			}
		} catch (err) {
			console.error('Failed to load:', err);
		} finally {
			loading = false;
		}

		ws = createWebSocket((msg: WSMessage) => {
			if (msg.type === 'match_update' || msg.type === 'timer_update') {
				const payload = msg.payload as LiveMatchState;
				if (payload?.match_id === currentMatch?.id) {
					liveState = payload;
					if (liveState) {
						localTime = liveState.timer_remaining;
					}
				}
			}
		});
	});

	onDestroy(() => {
		if (timerInterval) clearInterval(timerInterval);
		ws?.close();
	});

	async function loadMatches() {
		if (!selectedEventId) return;
		try {
			matches = await api.getMatches({ eventId: selectedEventId });
		} catch (err) {
			console.error('Failed to load matches:', err);
		}
	}

	async function selectMatch(match: MatchWithDetails) {
		currentMatch = match;
		try {
			liveState = await api.getLiveState();
			if (liveState && liveState.match_id === match.id) {
				localTime = liveState.timer_remaining;
			} else {
				localTime = match.timer_seconds || 180;
			}
		} catch (err) {
			console.error('Failed to get live state:', err);
			localTime = match.timer_seconds || 180;
		}
	}

	async function handleEventChange() {
		loading = true;
		currentMatch = null;
		liveState = null;
		await loadMatches();
		loading = false;
	}

	async function startTimer() {
		if (!currentMatch) return;
		try {
			await api.matchControl(currentMatch.id, 'start');
			startLocalTimer();
		} catch (err) {
			console.error('Failed to start timer:', err);
		}
	}

	async function pauseTimer() {
		if (!currentMatch) return;
		try {
			await api.matchControl(currentMatch.id, 'stop');
			stopLocalTimer();
		} catch (err) {
			console.error('Failed to pause timer:', err);
		}
	}

	async function resetTimer() {
		if (!currentMatch) return;
		try {
			await api.matchControl(currentMatch.id, 'reset');
			localTime = currentMatch.timer_seconds || 180;
			stopLocalTimer();
		} catch (err) {
			console.error('Failed to reset timer:', err);
		}
	}

	function startLocalTimer() {
		if (timerInterval) clearInterval(timerInterval);
		timerInterval = setInterval(() => {
			if (localTime > 0) {
				localTime--;
			} else {
				stopLocalTimer();
			}
		}, 1000) as unknown as number;
	}

	function stopLocalTimer() {
		if (timerInterval) {
			clearInterval(timerInterval);
			timerInterval = null;
		}
	}

	async function declareWinner(winnerId: string, outcome: string) {
		if (!currentMatch) return;
		try {
			await api.matchControl(currentMatch.id, 'set_winner', { winner_id: winnerId, outcome });
			await loadMatches();
			const updated = matches.find((m) => m.id === currentMatch?.id);
			if (updated) currentMatch = updated;
		} catch (err) {
			console.error('Failed to declare winner:', err);
		}
	}

	function formatTimerDisplay(seconds: number): string {
		const mins = Math.floor(seconds / 60);
		const secs = seconds % 60;
		return `${mins}:${secs.toString().padStart(2, '0')}`;
	}

	function getNextMatch(): MatchWithDetails | null {
		const idx = matches.findIndex((m) => m.id === currentMatch?.id);
		return matches[idx + 1] || null;
	}

	function getPrevMatch(): MatchWithDetails | null {
		const idx = matches.findIndex((m) => m.id === currentMatch?.id);
		return idx > 0 ? matches[idx - 1] : null;
	}
</script>

<div class="p-6">
	<div class="header mb-6">
		<h1 class="header-title">Match Control</h1>
		<select class="form-select" bind:value={selectedEventId} onchange={handleEventChange}>
			<option value="">Select Event</option>
			{#each events as event}
				<option value={event.id}>{event.name}</option>
			{/each}
		</select>
	</div>

	{#if loading}
		<div class="flex items-center justify-center py-12">
			<div class="spinner"></div>
		</div>
	{:else}
		<div class="grid gap-6 lg:grid-cols-3">
			<!-- Match Queue -->
			<div class="card lg:col-span-1">
				<div class="card-header">
					<h2 class="font-semibold">Match Queue</h2>
					<span class="badge badge-info">{pendingMatches.length} pending</span>
				</div>
				<div class="card-body max-h-96 overflow-y-auto p-0">
					{#if matches.length === 0}
						<div class="p-4 text-center text-gray-400">No matches scheduled</div>
					{:else}
						<div class="divide-y divide-gray-700">
							{#each matches as match}
								<button
									class="w-full p-3 text-left transition-colors hover:bg-gray-800 {currentMatch?.id === match.id ? 'bg-blue-500/10 border-l-2 border-blue-500' : ''}"
									onclick={() => selectMatch(match)}
								>
									<div class="mb-1 flex items-center justify-between">
										<span class="text-sm text-gray-400">Match #{match.match_number}</span>
										<span
											class="badge"
											class:badge-gray={match.status === 'pending' || match.status === 'queued'}
											class:badge-info={match.status === 'in_progress'}
											class:badge-success={match.status === 'completed'}
										>
											{match.status.replace('_', ' ')}
										</span>
									</div>
									<div class="font-medium">
										{match.bot1_name || 'TBD'} vs {match.bot2_name || 'TBD'}
									</div>
								</button>
							{/each}
						</div>
					{/if}
				</div>
			</div>

			<!-- Match Control -->
			<div class="lg:col-span-2">
				{#if currentMatch}
					<div class="card mb-4">
						<div class="card-header">
							<div class="flex items-center gap-2">
								<button
									class="btn btn-secondary p-2"
									disabled={!getPrevMatch()}
									onclick={() => {
										const prev = getPrevMatch();
										if (prev) selectMatch(prev);
									}}
								>
									<ChevronLeft size={18} />
								</button>
								<span class="text-gray-400">Match #{currentMatch.match_number}</span>
								<button
									class="btn btn-secondary p-2"
									disabled={!getNextMatch()}
									onclick={() => {
										const next = getNextMatch();
										if (next) selectMatch(next);
									}}
								>
									<ChevronRight size={18} />
								</button>
							</div>
							<span
								class="badge"
								class:badge-gray={currentMatch.status === 'pending' || currentMatch.status === 'queued'}
								class:badge-info={currentMatch.status === 'in_progress'}
								class:badge-success={currentMatch.status === 'completed'}
							>
								{currentMatch.status.replace('_', ' ')}
							</span>
						</div>
					</div>

					<!-- Timer -->
					<div class="card mb-4">
						<div class="card-body text-center">
							<div
								class="timer-display mx-auto mb-4"
								class:timer-warning={localTime <= 30 && localTime > 10}
								class:timer-danger={localTime <= 10}
							>
								{formatTimerDisplay(localTime)}
							</div>
							<div class="flex justify-center gap-3">
								{#if liveState?.timer_running}
									<button class="btn btn-warning btn-lg" onclick={pauseTimer}>
										<Pause size={24} />
										Pause
									</button>
								{:else}
									<button class="btn btn-success btn-lg" onclick={startTimer}>
										<Play size={24} />
										Start
									</button>
								{/if}
								<button class="btn btn-secondary btn-lg" onclick={resetTimer}>
									<RotateCcw size={24} />
									Reset
								</button>
							</div>
						</div>
					</div>

					<!-- Competitors -->
					<div class="grid-2 mb-4">
						<div
							class="card"
							class:ring-2={currentMatch.winner_id === currentMatch.bot1_id}
							class:ring-green-500={currentMatch.winner_id === currentMatch.bot1_id}
						>
							<div class="card-body text-center">
								<div class="mb-2 text-sm text-gray-400">
									{currentMatch.weight_class_name || 'Weight Class'}
								</div>
								<div class="mb-4 text-2xl font-bold">
									{currentMatch.bot1_name || 'TBD'}
								</div>
								{#if currentMatch.winner_id === currentMatch.bot1_id}
									<div class="mb-4 flex items-center justify-center gap-2 text-green-400">
										<Trophy size={20} />
										Winner - {getOutcomeLabel(currentMatch.outcome || '')}
									</div>
								{:else if currentMatch.status !== 'completed' && currentMatch.bot1_id}
									<div class="flex flex-col gap-2">
										<button
											class="btn btn-success"
											onclick={() => declareWinner(currentMatch!.bot1_id!, 'ko')}
										>
											<Trophy size={18} />
											KO Win
										</button>
										<button
											class="btn btn-primary"
											onclick={() => declareWinner(currentMatch!.bot1_id!, 'unanimous_decision')}
										>
											Judge Decision
										</button>
									</div>
								{/if}
							</div>
						</div>

						<div
							class="card"
							class:ring-2={currentMatch.winner_id === currentMatch.bot2_id}
							class:ring-green-500={currentMatch.winner_id === currentMatch.bot2_id}
						>
							<div class="card-body text-center">
								<div class="mb-2 text-sm text-gray-400">
									{currentMatch.weight_class_name || 'Weight Class'}
								</div>
								<div class="mb-4 text-2xl font-bold">
									{currentMatch.bot2_name || 'TBD'}
								</div>
								{#if currentMatch.winner_id === currentMatch.bot2_id}
									<div class="mb-4 flex items-center justify-center gap-2 text-green-400">
										<Trophy size={20} />
										Winner - {getOutcomeLabel(currentMatch.outcome || '')}
									</div>
								{:else if currentMatch.status !== 'completed' && currentMatch.bot2_id}
									<div class="flex flex-col gap-2">
										<button
											class="btn btn-success"
											onclick={() => declareWinner(currentMatch!.bot2_id!, 'ko')}
										>
											<Trophy size={18} />
											KO Win
										</button>
										<button
											class="btn btn-primary"
											onclick={() => declareWinner(currentMatch!.bot2_id!, 'unanimous_decision')}
										>
											Judge Decision
										</button>
									</div>
								{/if}
							</div>
						</div>
					</div>

					<!-- Quick Actions -->
					{#if currentMatch.status !== 'completed'}
						<div class="card">
							<div class="card-header">
								<h3 class="font-semibold">Quick Actions</h3>
							</div>
							<div class="card-body">
								<div class="flex flex-wrap gap-2">
									<button
										class="btn btn-warning"
										onclick={() => {
											if (currentMatch?.bot1_id) declareWinner(currentMatch.bot1_id, 'tapout');
										}}
									>
										<AlertTriangle size={18} />
										{currentMatch.bot2_name} Taps Out
									</button>
									<button
										class="btn btn-warning"
										onclick={() => {
											if (currentMatch?.bot2_id) declareWinner(currentMatch.bot2_id, 'tap_out');
										}}
									>
										<AlertTriangle size={18} />
										{currentMatch.bot1_name} Taps Out
									</button>
								</div>
							</div>
						</div>
					{/if}
				{:else}
					<div class="card">
						<div class="empty-state">
							<Timer size={48} class="mx-auto mb-4 opacity-50" />
							<h3 class="mb-2 text-lg font-medium">Select a Match</h3>
							<p class="text-gray-400">Choose a match from the queue to control</p>
						</div>
					</div>
				{/if}
			</div>
		</div>
	{/if}
</div>

<style>
	.timer-display {
		font-size: 6rem;
		font-weight: bold;
		font-family: monospace;
		line-height: 1;
		color: var(--green-400);
	}

	.timer-warning {
		color: var(--amber-400);
	}

	.timer-danger {
		color: var(--red-400);
		animation: pulse 1s infinite;
	}

	@keyframes pulse {
		0%,
		100% {
			opacity: 1;
		}
		50% {
			opacity: 0.5;
		}
	}

	.btn-lg {
		padding: 0.75rem 1.5rem;
		font-size: 1.125rem;
	}
</style>
