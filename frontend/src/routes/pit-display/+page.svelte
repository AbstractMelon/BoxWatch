<script lang="ts">
	import { page } from '$app/stores';
	import { onMount } from 'svelte';
	import {
		api,
		type Event as EventType,
		type ScheduleItemWithDetails,
		type MatchWithDetails,
		type SponsorLogo,
		createWebSocket,
		type WSMessage
	} from '$lib/api';
	import { Clock, Play, Pause, Trophy } from 'lucide-svelte';

	let event = $state<EventType | null>(null);
	let scheduleItems = $state<ScheduleItemWithDetails[]>([]);
	let sponsors = $state<SponsorLogo[]>([]);
	let loading = $state(true);
	let currentTime = $state(new Date());

	const upcomingItems = $derived(
		scheduleItems
			.filter((s) => s.status !== 'completed')
			.slice(0, 10)
	);

	const currentItem = $derived(scheduleItems.find((s) => s.status === 'in_progress'));

	onMount(() => {
		const eventId = $page.url.searchParams.get('event');

		(async () => {
			if (!eventId) {
				// Try to get active event
				const events = await api.getEvents();
				const activeEvent = events.find((e) => e.status === 'active');
				if (activeEvent) {
					await loadData(activeEvent.id);
				}
			} else {
				await loadData(eventId);
			}
			loading = false;
		})();

		// Update clock
		const clockInterval = setInterval(() => {
			currentTime = new Date();
		}, 1000);

		// WebSocket for live updates
		const ws = createWebSocket((msg: WSMessage) => {
			if (event && (msg.type === 'schedule_update' || msg.type === 'match_update')) {
				loadData(event.id);
			}
		});

		return () => {
			clearInterval(clockInterval);
			ws.close();
		};
	});

	async function loadData(eventId: string) {
		try {
			const [eventData, scheduleData, sponsorsData] = await Promise.all([
				api.getEvent(eventId),
				api.getSchedule(eventId),
				api.getSponsors(eventId)
			]);
			event = eventData;
			scheduleItems = scheduleData;
			sponsors = sponsorsData;
		} catch (err) {
			console.error('Failed to load data:', err);
		}
	}

	function getItemTitle(item: ScheduleItemWithDetails): string {
		if (item.match) {
			return `${item.match.bot1_name || 'TBD'} vs ${item.match.bot2_name || 'TBD'}`;
		}
		return 'Match';
	}
</script>

<svelte:head>
	<title>Pit Display - {event?.name || 'BoxWatch'}</title>
</svelte:head>

<div class="pit-display">
	{#if loading}
		<div class="loading">
			<div class="spinner-lg"></div>
		</div>
	{:else if !event}
		<div class="no-event">
			<h1>No Active Event</h1>
			<p>Waiting for event...</p>
		</div>
	{:else}
		<!-- Header -->
		<header class="pit-header">
			<div class="event-name">{event.name}</div>
			<div class="clock">{currentTime.toLocaleTimeString()}</div>
		</header>

		<!-- Main Content -->
		<div class="pit-content">
			<!-- Current/Next Up -->
			{#if currentItem}
				<div class="current-section">
					<div class="section-label">NOW</div>
					<div class="current-item is-match">
						<Play size={32} class="item-icon" />
						<div class="item-title">{getItemTitle(currentItem)}</div>
					</div>
				</div>
			{/if}

			<!-- Upcoming Schedule -->
			<div class="schedule-section">
				<div class="section-label">UPCOMING</div>
				<div class="schedule-list">
					{#each upcomingItems.filter((i) => i.id !== currentItem?.id) as item, idx}
						<div class="schedule-item is-match">
							<div class="item-order">{idx + 1}</div>
							<div class="item-info">
								<div class="item-title">{getItemTitle(item)}</div>
								{#if item.estimated_time}
									<div class="item-time">
										<Clock size={14} />
										{new Date(item.estimated_time).toLocaleTimeString([], {
											hour: '2-digit',
											minute: '2-digit'
										})}
									</div>
								{/if}
							</div>
							<div class="item-type">{item.match?.weight_class_name || 'Match'}</div>
						</div>
					{/each}
				</div>
			</div>
		</div>

		<!-- Sponsors -->
		{#if sponsors.length > 0}
			<footer class="pit-footer">
				<div class="sponsors-scroll">
					{#each sponsors as sponsor}
						<img src={sponsor.image_url} alt={sponsor.name} class="sponsor-logo" />
					{/each}
				</div>
			</footer>
		{/if}
	{/if}
</div>

<style>
	.pit-display {
		min-height: 100vh;
		background: linear-gradient(135deg, #0f172a 0%, #1e293b 100%);
		color: white;
		display: flex;
		flex-direction: column;
	}

	.loading,
	.no-event {
		flex: 1;
		display: flex;
		flex-direction: column;
		align-items: center;
		justify-content: center;
	}

	.spinner-lg {
		width: 64px;
		height: 64px;
		border: 4px solid rgba(59, 130, 246, 0.3);
		border-top-color: #3b82f6;
		border-radius: 50%;
		animation: spin 1s linear infinite;
	}

	@keyframes spin {
		to {
			transform: rotate(360deg);
		}
	}

	.pit-header {
		display: flex;
		justify-content: space-between;
		align-items: center;
		padding: 1.5rem 2rem;
		background: rgba(0, 0, 0, 0.3);
		border-bottom: 2px solid rgba(59, 130, 246, 0.3);
	}

	.event-name {
		font-size: 2rem;
		font-weight: bold;
	}

	.clock {
		font-size: 2rem;
		font-family: monospace;
		color: #3b82f6;
	}

	.pit-content {
		flex: 1;
		padding: 2rem;
		display: flex;
		flex-direction: column;
		gap: 2rem;
	}

	.section-label {
		font-size: 0.875rem;
		font-weight: 600;
		color: #94a3b8;
		margin-bottom: 1rem;
		letter-spacing: 0.1em;
	}

	.current-section {
		background: rgba(59, 130, 246, 0.1);
		border: 2px solid rgba(59, 130, 246, 0.3);
		border-radius: 1rem;
		padding: 2rem;
	}

	.current-item {
		display: flex;
		align-items: center;
		gap: 1.5rem;
	}

	.current-item .item-title {
		font-size: 2.5rem;
		font-weight: bold;
	}

	.schedule-section {
		flex: 1;
	}

	.schedule-list {
		display: flex;
		flex-direction: column;
		gap: 0.75rem;
	}

	.schedule-item {
		display: flex;
		align-items: center;
		gap: 1rem;
		padding: 1rem 1.5rem;
		background: rgba(255, 255, 255, 0.05);
		border-radius: 0.75rem;
		border-left: 4px solid #475569;
	}

	.schedule-item.is-match {
		border-left-color: #3b82f6;
	}

	.item-order {
		font-size: 1.5rem;
		font-weight: bold;
		color: #475569;
		width: 2rem;
	}

	.item-info {
		flex: 1;
	}

	.schedule-item .item-title {
		font-size: 1.25rem;
		font-weight: 600;
	}

	.item-time {
		display: flex;
		align-items: center;
		gap: 0.5rem;
		color: #94a3b8;
		margin-top: 0.25rem;
	}

	.item-type {
		text-transform: uppercase;
		font-size: 0.75rem;
		color: #64748b;
		background: rgba(255, 255, 255, 0.1);
		padding: 0.25rem 0.75rem;
		border-radius: 1rem;
	}

	.pit-footer {
		padding: 1rem 2rem;
		background: rgba(0, 0, 0, 0.3);
		border-top: 1px solid rgba(255, 255, 255, 0.1);
		overflow: hidden;
	}

	.sponsors-scroll {
		display: flex;
		gap: 3rem;
		animation: scroll 20s linear infinite;
	}

	.sponsor-logo {
		height: 48px;
		width: auto;
		object-fit: contain;
		filter: grayscale(1) brightness(2);
		opacity: 0.7;
	}

	@keyframes scroll {
		from {
			transform: translateX(0);
		}
		to {
			transform: translateX(-50%);
		}
	}
</style>
