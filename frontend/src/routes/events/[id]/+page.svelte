<script lang="ts">
	import { page } from '$app/stores';
	import { onMount } from 'svelte';
	import { api, type Event, type WeightClass, type BotWithDetails } from '$lib/api';
	import {
		ArrowLeft,
		Edit,
		Plus,
		Users,
		Scale,
		GitBranch,
		Upload,
		Download,
		Trash2,
		Settings
	} from 'lucide-svelte';

	let event = $state<Event | null>(null);
	let weightClasses = $state<WeightClass[]>([]);
	let bots = $state<BotWithDetails[]>([]);
	let loading = $state(true);
	let showWeightClassModal = $state(false);
	let editingWeightClass = $state<WeightClass | null>(null);
	let wcName = $state('');
	let wcMinWeight = $state(0);
	let wcMaxWeight = $state(0);

	const eventId = $derived($page.params.id);

	onMount(async () => {
		await loadData();
	});

	async function loadData() {
		if (!eventId) return;
		try {
			const [eventData, wcData, botsData] = await Promise.all([
				api.getEvent(eventId),
				api.getWeightClasses(eventId),
				api.getBots({ eventId })
			]);
			event = eventData;
			weightClasses = wcData;
			bots = botsData;
		} catch (err) {
			console.error('Failed to load event:', err);
		} finally {
			loading = false;
		}
	}

	function openWeightClassModal(wc?: WeightClass) {
		if (wc) {
			editingWeightClass = wc;
			wcName = wc.name;
			wcMinWeight = wc.min_weight;
			wcMaxWeight = wc.max_weight;
		} else {
			editingWeightClass = null;
			wcName = '';
			wcMinWeight = 0;
			wcMaxWeight = 0;
		}
		showWeightClassModal = true;
	}

	async function saveWeightClass() {
		try {
			if (editingWeightClass) {
				await api.updateWeightClass(editingWeightClass.id, {
					name: wcName,
					min_weight: wcMinWeight,
					max_weight: wcMaxWeight
				});
			} else {
				await api.createWeightClass({
					event_id: eventId,
					name: wcName,
					min_weight: wcMinWeight,
					max_weight: wcMaxWeight
				});
			}
			await loadData();
			showWeightClassModal = false;
		} catch (err) {
			console.error('Failed to save weight class:', err);
		}
	}

	async function deleteWeightClass(wc: WeightClass) {
		if (!confirm(`Delete weight class "${wc.name}"?`)) return;
		try {
			await api.deleteWeightClass(wc.id);
			weightClasses = weightClasses.filter((w) => w.id !== wc.id);
		} catch (err) {
			console.error('Failed to delete weight class:', err);
		}
	}

	function getBotsInClass(wcId: string) {
		return bots.filter((b) => b.weight_class_id === wcId);
	}

	async function handleExport() {
		if (!eventId) return;
		try {
			const blob = await api.exportEvent(eventId);
			const url = URL.createObjectURL(blob);
			const a = document.createElement('a');
			a.href = url;
			a.download = `${event?.name || 'event'}-export.csv`;
			a.click();
			URL.revokeObjectURL(url);
		} catch (err) {
			console.error('Failed to export:', err);
		}
	}
</script>

<div class="p-6">
	{#if loading}
		<div class="flex items-center justify-center py-12">
			<div class="spinner"></div>
		</div>
	{:else if !event}
		<div class="card">
			<div class="empty-state">
				<h3 class="mb-2 text-lg font-medium">Event Not Found</h3>
				<a href="/events" class="btn btn-primary">Back to Events</a>
			</div>
		</div>
	{:else}
		<div class="header mb-6">
			<div class="flex items-center gap-4">
				<a href="/events" class="btn btn-secondary p-2">
					<ArrowLeft size={18} />
				</a>
				<div>
					<h1 class="header-title">{event.name}</h1>
					<span
						class="badge"
						class:badge-success={event.status === 'active'}
						class:badge-gray={event.status === 'draft'}
						class:badge-info={event.status === 'completed'}
					>
						{event.status}
					</span>
				</div>
			</div>
			<div class="flex gap-2">
				<a href="/events/{eventId}/edit" class="btn btn-secondary">
					<Settings size={18} />
					Settings
				</a>
				<button class="btn btn-secondary" onclick={handleExport}>
					<Download size={18} />
					Export
				</button>
				<a href="/events/{eventId}/import" class="btn btn-secondary">
					<Upload size={18} />
					Import
				</a>
			</div>
		</div>

		<!-- Weight Classes -->
		<div class="card mb-6">
			<div class="card-header">
				<div class="flex items-center gap-2">
					<Scale size={20} />
					<h2 class="font-semibold">Weight Classes</h2>
				</div>
				<button class="btn btn-primary btn-sm" onclick={() => openWeightClassModal()}>
					<Plus size={16} />
					Add Class
				</button>
			</div>

			{#if weightClasses.length === 0}
				<div class="card-body">
					<div class="py-8 text-center text-gray-400">
						<Scale size={32} class="mx-auto mb-2 opacity-50" />
						<p>No weight classes defined</p>
						<button class="btn btn-primary mt-3" onclick={() => openWeightClassModal()}>
							<Plus size={16} />
							Add Weight Class
						</button>
					</div>
				</div>
			{:else}
				<div class="overflow-x-auto">
					<table class="table">
						<thead>
							<tr>
								<th>Name</th>
								<th>Weight Range</th>
								<th>Bots</th>
								<th></th>
							</tr>
						</thead>
						<tbody>
							{#each weightClasses as wc}
								<tr>
									<td class="font-medium">{wc.name}</td>
									<td class="text-gray-400">{wc.min_weight}g - {wc.max_weight}g</td>
									<td>
										<span class="badge badge-info">{getBotsInClass(wc.id).length} bots</span>
									</td>
									<td>
										<div class="flex justify-end gap-1">
											<a href="/brackets?event={eventId}&class={wc.id}" class="btn btn-sm btn-secondary">
												<GitBranch size={14} />
												Brackets
											</a>
											<button class="btn btn-sm btn-secondary" onclick={() => openWeightClassModal(wc)}>
												<Edit size={14} />
											</button>
											<button class="btn btn-sm btn-danger" onclick={() => deleteWeightClass(wc)}>
												<Trash2 size={14} />
											</button>
										</div>
									</td>
								</tr>
							{/each}
						</tbody>
					</table>
				</div>
			{/if}
		</div>

		<!-- Bots/Teams -->
		<div class="card">
			<div class="card-header">
				<div class="flex items-center gap-2">
					<Users size={20} />
					<h2 class="font-semibold">Registered Bots ({bots.length})</h2>
				</div>
				<a href="/events/{eventId}/bots/new" class="btn btn-primary btn-sm">
					<Plus size={16} />
					Add Bot
				</a>
			</div>

			{#if bots.length === 0}
				<div class="card-body">
					<div class="py-8 text-center text-gray-400">
						<Users size={32} class="mx-auto mb-2 opacity-50" />
						<p>No bots registered yet</p>
						<a href="/events/{eventId}/bots/new" class="btn btn-primary mt-3">
							<Plus size={16} />
							Register Bot
						</a>
					</div>
				</div>
			{:else}
				<div class="overflow-x-auto">
					<table class="table">
						<thead>
							<tr>
								<th>Bot Name</th>
								<th>Team</th>
								<th>Weight Class</th>
								<th>Weight</th>
								<th>Record</th>
								<th></th>
							</tr>
						</thead>
						<tbody>
							{#each bots as bot}
								<tr>
									<td class="font-medium">{bot.name}</td>
									<td class="text-gray-400">{bot.team_name || '-'}</td>
									<td>{bot.weight_class_name || '-'}</td>
									<td class="text-gray-400">{bot.check_in_status?.actual_weight || 0}g</td>
									<td>
										<span class="text-green-400">{bot.wins}W</span>
										<span class="text-gray-500">-</span>
										<span class="text-red-400">{bot.losses}L</span>
									</td>
									<td>
										<a href="/events/{eventId}/bots/{bot.id}" class="btn btn-sm btn-secondary">
											Edit
										</a>
									</td>
								</tr>
							{/each}
						</tbody>
					</table>
				</div>
			{/if}
		</div>
	{/if}
</div>

<!-- Weight Class Modal -->
{#if showWeightClassModal}
	<!-- svelte-ignore a11y_no_static_element_interactions a11y_interactive_supports_focus -->
	<div
		class="modal-overlay"
		role="dialog"
		aria-modal="true"
		tabindex="-1"
		onclick={() => (showWeightClassModal = false)}
		onkeydown={(e) => e.key === 'Escape' && (showWeightClassModal = false)}
	>
		<!-- svelte-ignore a11y_click_events_have_key_events a11y_no_noninteractive_element_interactions -->
		<div class="modal" onclick={(e) => e.stopPropagation()}>
			<div class="modal-header">
				<h3 class="text-lg font-semibold">
					{editingWeightClass ? 'Edit Weight Class' : 'Add Weight Class'}
				</h3>
			</div>
			<div class="modal-body">
				<div class="form-group">
					<label class="form-label" for="wcName">Name</label>
					<input
						type="text"
						id="wcName"
						class="form-input"
						placeholder="e.g., Antweight"
						bind:value={wcName}
					/>
				</div>
				<div class="grid-2">
					<div class="form-group">
						<label class="form-label" for="wcMinWeight">Min Weight (g)</label>
						<input
							type="number"
							id="wcMinWeight"
							class="form-input"
							bind:value={wcMinWeight}
						/>
					</div>
					<div class="form-group">
						<label class="form-label" for="wcMaxWeight">Max Weight (g)</label>
						<input
							type="number"
							id="wcMaxWeight"
							class="form-input"
							bind:value={wcMaxWeight}
						/>
					</div>
				</div>
			</div>
			<div class="modal-footer">
				<button class="btn btn-secondary" onclick={() => (showWeightClassModal = false)}>
					Cancel
				</button>
				<button class="btn btn-primary" onclick={saveWeightClass}>
					{editingWeightClass ? 'Save Changes' : 'Add Class'}
				</button>
			</div>
		</div>
	</div>
{/if}
