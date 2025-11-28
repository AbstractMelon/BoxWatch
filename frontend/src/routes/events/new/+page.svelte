<script lang="ts">
	import { goto } from '$app/navigation';
	import { api } from '$lib/api';
	import { ArrowLeft, Save } from 'lucide-svelte';

	let name = $state('');
	let venue = $state('');
	let startDate = $state('');
	let endDate = $state('');
	let status = $state<'draft' | 'active' | 'completed'>('draft');
	let saving = $state(false);
	let error = $state('');

	async function handleSubmit(e: Event) {
		e.preventDefault();
		if (!name.trim()) {
			error = 'Event name is required';
			return;
		}

		saving = true;
		error = '';

		try {
			const event = await api.createEvent({
				name: name.trim(),
				venue: venue.trim() || undefined,
				start_date: startDate ? `${startDate}T00:00:00Z` : undefined,
				end_date: endDate ? `${endDate}T23:59:59Z` : undefined,
				status
			});
			goto(`/events/${event.id}`);
		} catch (err) {
			console.error('Failed to create event:', err);
			error = 'Failed to create event';
		} finally {
			saving = false;
		}
	}
</script>

<div class="p-6">
	<div class="header mb-6">
		<div class="flex items-center gap-4">
			<a href="/events" class="btn btn-secondary p-2">
				<ArrowLeft size={18} />
			</a>
			<h1 class="header-title">New Event</h1>
		</div>
	</div>

	<div class="card max-w-2xl">
		<div class="card-body">
			<form onsubmit={handleSubmit}>
				{#if error}
					<div class="mb-4 rounded-lg bg-red-500/10 p-3 text-red-400">{error}</div>
				{/if}

				<div class="form-group">
					<label class="form-label" for="name">Event Name *</label>
					<input
						type="text"
						id="name"
						class="form-input"
						placeholder="e.g., Robot Rumble 2024"
						bind:value={name}
						required
					/>
				</div>

				<div class="form-group">
					<label class="form-label" for="venue">Venue</label>
					<input
						type="text"
						id="venue"
						class="form-input"
						placeholder="e.g., Convention Center"
						bind:value={venue}
					/>
				</div>

				<div class="grid-2">
					<div class="form-group">
						<label class="form-label" for="startDate">Start Date</label>
						<input type="date" id="startDate" class="form-input" bind:value={startDate} />
					</div>

					<div class="form-group">
						<label class="form-label" for="endDate">End Date</label>
						<input type="date" id="endDate" class="form-input" bind:value={endDate} />
					</div>
				</div>

				<div class="form-group">
					<label class="form-label" for="status">Status</label>
					<select id="status" class="form-select" bind:value={status}>
						<option value="draft">Draft</option>
						<option value="active">Active</option>
						<option value="completed">Completed</option>
					</select>
				</div>

				<div class="mt-6 flex gap-3">
					<button type="submit" class="btn btn-primary" disabled={saving}>
						<Save size={18} />
						{saving ? 'Creating...' : 'Create Event'}
					</button>
					<a href="/events" class="btn btn-secondary">Cancel</a>
				</div>
			</form>
		</div>
	</div>
</div>
