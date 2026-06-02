<script lang="ts">
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { auth } from '$lib/auth.svelte';
	import { Button } from '$lib/components/ui/button';
	import { Input } from '$lib/components/ui/input';
	import { Label } from '$lib/components/ui/label';
	import * as Card from '$lib/components/ui/card';
	import vhLogoBlack from '$lib/assets/vh-logo-bow.png'
	import vhLogoWhite from '$lib/assets/vh-logo.png'

	let email = $state('');
	let password = $state('');
	let error = $state('');
	let submitting = $state(false);

	$effect(() => {
		if (!auth.loading && auth.user) {
			goto(resolve('/'));
		}
	});

	async function handleSubmit(e: Event) {
		e.preventDefault();
		error = '';
		submitting = true;
		const ok = await auth.login(email, password);
		submitting = false;
		if (ok) {
			goto(resolve('/'));
		} else {
			error = 'Invalid email or password';
		}
	}
</script>

<div class="flex flex-col space-y-10 min-h-screen items-center justify-center p-4">
	<img src={vhLogoBlack} alt="Ver Hoef Logo" class="block dark:hidden" />
	<img src={vhLogoWhite} alt="Ver Hoef Logo" class="hidden dark:block" />
	<Card.Root class="w-full max-w-sm">
		<Card.Header>
			<Card.Title>Log in</Card.Title>
			<Card.Description>Sign in to your dealership account</Card.Description>
		</Card.Header>
		<Card.Content>
			<form onsubmit={handleSubmit} class="space-y-4">
				<div class="space-y-2">
					<Label for="email">Email</Label>
					<Input
						id="email"
						type="email"
						bind:value={email}
						required
						autocomplete="email"
					/>
				</div>
				<div class="space-y-2">
					<Label for="password">Password</Label>
					<Input
						id="password"
						type="password"
						bind:value={password}
						required
						autocomplete="current-password"
					/>
				</div>
				{#if error}
					<p class="text-destructive text-sm">{error}</p>
				{/if}
				<Button type="submit" class="w-full" disabled={submitting}>
					{submitting ? 'Logging in…' : 'Log in'}
				</Button>
			</form>
		</Card.Content>
	</Card.Root>
</div>