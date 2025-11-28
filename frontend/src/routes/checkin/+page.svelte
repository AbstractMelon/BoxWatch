<script lang="ts">
	import { page } from '$app/stores';
	import { onMount } from 'svelte';
	import {
		api,
		type Event as EventType,
		type WeightClass,
		type BotWithDetails,
		type CheckIn,
		type CheckInWithBot,
		createWebSocket,
		type WSMessage
	} from '$lib/api';
	import { CheckCircle, XCircle, Scale, AlertTriangle, Search, Filter } from 'lucide-svelte';

	let events = $state<EventType[]>([]);
	let selectedEventId = $state('');
	let weightClasses = $state<WeightClass[]>([]);
	let selectedClassId = $state('');
	let bots = $state<BotWithDetails[]>([]);
	let checkIns = $state<CheckInWithBot[]>([]);
	let loading = $state(true);
	let searchQuery = $state('');

	const filteredBots = $derived(() => {
		let filtered = bots;
		if (selectedClassId) {
			filtered = filtered.filter((b) => b.weight_class_id === selectedClassId);
		}
		if (searchQuery) {
			const q = searchQuery.toLowerCase();
			filtered = filtered.filter(
				(b) =>
					b.name.toLowerCase().includes(q) ||
					b.team_name?.toLowerCase().includes(q)
			);
		}
		return filtered;
	});

	onMount(() => {
		const urlEventId = $page.url.searchParams.get('event');

		(async () => {
			try {
				events = await api.getEvents();
				if (urlEventId) {
					selectedEventId = urlEventId;
				} else if (events.length > 0) {
					const activeEvent = events.find((e) => e.status === 'active');
					selectedEventId = activeEvent?.id || events[0].id;
				}
				await loadEventData();
			} catch (err) {
				console.error('Failed to load events:', err);
			} finally {
				loading = false;
			}
		})();

		const ws = createWebSocket((msg: WSMessage) => {
			if (msg.type === 'checkin_update') {
				loadCheckIns();
			}
		});

		return () => ws.close();
	});

	async function loadEventData() {
		if (!selectedEventId) return;
		try {
			const [wcData, botsData] = await Promise.all([
				api.getWeightClasses(selectedEventId),
				api.getBots({ eventId: selectedEventId })
			]);
			weightClasses = wcData;
			bots = botsData;
			await loadCheckIns();
		} catch (err) {
			console.error('Failed to load event data:', err);
		}
	}

	async function loadCheckIns() {
		if (!selectedEventId) return;
		try {
			checkIns = await api.getCheckIns(selectedEventId);
		} catch (err) {
			console.error('Failed to load check-ins:', err);
		}
	}

    function getCheckIn(botId: string): CheckInWithBot | undefined {
        return checkIns.find((c) => c.bot_id === botId);
    }

    async function updateCheckIn(botId: string, field: string, value: boolean) {
        const existing = getCheckIn(botId);
        try {
            // Always use updateCheckIn with bot_id - backend handles create/update
            await api.updateCheckIn(botId, {
                weapon_lock: existing?.weapon_lock ?? false,
                failsafe_test: existing?.failsafe_test ?? false,
                link_test: existing?.link_test ?? false,
                weight_ok: existing?.weight_ok ?? false,
                actual_weight: existing?.actual_weight ?? 0,
                compliance_notes: existing?.compliance_notes ?? '',
                [field]: value
            });
            await loadCheckIns();
        } catch (err) {
            console.error('Failed to update check-in:', err);
        }
    }	async function handleEventChange() {
		loading = true;
		selectedClassId = '';
		await loadEventData();
		loading = false;
	}

	function getStatusIcon(checkIn: CheckInWithBot | undefined) {
		if (!checkIn) return 'none';
		if (checkIn.is_eligible) return 'eligible';
		if (checkIn.weight_ok || checkIn.weapon_lock || checkIn.failsafe_test || checkIn.link_test) return 'partial';
		return 'none';
	}
</script>

<div class="p-6">
	<div class="header mb-6">
		<h1 class="header-title">Check-In</h1>
		<div class="flex items-center gap-3">
			<select
				class="form-select"
				bind:value={selectedEventId}
				onchange={handleEventChange}
			>
				<option value="">Select Event</option>
				{#each events as event}
					<option value={event.id}>{event.name}</option>
				{/each}
			</select>
		</div>
	</div>

	{#if loading}
		<div class="flex items-center justify-center py-12">
			<div class="spinner"></div>
		</div>
	{:else if !selectedEventId}
		<div class="card">
			<div class="empty-state">
				<CheckCircle size={48} class="mx-auto mb-4 opacity-50" />
				<h3 class="mb-2 text-lg font-medium">Select an Event</h3>
				<p class="text-gray-400">Choose an event to begin check-in</p>
			</div>
		</div>
	{:else}
		<!-- Stats -->
		<div class="grid-4 mb-6">
			<div class="card">
				<div class="card-body">
					<div class="text-sm text-gray-400">Total Bots</div>
					<div class="text-2xl font-bold">{bots.length}</div>
				</div>
			</div>
			<div class="card">
				<div class="card-body">
					<div class="text-sm text-gray-400">Weight OK</div>
					<div class="text-2xl font-bold text-blue-400">
						{checkIns.filter((c) => c.weight_ok).length}
					</div>
				</div>
			</div>
			<div class="card">
				<div class="card-body">
					<div class="text-sm text-gray-400">Safety Passed</div>
					<div class="text-2xl font-bold text-amber-400">
						{checkIns.filter((c) => c.weapon_lock && c.failsafe_test && c.link_test).length}
					</div>
				</div>
			</div>
			<div class="card">
				<div class="card-body">
					<div class="text-sm text-gray-400">Eligible to Fight</div>
					<div class="text-2xl font-bold text-green-400">
						{checkIns.filter((c) => c.is_eligible).length}
					</div>
				</div>
			</div>
		</div>

		<!-- Filters -->
		<div class="card mb-6">
			<div class="card-body">
				<div class="flex flex-wrap items-center gap-4">
					<div class="flex items-center gap-2">
						<Filter size={18} class="text-gray-400" />
						<select class="form-select" bind:value={selectedClassId}>
							<option value="">All Weight Classes</option>
							{#each weightClasses as wc}
								<option value={wc.id}>{wc.name}</option>
							{/each}
						</select>
					</div>
					<div class="relative flex-1">
						<Search size={18} class="absolute top-1/2 left-3 -translate-y-1/2 text-gray-400" />
						<input
							type="text"
							class="form-input pl-10"
							placeholder="Search bots or teams..."
							bind:value={searchQuery}
						/>
					</div>
				</div>
			</div>
		</div>

		<!-- Bots List -->
		<div class="card">
			<div class="overflow-x-auto">
				<table class="table">
					<thead>
						<tr>
							<th>Status</th>
							<th>Bot</th>
							<th>Team</th>
							<th>Weight Class</th>
							<th>Weight</th>
							<th class="text-center">Weight OK</th>
							<th class="text-center">Weapon Lock</th>
							<th class="text-center">Failsafe</th>
							<th class="text-center">Link Test</th>
							<th class="text-center">Eligible</th>
						</tr>
					</thead>
					<tbody>
						{#each filteredBots() as bot}
							{@const checkIn = getCheckIn(bot.id)}
							{@const status = getStatusIcon(checkIn)}
							<tr>
								<td>
									{#if status === 'eligible'}
										<CheckCircle size={20} class="text-green-400" />
									{:else if status === 'partial'}
										<AlertTriangle size={20} class="text-amber-400" />
									{:else}
										<XCircle size={20} class="text-gray-500" />
									{/if}
								</td>
								<td class="font-medium">{bot.name}</td>
								<td class="text-gray-400">{bot.team_name || '-'}</td>
								<td>{bot.weight_class_name || '-'}</td>
								<td>
									<div class="flex items-center gap-1">
										<Scale size={14} class="text-gray-400" />
										{bot.check_in_status?.actual_weight || 0}g
									</div>
								</td>
								<td class="text-center">
									<button
										class="toggle-btn"
										class:toggle-btn-active={checkIn?.weight_ok}
										onclick={() => updateCheckIn(bot.id, 'weight_ok', !checkIn?.weight_ok)}
									>
										{#if checkIn?.weight_ok}
											<CheckCircle size={20} />
										{:else}
											<XCircle size={20} />
										{/if}
									</button>
								</td>
								<td class="text-center">
									<button
										class="toggle-btn"
										class:toggle-btn-active={checkIn?.weapon_lock}
										onclick={() => updateCheckIn(bot.id, 'weapon_lock', !checkIn?.weapon_lock)}
									>
										{#if checkIn?.weapon_lock}
											<CheckCircle size={20} />
										{:else}
											<XCircle size={20} />
										{/if}
									</button>
								</td>
								<td class="text-center">
									<button
										class="toggle-btn"
										class:toggle-btn-active={checkIn?.failsafe_test}
										onclick={() => updateCheckIn(bot.id, 'failsafe_test', !checkIn?.failsafe_test)}
									>
										{#if checkIn?.failsafe_test}
											<CheckCircle size={20} />
										{:else}
											<XCircle size={20} />
										{/if}
									</button>
								</td>
								<td class="text-center">
									<button
										class="toggle-btn"
										class:toggle-btn-active={checkIn?.link_test}
										onclick={() => updateCheckIn(bot.id, 'link_test', !checkIn?.link_test)}
									>
										{#if checkIn?.link_test}
											<CheckCircle size={20} />
										{:else}
											<XCircle size={20} />
										{/if}
									</button>
								</td>
								<td class="text-center">
									{#if checkIn?.is_eligible}
										<span class="badge badge-success">Eligible</span>
									{:else}
										<span class="badge badge-gray">Not Ready</span>
									{/if}
								</td>
							</tr>
						{/each}
					</tbody>
				</table>
			</div>

			{#if filteredBots().length === 0}
				<div class="empty-state py-8">
					<p class="text-gray-400">No bots found</p>
				</div>
			{/if}
		</div>
	{/if}
</div>

<style>
	.toggle-btn {
		display: inline-flex;
		align-items: center;
		justify-content: center;
		width: 2.5rem;
		height: 2.5rem;
		border-radius: 0.5rem;
		color: var(--gray-500);
		background: var(--gray-800);
		border: 1px solid var(--gray-700);
		cursor: pointer;
		transition: all 0.15s;
	}

	.toggle-btn:hover {
		background: var(--gray-700);
	}

	.toggle-btn-active {
		color: var(--green-400);
		background: rgba(74, 222, 128, 0.1);
		border-color: var(--green-400);
	}
</style>
