<script lang="ts">
	import { page } from '$app/stores';
	import { goto } from '$app/navigation';
	import { onMount } from 'svelte';
	import { api, type BotWithDetails, type WeightClass, type Team } from '$lib/api';
	import { ArrowLeft, Save, Trash2 } from 'lucide-svelte';

	let eventId = $derived($page.params.id);
	let botId = $derived($page.params.botId);

	let bot = $state<BotWithDetails | null>(null);
	let weightClasses = $state<WeightClass[]>([]);
	let teams = $state<Team[]>([]);
	let loading = $state(true);
	let saving = $state(false);
	let error = $state('');

	// Form fields
	let botName = $state('');
	let teamId = $state('');
	let weightClassId = $state('');
	let wins = $state(0);
	let losses = $state(0);

	onMount(async () => {
		if (!eventId || !botId) return;
		try {
			const [botData, wcData, teamsData] = await Promise.all([
				api.getBot(botId),
				api.getWeightClasses(eventId),
				api.getTeams(eventId)
			]);
			bot = botData;
			weightClasses = wcData;
			teams = teamsData;

			// Populate form
			botName = bot.name;
			teamId = bot.team_id || '';
			weightClassId = bot.weight_class_id || '';
			wins = bot.wins;
			losses = bot.losses;
		} catch (err) {
			console.error('Failed to load data:', err);
		} finally {
			loading = false;
		}
	});

	async function handleSubmit(e: SubmitEvent) {
		e.preventDefault();
		if (!botName.trim() || !botId) {
			error = 'Bot name is required';
			return;
		}

		saving = true;
		error = '';

		try {
			await api.updateBot(botId, {
				name: botName.trim(),
				team_id: teamId || undefined,
				weight_class_id: weightClassId || undefined,
				wins,
				losses
			});
			goto(`/events/${eventId}`);
		} catch (err) {
			console.error('Failed to update bot:', err);
			error = 'Failed to update bot';
		} finally {
			saving = false;
		}
	}

	async function handleDelete() {
		if (!botId || !confirm('Are you sure you want to delete this bot?')) return;

		try {
			await api.deleteBot(botId);
			goto(`/events/${eventId}`);
		} catch (err) {
			console.error('Failed to delete bot:', err);
			error = 'Failed to delete bot';
		}
	}
</script>

<div class="p-6">
	{#if loading}
		<div class="flex items-center justify-center py-12">
			<div class="spinner"></div>
		</div>
	{:else if !bot}
		<div class="card">
			<div class="empty-state">
				<h3 class="mb-2 text-lg font-medium">Bot Not Found</h3>
				<a href="/events/{eventId}" class="btn btn-primary">Back to Event</a>
			</div>
		</div>
	{:else}
		<div class="header mb-6">
			<div class="flex items-center gap-4">
				<a href="/events/{eventId}" class="btn btn-secondary p-2">
					<ArrowLeft size={18} />
				</a>
				<h1 class="header-title">Edit Bot</h1>
			</div>
		</div>

		<div class="card max-w-2xl">
			<div class="card-body">
				<form onsubmit={handleSubmit}>
					{#if error}
						<div class="mb-4 rounded-lg bg-red-500/10 p-3 text-red-400">{error}</div>
					{/if}

					<div class="form-group">
						<label class="form-label" for="botName">Bot Name *</label>
						<input
							type="text"
							id="botName"
							class="form-input"
							placeholder="e.g., Destroyer 3000"
							bind:value={botName}
							required
						/>
					</div>

					<div class="form-group">
						<label class="form-label" for="weightClass">Weight Class</label>
						<select id="weightClass" class="form-select" bind:value={weightClassId}>
							<option value="">Select weight class...</option>
							{#each weightClasses as wc}
								<option value={wc.id}>{wc.name} ({wc.min_weight}g - {wc.max_weight}g)</option>
							{/each}
						</select>
					</div>

					<div class="form-group">
						<label class="form-label" for="team">Team</label>
						<select id="team" class="form-select" bind:value={teamId}>
							<option value="">No team / Individual</option>
							{#each teams as team}
								<option value={team.id}>{team.name}</option>
							{/each}
						</select>
					</div>

					<div class="grid-2">
						<div class="form-group">
							<label class="form-label" for="wins">Wins</label>
							<input type="number" id="wins" class="form-input" min="0" bind:value={wins} />
						</div>
						<div class="form-group">
							<label class="form-label" for="losses">Losses</label>
							<input type="number" id="losses" class="form-input" min="0" bind:value={losses} />
						</div>
					</div>

					<div class="mt-6 flex justify-between">
						<div class="flex gap-3">
							<button type="submit" class="btn btn-primary" disabled={saving}>
								<Save size={18} />
								{saving ? 'Saving...' : 'Save Changes'}
							</button>
							<a href="/events/{eventId}" class="btn btn-secondary">Cancel</a>
						</div>
						<button type="button" class="btn btn-danger" onclick={handleDelete}>
							<Trash2 size={18} />
							Delete Bot
						</button>
					</div>
				</form>
			</div>
		</div>
	{/if}
</div>
