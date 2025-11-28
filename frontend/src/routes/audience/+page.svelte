<script lang="ts">
	import { page } from '$app/stores';
	import { onMount } from 'svelte';
	import {
		api,
		type Event as EventType,
		type MatchWithDetails,
		type LiveMatchState,
		type SponsorLogo,
		createWebSocket,
		type WSMessage
	} from '$lib/api';
	import { Trophy, Swords, Timer } from 'lucide-svelte';

	let event = $state<EventType | null>(null);
	let currentMatch = $state<MatchWithDetails | null>(null);
	let liveState = $state<LiveMatchState | null>(null);
	let sponsors = $state<SponsorLogo[]>([]);
	let loading = $state(true);

	onMount(() => {
		const eventId = $page.url.searchParams.get('event');

		(async () => {
			try {
				if (eventId) {
					await loadData(eventId);
				} else {
					const events = await api.getEvents();
					const activeEvent = events.find((e) => e.status === 'active');
					if (activeEvent) {
						await loadData(activeEvent.id);
					}
				}
			} catch (err) {
				console.error('Failed to load:', err);
			} finally {
				loading = false;
			}
		})();

		const ws = createWebSocket((msg: WSMessage) => {
			if (msg.type === 'match_update' || msg.type === 'timer_update') {
				if (msg.payload) {
					liveState = msg.payload as LiveMatchState;
				}
				if (event) loadCurrentMatch(event.id);
			}
		});

		// Poll for current match
		const pollInterval = setInterval(() => {
			if (event) loadCurrentMatch(event.id);
		}, 5000);

		return () => {
			ws.close();
			clearInterval(pollInterval);
		};
	});

	async function loadData(eventId: string) {
		try {
			const [eventData, sponsorsData] = await Promise.all([
				api.getEvent(eventId),
				api.getSponsors(eventId)
			]);
			event = eventData;
			sponsors = sponsorsData;
			await loadCurrentMatch(eventId);
		} catch (err) {
			console.error('Failed to load:', err);
		}
	}

	async function loadCurrentMatch(eventId: string) {
		try {
			const matches = await api.getMatches({ eventId });
			const inProgress = matches.find((m) => m.status === 'in_progress');
			if (inProgress) {
				currentMatch = inProgress;
				liveState = await api.getLiveState();
			} else {
				currentMatch = null;
				liveState = null;
			}
		} catch (err) {
			console.error('Failed to load match:', err);
		}
	}

	function formatTimer(seconds: number): string {
		const mins = Math.floor(seconds / 60);
		const secs = seconds % 60;
		return `${mins}:${secs.toString().padStart(2, '0')}`;
	}
</script>

<svelte:head>
	<title>Audience Display - {event?.name || 'BoxWatch'}</title>
</svelte:head>

<div class="audience-display">
	{#if loading}
		<div class="loading">
			<div class="spinner-lg"></div>
		</div>
	{:else if !event}
		<div class="waiting-screen">
			<Swords size={120} class="icon" />
			<h1>Waiting for Event</h1>
		</div>
	{:else if !currentMatch}
		<div class="waiting-screen">
			<div class="event-logo">{event.name}</div>
			<Swords size={120} class="icon" />
			<h1>Next Match Coming Up</h1>
		</div>
	{:else}
		<!-- Match Display -->
		<div class="match-display">
			<header class="match-header">
				<div class="event-name">{event.name}</div>
				<div class="match-info">Match #{currentMatch.match_number}</div>
			</header>

			<!-- Timer -->
			<div class="timer-section">
				<div
					class="timer"
					class:timer-warning={liveState && liveState.timer_remaining <= 30 && liveState.timer_remaining > 10}
					class:timer-danger={liveState && liveState.timer_remaining <= 10}
				>
					{formatTimer(liveState?.timer_remaining || 180)}
				</div>
				{#if liveState?.timer_running}
					<div class="timer-status running">FIGHT!</div>
				{:else}
					<div class="timer-status paused">PAUSED</div>
				{/if}
			</div>

			<!-- Competitors -->
			<div class="competitors">
				<div
					class="competitor red"
					class:winner={currentMatch.winner_id === currentMatch.bot1_id}
				>
					<div class="team-name">{currentMatch.weight_class_name || 'Weight Class'}</div>
					<div class="bot-name">{currentMatch.bot1_name || 'TBD'}</div>
					{#if currentMatch.winner_id === currentMatch.bot1_id}
						<div class="winner-badge">
							<Trophy size={32} />
							WINNER
						</div>
					{/if}
				</div>

				<div class="vs">VS</div>

				<div
					class="competitor blue"
					class:winner={currentMatch.winner_id === currentMatch.bot2_id}
				>
					<div class="team-name">{currentMatch.weight_class_name || 'Weight Class'}</div>
					<div class="bot-name">{currentMatch.bot2_name || 'TBD'}</div>
					{#if currentMatch.winner_id === currentMatch.bot2_id}
						<div class="winner-badge">
							<Trophy size={32} />
							WINNER
						</div>
					{/if}
				</div>
			</div>
		</div>

		<!-- Sponsors Footer -->
		{#if sponsors.length > 0}
			<footer class="sponsors-footer">
				{#each sponsors as sponsor}
					<img src={sponsor.image_url} alt={sponsor.name} class="sponsor-logo" />
				{/each}
			</footer>
		{/if}
	{/if}
</div>

<style>
	.audience-display {
		min-height: 100vh;
		background: linear-gradient(180deg, #0a0a0a 0%, #1a1a2e 100%);
		color: white;
		display: flex;
		flex-direction: column;
		overflow: hidden;
	}

	.loading,
	.waiting-screen {
		flex: 1;
		display: flex;
		flex-direction: column;
		align-items: center;
		justify-content: center;
		gap: 2rem;
	}

	.spinner-lg {
		width: 80px;
		height: 80px;
		border: 5px solid rgba(59, 130, 246, 0.3);
		border-top-color: #3b82f6;
		border-radius: 50%;
		animation: spin 1s linear infinite;
	}

	@keyframes spin {
		to {
			transform: rotate(360deg);
		}
	}

	.waiting-screen h1 {
		font-size: 3rem;
		font-weight: bold;
		opacity: 0.7;
	}

	.event-logo {
		font-size: 2rem;
		font-weight: bold;
		color: #3b82f6;
	}

	.match-display {
		flex: 1;
		display: flex;
		flex-direction: column;
		padding: 2rem;
	}

	.match-header {
		display: flex;
		justify-content: space-between;
		align-items: center;
		margin-bottom: 2rem;
	}

	.event-name {
		font-size: 1.5rem;
		font-weight: bold;
		color: #3b82f6;
	}

	.match-info {
		font-size: 1.25rem;
		color: #94a3b8;
	}

	.timer-section {
		text-align: center;
		margin-bottom: 3rem;
	}

	.timer {
		font-size: 10rem;
		font-weight: bold;
		font-family: monospace;
		line-height: 1;
		color: #22c55e;
		text-shadow: 0 0 60px rgba(34, 197, 94, 0.5);
	}

	.timer-warning {
		color: #f59e0b;
		text-shadow: 0 0 60px rgba(245, 158, 11, 0.5);
	}

	.timer-danger {
		color: #ef4444;
		text-shadow: 0 0 60px rgba(239, 68, 68, 0.5);
		animation: pulse 0.5s infinite;
	}

	@keyframes pulse {
		0%,
		100% {
			opacity: 1;
		}
		50% {
			opacity: 0.6;
		}
	}

	.timer-status {
		font-size: 2rem;
		font-weight: bold;
		margin-top: 1rem;
	}

	.timer-status.running {
		color: #22c55e;
	}

	.timer-status.paused {
		color: #f59e0b;
	}

	.competitors {
		flex: 1;
		display: flex;
		align-items: center;
		justify-content: center;
		gap: 4rem;
	}

	.competitor {
		flex: 1;
		max-width: 400px;
		padding: 3rem;
		border-radius: 1.5rem;
		text-align: center;
		position: relative;
		transition: all 0.3s;
	}

	.competitor.red {
		background: linear-gradient(135deg, rgba(239, 68, 68, 0.2) 0%, rgba(239, 68, 68, 0.05) 100%);
		border: 3px solid rgba(239, 68, 68, 0.5);
	}

	.competitor.blue {
		background: linear-gradient(135deg, rgba(59, 130, 246, 0.2) 0%, rgba(59, 130, 246, 0.05) 100%);
		border: 3px solid rgba(59, 130, 246, 0.5);
	}

	.competitor.winner {
		transform: scale(1.05);
		box-shadow: 0 0 60px rgba(34, 197, 94, 0.3);
		border-color: #22c55e;
	}

	.team-name {
		font-size: 1.25rem;
		color: #94a3b8;
		margin-bottom: 0.5rem;
	}

	.bot-name {
		font-size: 3rem;
		font-weight: bold;
	}

	.winner-badge {
		position: absolute;
		top: -1rem;
		left: 50%;
		transform: translateX(-50%);
		display: flex;
		align-items: center;
		gap: 0.5rem;
		background: #22c55e;
		color: white;
		padding: 0.5rem 1.5rem;
		border-radius: 2rem;
		font-weight: bold;
	}

	.vs {
		font-size: 3rem;
		font-weight: bold;
		color: #475569;
	}

	.sponsors-footer {
		display: flex;
		justify-content: center;
		align-items: center;
		gap: 4rem;
		padding: 2rem;
		background: rgba(0, 0, 0, 0.5);
	}

	.sponsor-logo {
		height: 48px;
		width: auto;
		object-fit: contain;
		filter: grayscale(1) brightness(1.5);
		opacity: 0.6;
	}
</style>
