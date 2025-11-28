<script lang="ts">
	import '../app.css';
	import { page } from '$app/stores';
	import {
		Calendar,
		CheckCircle,
		GitBranch,
		Home,
		Layers,
		Monitor,
		Play,
		Users,
		Tv,
		Gavel
	} from 'lucide-svelte';

	interface NavItem {
		href: string;
		label: string;
		icon: typeof Home;
	}

	const navItems: NavItem[] = [
		{ href: '/', label: 'Dashboard', icon: Home },
		{ href: '/events', label: 'Events', icon: Calendar },
		{ href: '/checkin', label: 'Check-In', icon: CheckCircle },
		{ href: '/brackets', label: 'Brackets', icon: GitBranch },
		{ href: '/matches', label: 'Match Control', icon: Play },
		{ href: '/judging', label: 'Judging', icon: Gavel },
		{ href: '/schedule', label: 'Schedule', icon: Layers },
		{ href: '/pit-display', label: 'Pit Display', icon: Monitor },
		{ href: '/audience', label: 'Audience Display', icon: Users },
		{ href: '/overlay', label: 'Overlay', icon: Tv }
	];

	let { children } = $props();

	const isDisplayRoute = $derived(
		$page.url.pathname.startsWith('/overlay') ||
			$page.url.pathname.startsWith('/pit-display') ||
			$page.url.pathname.startsWith('/audience') ||
			$page.url.pathname.startsWith('/judge-panel')
	);
</script>

<svelte:head>
	<link rel="preconnect" href="https://fonts.googleapis.com" />
	<link rel="preconnect" href="https://fonts.gstatic.com" crossorigin="anonymous" />
	<link
		href="https://fonts.googleapis.com/css2?family=Inter:wght@300;400;500;600;700&display=swap"
		rel="stylesheet"
	/>
</svelte:head>

{#if isDisplayRoute}
	{@render children()}
{:else}
	<div class="flex min-h-screen">
		<aside class="sidebar">
			<div class="sidebar-header">
				<a href="/" class="flex items-center gap-2">
					<div
						class="flex h-8 w-8 items-center justify-center rounded-lg bg-blue-500 font-bold text-white"
					>
						B
					</div>
					<span class="text-lg font-bold">BoxWatch</span>
				</a>
			</div>
			<nav class="sidebar-nav">
				{#each navItems as item}
					<a
						href={item.href}
						class="sidebar-link"
						class:active={$page.url.pathname === item.href ||
							($page.url.pathname.startsWith(item.href) && item.href !== '/')}
					>
						<item.icon size={18} />
						<span>{item.label}</span>
					</a>
				{/each}
			</nav>
		</aside>

		<main class="main-content">
			{@render children()}
		</main>
	</div>
{/if}
