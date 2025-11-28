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
	import { Trophy } from 'lucide-svelte';

	let event = $state<EventType | null>(null);
	let currentMatch = $state<MatchWithDetails | null>(null);
	let liveState = $state<LiveMatchState | null>(null);
	let sponsors = $state<SponsorLogo[]>([]);
	let loading = $state(true);
	let showOverlay = $state(true);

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
			if (msg.type === 'timer_update' && msg.payload) {
				liveState = msg.payload as LiveMatchState;
			}
			if (msg.type === 'match_update' && event) {
				loadCurrentMatch(event.id);
			}
		});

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
			showOverlay = true;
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
				liveState = await api.getLiveMatch(inProgress.id);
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
	<title>Stream Overlay - {event?.name || 'BoxWatch'}</title>
</svelte:head>

<!-- Transparent overlay for streaming -->
<div class="overlay-container">
	{#if showOverlay && currentMatch}
		<!-- Top Bar: Timer & Match Info -->
		<div class="top-bar">
			<div class="competitor-badge red">
				<span class="bot-name">{currentMatch.bot1_name || 'TBD'}</span>
				{#if currentMatch.winner_id === currentMatch.bot1_id}
					<Trophy size={20} class="winner-icon" />
				{/if}
			</div>

			<div class="timer-badge">
				<div
					class="timer"
					class:warning={liveState && liveState.timer_remaining <= 30 && liveState.timer_remaining > 10}
					class:danger={liveState && liveState.timer_remaining <= 10}
				>
					{formatTimer(liveState?.timer_remaining || 180)}
				</div>
				<div class="match-label">Match #{currentMatch.match_number}</div>
			</div>

			<div class="competitor-badge blue">
				{#if currentMatch.winner_id === currentMatch.bot2_id}
					<Trophy size={20} class="winner-icon" />
				{/if}
				<span class="bot-name">{currentMatch.bot2_name || 'TBD'}</span>
			</div>
		</div>

		<!-- Bottom Bar: Event & Sponsors -->
		<div class="bottom-bar">
			<div class="event-badge">{event?.name}</div>
			{#if sponsors.length > 0}
				<div class="sponsors">
					{#each sponsors.slice(0, 3) as sponsor}
						<img src={sponsor.image_url} alt={sponsor.name} class="sponsor-logo" />
					{/each}
				</div>
			{/if}
		</div>

		<!-- Winner Announcement -->
		{#if currentMatch.winner_id}
			<div class="winner-announcement" class:show={currentMatch.winner_id}>
				<Trophy size={48} />
				<div class="winner-text">
					<span class="label">WINNER</span>
					<span class="name">
						{currentMatch.winner_id === currentMatch.bot1_id
							? currentMatch.bot1_name
							: currentMatch.bot2_name}
					</span>
				</div>
			</div>
		{/if}
	{/if}
</div>

<style>
	.overlay-container {
		position: fixed;
		inset: 0;
		pointer-events: none;
		font-family: 'Inter', system-ui, sans-serif;
	}

	.top-bar {
		position: absolute;
		top: 20px;
		left: 50%;
		transform: translateX(-50%);
		display: flex;
		align-items: center;
		gap: 0;
	}

	.competitor-badge {
		display: flex;
		align-items: center;
		gap: 0.75rem;
		padding: 0.75rem 1.5rem;
		color: white;
		font-weight: 600;
	}

	.competitor-badge.red {
		background: linear-gradient(135deg, #dc2626 0%, #991b1b 100%);
		border-radius: 0.5rem 0 0 0.5rem;
		flex-direction: row;
	}

	.competitor-badge.blue {
		background: linear-gradient(135deg, #2563eb 0%, #1d4ed8 100%);
		border-radius: 0 0.5rem 0.5rem 0;
		flex-direction: row-reverse;
	}

	.bot-name {
		font-size: 1.25rem;
		font-weight: bold;
	}

	.timer-badge {
		background: rgba(0, 0, 0, 0.9);
		padding: 0.5rem 1.5rem;
		text-align: center;
	}

	.timer {
		font-size: 2rem;
		font-weight: bold;
		font-family: monospace;
		color: #22c55e;
	}

	.timer.warning {
		color: #f59e0b;
	}

	.timer.danger {
		color: #ef4444;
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

	.match-label {
		font-size: 0.625rem;
		color: #94a3b8;
		text-transform: uppercase;
		letter-spacing: 0.1em;
	}

	.bottom-bar {
		position: absolute;
		bottom: 20px;
		left: 20px;
		right: 20px;
		display: flex;
		justify-content: space-between;
		align-items: center;
	}

	.event-badge {
		background: rgba(0, 0, 0, 0.8);
		color: white;
		padding: 0.5rem 1rem;
		border-radius: 0.5rem;
		font-weight: 600;
		font-size: 0.875rem;
	}

	.sponsors {
		display: flex;
		align-items: center;
		gap: 1rem;
		background: rgba(0, 0, 0, 0.8);
		padding: 0.5rem 1rem;
		border-radius: 0.5rem;
	}

	.sponsor-logo {
		height: 24px;
		width: auto;
		object-fit: contain;
		filter: brightness(0) invert(1);
		opacity: 0.8;
	}

	.winner-announcement {
		position: absolute;
		top: 50%;
		left: 50%;
		transform: translate(-50%, -50%) scale(0);
		background: linear-gradient(135deg, #22c55e 0%, #16a34a 100%);
		color: white;
		padding: 2rem 4rem;
		border-radius: 1rem;
		display: flex;
		align-items: center;
		gap: 1.5rem;
		box-shadow: 0 25px 50px rgba(0, 0, 0, 0.5);
		opacity: 0;
		transition:
			transform 0.5s cubic-bezier(0.34, 1.56, 0.64, 1),
			opacity 0.3s;
	}

	.winner-announcement.show {
		transform: translate(-50%, -50%) scale(1);
		opacity: 1;
	}

	.winner-text {
		display: flex;
		flex-direction: column;
	}

	.winner-text .label {
		font-size: 0.875rem;
		font-weight: 600;
		opacity: 0.8;
		text-transform: uppercase;
		letter-spacing: 0.2em;
	}

	.winner-text .name {
		font-size: 2.5rem;
		font-weight: bold;
	}
</style>
