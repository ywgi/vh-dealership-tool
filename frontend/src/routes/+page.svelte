<script lang="ts">
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { auth } from '$lib/auth.svelte';
	import { Button } from '$lib/components/ui/button';
	import * as Card from '$lib/components/ui/card';
	import { toggleMode } from 'mode-watcher';
	import { Sun, Moon } from 'lucide-svelte';

	$effect(() => {
		if (!auth.loading && !auth.user) {
			goto(resolve('/login'));
		}
	});

	async function handleLogout() {
		await auth.logout();
		goto(resolve('/login'));
	}
</script>

{#if auth.loading}
	<div class="flex min-h-screen items-center justify-center">
		<p class="text-muted-foreground">Loading…</p>
	</div>
{:else if auth.user}
	<div class="min-h-screen p-8">
		<div class="mx-auto max-w-2xl space-y-4">
			<div class="flex justify-end gap-2">
				<Button variant="outline" size="icon" onclick={toggleMode}>
					<Sun class="h-4 w-4 dark:hidden" />
					<Moon class="hidden h-4 w-4 dark:block" />
				</Button>
				<Button variant="outline" onclick={handleLogout}>Log out</Button>
			</div>

			<Card.Root>
				<Card.Header>
					<Card.Title>Welcome, {auth.user.first_name} {auth.user.last_name}</Card.Title>
					<Card.Description>{auth.user.email}</Card.Description>
				</Card.Header>
				<Card.Content>
					<p class="text-sm">
						Role: <span class="font-medium">{auth.user.role}</span>
					</p>
				</Card.Content>
			</Card.Root>
		</div>
	</div>
{/if}