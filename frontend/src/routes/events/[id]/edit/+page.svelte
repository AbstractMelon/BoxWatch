<script lang="ts">
	import { page } from '$app/stores';
	import { goto } from '$app/navigation';
	import { onMount } from 'svelte';
	import { api, type Event as EventType } from '$lib/api';
	import { ArrowLeft, Save, Trash2 } from 'lucide-svelte';

	let event = $state<EventType | null>(null);
	let name = $state('');
	let venue = $state('');
	let startDate = $state('');
	let endDate = $state('');
	let status = $state<'draft' | 'active' | 'completed'>('draft');
	let loading = $state(true);
	let saving = $state(false);
	let error = $state('');

	const eventId = $derived($page.params.id);

	onMount(async () => {
		if (!eventId) return;
		try {
			event = await api.getEvent(eventId);
			if (event) {
				name = event.name;
				venue = event.venue || '';
				startDate = event.start_date?.split('T')[0] || '';
				endDate = event.end_date?.split('T')[0] || '';
				status = event.status;
			}
		} catch (err) {
			console.error('Failed to load event:', err);
		} finally {
			loading = false;
		}
	});

	async function handleSubmit(e: SubmitEvent) {
		e.preventDefault();
		if (!name.trim() || !eventId) {
			error = 'Event name is required';
			return;
		}

		saving = true;
		error = '';

		try {
			await api.updateEvent(eventId, {
				name: name.trim(),
				venue: venue.trim() || undefined,
				start_date: startDate ? `${startDate}T00:00:00Z` : undefined,
				end_date: endDate ? `${endDate}T23:59:59Z` : undefined,
				status
			});
			goto(`/events/${eventId}`);
		} catch (err) {
			console.error('Failed to update event:', err);
			error = 'Failed to update event';
		} finally {
			saving = false;
		}
	}

	async function handleDelete() {
		if (!eventId || !confirm('Are you sure you want to delete this event? This action cannot be undone.')) {
			return;
		}
		try {
			await api.deleteEvent(eventId);
			goto('/events');
		} catch (err) {
			console.error('Failed to delete event:', err);
			error = 'Failed to delete event';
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
				<a href="/events/{eventId}" class="btn btn-secondary p-2">
					<ArrowLeft size={18} />
				</a>
				<h1 class="header-title">Edit Event</h1>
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
							Delete Event
						</button>
					</div>
				</form>
			</div>
		</div>
	{/if}
</div>
