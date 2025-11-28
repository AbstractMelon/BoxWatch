<script lang="ts">
	import { page } from '$app/stores';
	import { goto } from '$app/navigation';
	import { onMount } from 'svelte';
	import { api, type WeightClass, type Team } from '$lib/api';
	import { ArrowLeft, Save } from 'lucide-svelte';

	let eventId = $derived($page.params.id);
	let weightClasses = $state<WeightClass[]>([]);
	let teams = $state<Team[]>([]);
	let loading = $state(true);
	let saving = $state(false);
	let error = $state('');

	// Form fields
	let botName = $state('');
	let teamId = $state('');
	let newTeamName = $state('');
	let weightClassId = $state('');
	let weight = $state(0);
	let wins = $state(0);
	let losses = $state(0);

	let showNewTeam = $state(false);

	onMount(async () => {
		try {
			const [wcData, teamsData] = await Promise.all([
				api.getWeightClasses(eventId),
				api.getTeams(eventId)
			]);
			weightClasses = wcData;
			teams = teamsData;
		} catch (err) {
			console.error('Failed to load data:', err);
		} finally {
			loading = false;
		}
	});

	async function handleSubmit(e: SubmitEvent) {
		e.preventDefault();
		if (!botName.trim()) {
			error = 'Bot name is required';
			return;
		}
		if (!weightClassId) {
			error = 'Weight class is required';
			return;
		}

		saving = true;
		error = '';

		try {
			let finalTeamId = teamId;

			// Create new team if needed
			if (showNewTeam && newTeamName.trim()) {
				const team = await api.createTeam({
					event_id: eventId,
					name: newTeamName.trim()
				});
				finalTeamId = team.id;
			}

			await api.createBot({
				event_id: eventId,
				team_id: finalTeamId || undefined,
				weight_class_id: weightClassId,
				name: botName.trim(),
				wins,
				losses
			});

			goto(`/events/${eventId}`);
		} catch (err) {
			console.error('Failed to create bot:', err);
			error = 'Failed to create bot';
		} finally {
			saving = false;
		}
	}
</script>

<div class="p-6">
	{#if loading}
		<div class="flex items-center justify-center py-12">
			<div class="spinner"></div>
		</div>
	{:else}
		<div class="header mb-6">
			<div class="flex items-center gap-4">
				<a href="/events/{eventId}" class="btn btn-secondary p-2">
					<ArrowLeft size={18} />
				</a>
				<h1 class="header-title">Register Bot</h1>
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
						<label class="form-label" for="weightClass">Weight Class *</label>
						<select id="weightClass" class="form-select" bind:value={weightClassId} required>
							<option value="">Select weight class...</option>
							{#each weightClasses as wc}
								<option value={wc.id}>{wc.name} ({wc.min_weight}g - {wc.max_weight}g)</option>
							{/each}
						</select>
					</div>

					<div class="form-group">
						<label class="form-label" for="weight">Weight (grams) *</label>
						<input
							type="number"
							id="weight"
							class="form-input"
							min="0"
							bind:value={weight}
							required
						/>
					</div>

					<div class="form-group">
						<div class="mb-2 flex items-center justify-between">
							<span class="form-label mb-0">Team</span>
							<button
								type="button"
								class="text-sm text-blue-400 hover:underline"
								onclick={() => (showNewTeam = !showNewTeam)}
							>
								{showNewTeam ? 'Select existing team' : 'Create new team'}
							</button>
						</div>

						{#if showNewTeam}
							<input
								type="text"
								id="newTeamName"
								class="form-input"
								placeholder="Enter team name"
								bind:value={newTeamName}
							/>
						{:else}
							<select id="teamId" class="form-select" bind:value={teamId}>
								<option value="">No team / Individual</option>
								{#each teams as team}
									<option value={team.id}>{team.name}</option>
								{/each}
							</select>
						{/if}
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

					<div class="mt-6 flex gap-3">
						<button type="submit" class="btn btn-primary" disabled={saving}>
							<Save size={18} />
							{saving ? 'Saving...' : 'Register Bot'}
						</button>
						<a href="/events/{eventId}" class="btn btn-secondary">Cancel</a>
					</div>
				</form>
			</div>
		</div>
	{/if}
</div>
