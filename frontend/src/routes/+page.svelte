<script lang="ts">
	import { onMount } from 'svelte';
	import { api, type Event, createWebSocket, type WSMessage } from '$lib/api';
	import {
		Calendar,
		Users,
		GitBranch,
		Play,
		CheckCircle,
		AlertCircle,
		Plus,
		ArrowRight
	} from 'lucide-svelte';

	let events = $state<Event[]>([]);
	let activeEvent = $state<Event | null>(null);
	let stats = $state({
		totalBots: 0,
		checkedIn: 0,
		matchesCompleted: 0,
		matchesPending: 0
	});
	let loading = $state(true);

	let ws: ReturnType<typeof createWebSocket> | null = null;

	onMount(() => {
		(async () => {
			await loadEvents();

			ws = createWebSocket((msg: WSMessage) => {
				if (msg.type === 'event_update') {
					loadEvents();
				}
			});
		})();

		return () => ws?.close();
	});

	async function loadEvents() {
		try {
			events = await api.getEvents();
			activeEvent = events.find((e) => e.status === 'active') || events[0] || null;
			if (activeEvent) {
				await loadStats();
			}
		} catch (err) {
			console.error('Failed to load events:', err);
		} finally {
			loading = false;
		}
	}

	async function loadStats() {
		if (!activeEvent) return;
		try {
			const [bots, checkIns, matches] = await Promise.all([
				api.getBots({ eventId: activeEvent.id }),
				api.getCheckIns(activeEvent.id),
				api.getMatches({ eventId: activeEvent.id })
			]);

			stats = {
				totalBots: bots.length,
				checkedIn: checkIns.filter((c) => c.is_eligible).length,
				matchesCompleted: matches.filter((m) => m.status === 'completed').length,
				matchesPending: matches.filter((m) => m.status !== 'completed').length
			};
		} catch (err) {
			console.error('Failed to load stats:', err);
		}
	}
</script>

<div class="p-6">
	<div class="header mb-6 rounded-lg">
		<h1 class="header-title">Dashboard</h1>
		<a href="/events/new" class="btn btn-primary">
			<Plus size={18} />
			New Event
		</a>
	</div>

	{#if loading}
		<div class="flex items-center justify-center py-12">
			<div class="spinner"></div>
		</div>
	{:else if !activeEvent}
		<div class="card">
			<div class="empty-state">
				<Calendar size={48} class="mx-auto mb-4 opacity-50" />
				<h3 class="mb-2 text-lg font-medium">No Events</h3>
				<p class="mb-4 text-gray-400">Create your first event to get started</p>
				<a href="/events/new" class="btn btn-primary">
					<Plus size={18} />
					Create Event
				</a>
			</div>
		</div>
	{:else}
		<!-- Active Event Header -->
		<div class="card mb-6">
			<div class="card-body">
				<div class="flex items-start justify-between">
					<div>
						<div class="mb-1 flex items-center gap-2">
							<span
								class="badge"
								class:badge-success={activeEvent.status === 'active'}
								class:badge-gray={activeEvent.status === 'draft'}
								class:badge-info={activeEvent.status === 'completed'}
							>
								{activeEvent.status}
							</span>
						</div>
						<h2 class="mb-1 text-2xl font-bold">{activeEvent.name}</h2>
						<p class="text-gray-400">
							{activeEvent.venue || 'No venue set'}
							{#if activeEvent.start_date}
								• {new Date(activeEvent.start_date).toLocaleDateString()}
							{/if}
						</p>
					</div>
					<a href="/events/{activeEvent.id}" class="btn btn-secondary">
						Manage Event
						<ArrowRight size={16} />
					</a>
				</div>
			</div>
		</div>

		<!-- Stats Grid -->
		<div class="grid-4 mb-6">
			<div class="card">
				<div class="card-body">
					<div class="mb-2 flex items-center gap-3">
						<div class="rounded-lg bg-blue-500/20 p-2">
							<Users size={20} class="text-blue-400" />
						</div>
						<span class="text-gray-400">Total Bots</span>
					</div>
					<div class="text-3xl font-bold">{stats.totalBots}</div>
				</div>
			</div>

			<div class="card">
				<div class="card-body">
					<div class="mb-2 flex items-center gap-3">
						<div class="rounded-lg bg-green-500/20 p-2">
							<CheckCircle size={20} class="text-green-400" />
						</div>
						<span class="text-gray-400">Checked In</span>
					</div>
					<div class="text-3xl font-bold">{stats.checkedIn}</div>
				</div>
			</div>

			<div class="card">
				<div class="card-body">
					<div class="mb-2 flex items-center gap-3">
						<div class="rounded-lg bg-purple-500/20 p-2">
							<Play size={20} class="text-purple-400" />
						</div>
						<span class="text-gray-400">Matches Done</span>
					</div>
					<div class="text-3xl font-bold">{stats.matchesCompleted}</div>
				</div>
			</div>

			<div class="card">
				<div class="card-body">
					<div class="mb-2 flex items-center gap-3">
						<div class="rounded-lg bg-amber-500/20 p-2">
							<AlertCircle size={20} class="text-amber-400" />
						</div>
						<span class="text-gray-400">Matches Pending</span>
					</div>
					<div class="text-3xl font-bold">{stats.matchesPending}</div>
				</div>
			</div>
		</div>

		<!-- Quick Actions -->
		<div class="grid-3">
			<a href="/checkin?event={activeEvent.id}" class="card transition-colors hover:border-blue-500">
				<div class="card-body">
					<div class="mb-3 flex items-center gap-3">
						<div class="rounded-lg bg-green-500/20 p-3">
							<CheckCircle size={24} class="text-green-400" />
						</div>
						<div>
							<h3 class="font-semibold">Check-In</h3>
							<p class="text-sm text-gray-400">Safety checks & weigh-ins</p>
						</div>
					</div>
					<div class="text-sm text-blue-400">
						{stats.checkedIn} / {stats.totalBots} checked in →
					</div>
				</div>
			</a>

			<a href="/brackets?event={activeEvent.id}" class="card transition-colors hover:border-blue-500">
				<div class="card-body">
					<div class="mb-3 flex items-center gap-3">
						<div class="rounded-lg bg-purple-500/20 p-3">
							<GitBranch size={24} class="text-purple-400" />
						</div>
						<div>
							<h3 class="font-semibold">Brackets</h3>
							<p class="text-sm text-gray-400">Manage tournament brackets</p>
						</div>
					</div>
					<div class="text-sm text-blue-400">View brackets →</div>
				</div>
			</a>

			<a href="/matches?event={activeEvent.id}" class="card transition-colors hover:border-blue-500">
				<div class="card-body">
					<div class="mb-3 flex items-center gap-3">
						<div class="rounded-lg bg-amber-500/20 p-3">
							<Play size={24} class="text-amber-400" />
						</div>
						<div>
							<h3 class="font-semibold">Match Control</h3>
							<p class="text-sm text-gray-400">Run matches & timer</p>
						</div>
					</div>
					<div class="text-sm text-blue-400">Open match control →</div>
				</div>
			</a>
		</div>

		<!-- Recent Events -->
		{#if events.length > 1}
			<div class="card mt-6">
				<div class="card-header">
					<h3 class="font-semibold">All Events</h3>
					<a href="/events" class="btn btn-sm btn-secondary">View All</a>
				</div>
				<div class="overflow-x-auto">
					<table class="table">
						<thead>
							<tr>
								<th>Event</th>
								<th>Venue</th>
								<th>Date</th>
								<th>Status</th>
								<th></th>
							</tr>
						</thead>
						<tbody>
							{#each events.slice(0, 5) as event}
								<tr>
									<td class="font-medium">{event.name}</td>
									<td class="text-gray-400">{event.venue || '-'}</td>
									<td class="text-gray-400">
										{event.start_date ? new Date(event.start_date).toLocaleDateString() : '-'}
									</td>
									<td>
										<span
											class="badge"
											class:badge-success={event.status === 'active'}
											class:badge-gray={event.status === 'draft'}
											class:badge-info={event.status === 'completed'}
										>
											{event.status}
										</span>
									</td>
									<td>
										<a href="/events/{event.id}" class="btn btn-sm btn-secondary">Manage</a>
									</td>
								</tr>
							{/each}
						</tbody>
					</table>
				</div>
			</div>
		{/if}
	{/if}
</div>
