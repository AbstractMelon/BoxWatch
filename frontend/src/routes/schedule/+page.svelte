<script lang="ts">
	import { page } from '$app/stores';
	import { onMount } from 'svelte';
	import {
		api,
		type Event as EventType,
		type ScheduleItemWithDetails,
		type MatchWithDetails,
		createWebSocket,
		type WSMessage,
		formatTime
	} from '$lib/api';
	import {
		Calendar,
		Clock,
		Plus,
		Trash2,
		Play,
		Pause,
		CheckCircle,
		ArrowUp,
		ArrowDown,
		RefreshCw
	} from 'lucide-svelte';

	let events = $state<EventType[]>([]);
	let selectedEventId = $state('');
	let scheduleItems = $state<ScheduleItemWithDetails[]>([]);
	let matches = $state<MatchWithDetails[]>([]);
	let loading = $state(true);

	// Add match modal
	let showAddModal = $state(false);
	let selectedMatchId = $state('');

	const unscheduledMatches = $derived(
		matches.filter((m) => !scheduleItems.some((s) => s.match_id === m.id))
	);

	onMount(() => {
		let ws: ReturnType<typeof createWebSocket> | undefined;

		(async () => {
			const urlEventId = $page.url.searchParams.get('event');

			try {
				events = await api.getEvents();
				if (urlEventId) {
					selectedEventId = urlEventId;
				} else if (events.length > 0) {
					const activeEvent = events.find((e) => e.status === 'active');
					selectedEventId = activeEvent?.id || events[0].id;
				}

				if (selectedEventId) {
					await loadData();
				}
			} catch (err) {
				console.error('Failed to load:', err);
			} finally {
				loading = false;
			}

			ws = createWebSocket((msg: WSMessage) => {
				if (msg.type === 'schedule_update') {
					loadData();
				}
			});
		})();

		return () => ws?.close();
	});

	async function loadData() {
		if (!selectedEventId) return;
		try {
			const [scheduleData, matchesData] = await Promise.all([
				api.getSchedule(selectedEventId),
				api.getMatches({ eventId: selectedEventId })
			]);
			scheduleItems = scheduleData;
			matches = matchesData;
		} catch (err) {
			console.error('Failed to load schedule:', err);
		}
	}

	async function handleEventChange() {
		loading = true;
		scheduleItems = [];
		matches = [];
		await loadData();
		loading = false;
	}

	async function addMatchToSchedule() {
		if (!selectedEventId || !selectedMatchId) return;

		try {
			await api.addToSchedule({
				event_id: selectedEventId,
				match_id: selectedMatchId
			});
			await loadData();
			showAddModal = false;
			selectedMatchId = '';
		} catch (err) {
			console.error('Failed to add match:', err);
		}
	}

	async function deleteItem(item: ScheduleItemWithDetails) {
		if (!confirm('Remove this match from the schedule?')) return;
		try {
			await api.removeFromSchedule(item.id);
			scheduleItems = scheduleItems.filter((s) => s.id !== item.id);
		} catch (err) {
			console.error('Failed to delete item:', err);
		}
	}

	async function updateStatus(item: ScheduleItemWithDetails, status: string) {
		try {
			await api.setScheduleStatus(item.id, status);
			await loadData();
		} catch (err) {
			console.error('Failed to update status:', err);
		}
	}

	async function moveItem(item: ScheduleItemWithDetails, direction: 'up' | 'down') {
		const currentIdx = scheduleItems.findIndex((s) => s.id === item.id);
		const newIdx = direction === 'up' ? currentIdx - 1 : currentIdx + 1;

		if (newIdx < 0 || newIdx >= scheduleItems.length) return;

		try {
			// Build new order for all items
			const newOrder = [...scheduleItems];
			const [removed] = newOrder.splice(currentIdx, 1);
			newOrder.splice(newIdx, 0, removed);
			
			const items = newOrder.map((s, idx) => ({ id: s.id, sort_order: idx }));
			await api.reorderSchedule(items);
			await loadData();
		} catch (err) {
			console.error('Failed to reorder:', err);
		}
	}

	async function generateSchedule() {
		if (!selectedEventId) return;
		if (!confirm('This will generate a schedule from all pending matches. Continue?')) return;
		
		try {
			await api.generateSchedule(selectedEventId);
			await loadData();
		} catch (err) {
			console.error('Failed to generate schedule:', err);
		}
	}

	function getItemTitle(item: ScheduleItemWithDetails): string {
		if (item.match) {
			return `${item.match.bot1_name || 'TBD'} vs ${item.match.bot2_name || 'TBD'}`;
		}
		return 'Match';
	}
</script>

<div class="p-6">
	<div class="header mb-6">
		<h1 class="header-title">Schedule</h1>
		<div class="flex items-center gap-3">
			<select class="form-select" bind:value={selectedEventId} onchange={handleEventChange}>
				<option value="">Select Event</option>
				{#each events as event}
					<option value={event.id}>{event.name}</option>
				{/each}
			</select>
			{#if selectedEventId}
				<button class="btn btn-secondary" onclick={generateSchedule}>
					<RefreshCw size={18} />
					Auto Generate
				</button>
				<button class="btn btn-primary" onclick={() => (showAddModal = true)}>
					<Plus size={18} />
					Add Match
				</button>
			{/if}
		</div>
	</div>

	{#if loading}
		<div class="flex items-center justify-center py-12">
			<div class="spinner"></div>
		</div>
	{:else if !selectedEventId}
		<div class="card">
			<div class="empty-state">
				<Calendar size={48} class="mx-auto mb-4 opacity-50" />
				<h3 class="mb-2 text-lg font-medium">Select an Event</h3>
				<p class="text-gray-400">Choose an event to manage its schedule</p>
			</div>
		</div>
	{:else if scheduleItems.length === 0}
		<div class="card">
			<div class="empty-state">
				<Calendar size={48} class="mx-auto mb-4 opacity-50" />
				<h3 class="mb-2 text-lg font-medium">No Schedule Items</h3>
				<p class="mb-4 text-gray-400">Add matches to the schedule or generate from brackets</p>
				<div class="flex gap-2">
					<button class="btn btn-secondary" onclick={generateSchedule}>
						<RefreshCw size={18} />
						Auto Generate
					</button>
					<button class="btn btn-primary" onclick={() => (showAddModal = true)}>
						<Plus size={18} />
						Add Match
					</button>
				</div>
			</div>
		</div>
	{:else}
		<div class="card">
			<div class="card-header">
				<h2 class="font-semibold">Event Schedule</h2>
				<span class="text-gray-400">{scheduleItems.length} items</span>
			</div>
			<div class="divide-y divide-gray-700">
				{#each scheduleItems as item, idx}
					<div
						class="flex items-center gap-4 p-4 {item.status === 'in_progress' ? 'bg-blue-500/10' : ''}"
						class:opacity-50={item.status === 'completed'}
					>
						<div class="flex flex-col gap-1">
							<button
								class="text-gray-500 hover:text-white disabled:opacity-25"
								disabled={idx === 0}
								onclick={() => moveItem(item, 'up')}
							>
								<ArrowUp size={16} />
							</button>
							<button
								class="text-gray-500 hover:text-white disabled:opacity-25"
								disabled={idx === scheduleItems.length - 1}
								onclick={() => moveItem(item, 'down')}
							>
								<ArrowDown size={16} />
							</button>
						</div>

						<div class="flex h-10 w-10 items-center justify-center rounded-lg bg-blue-500/20">
							<Play size={20} class="text-blue-400" />
						</div>

						<div class="flex-1">
							<div class="font-medium">{getItemTitle(item)}</div>
							<div class="flex items-center gap-3 text-sm text-gray-400">
								{#if item.match}
									<span>{item.match.weight_class_name}</span>
									<span>Round {item.match.round}</span>
									<span>Match #{item.match.match_number}</span>
								{/if}
								{#if item.estimated_time}
									<span class="flex items-center gap-1">
										<Clock size={12} />
										{new Date(item.estimated_time).toLocaleTimeString([], {
											hour: '2-digit',
											minute: '2-digit'
										})}
									</span>
								{/if}
							</div>
						</div>

						<div class="flex items-center gap-2">
							<span
								class="badge"
								class:badge-gray={item.status === 'queued'}
								class:badge-warning={item.status === 'on_deck'}
								class:badge-info={item.status === 'in_progress'}
								class:badge-success={item.status === 'completed'}
								class:badge-danger={item.status === 'skipped'}
							>
								{item.status.replace('_', ' ')}
							</span>

							{#if item.status === 'queued'}
								<button
									class="btn btn-sm btn-warning"
									onclick={() => updateStatus(item, 'on_deck')}
									title="Set On Deck"
								>
									<Clock size={14} />
								</button>
							{:else if item.status === 'on_deck'}
								<button
									class="btn btn-sm btn-primary"
									onclick={() => updateStatus(item, 'in_progress')}
									title="Start"
								>
									<Play size={14} />
								</button>
							{:else if item.status === 'in_progress'}
								<button
									class="btn btn-sm btn-success"
									onclick={() => updateStatus(item, 'completed')}
									title="Complete"
								>
									<CheckCircle size={14} />
								</button>
							{/if}

							<button class="btn btn-sm btn-danger" onclick={() => deleteItem(item)}>
								<Trash2 size={14} />
							</button>
						</div>
					</div>
				{/each}
			</div>
		</div>
	{/if}
</div>

<!-- Add Match Modal -->
{#if showAddModal}
	<!-- svelte-ignore a11y_no_static_element_interactions a11y_interactive_supports_focus -->
	<div
		class="modal-overlay"
		role="dialog"
		aria-modal="true"
		tabindex="-1"
		onclick={() => (showAddModal = false)}
		onkeydown={(e) => e.key === 'Escape' && (showAddModal = false)}
	>
		<!-- svelte-ignore a11y_click_events_have_key_events a11y_no_noninteractive_element_interactions -->
		<div class="modal" onclick={(e) => e.stopPropagation()}>
			<div class="modal-header">
				<h3 class="text-lg font-semibold">Add Match to Schedule</h3>
			</div>
			<div class="modal-body">
				{#if unscheduledMatches.length === 0}
					<div class="py-4 text-center text-gray-400">
						All matches are already scheduled
					</div>
				{:else}
					<div class="form-group">
						<label class="form-label" for="matchSelect">Select Match</label>
						<select id="matchSelect" class="form-select" bind:value={selectedMatchId}>
							<option value="">Choose a match...</option>
							{#each unscheduledMatches as match}
								<option value={match.id}>
									#{match.match_number}: {match.bot1_name || 'TBD'} vs {match.bot2_name || 'TBD'} ({match.weight_class_name})
								</option>
							{/each}
						</select>
					</div>
				{/if}
			</div>
			<div class="modal-footer">
				<button class="btn btn-secondary" onclick={() => (showAddModal = false)}>Cancel</button>
				<button 
					class="btn btn-primary" 
					onclick={addMatchToSchedule}
					disabled={!selectedMatchId}
				>
					Add to Schedule
				</button>
			</div>
		</div>
	</div>
{/if}
