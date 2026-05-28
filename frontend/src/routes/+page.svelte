<script lang="ts">
	let status = $state('loading…');
	let error = $state('');

	async function checkHealth() {
		try {
			const res = await fetch('http://localhost:8080/api/health');
			const data = await res.json();
			status = data.status;
		} catch (e) {
			error = `could not reach backend ${e}`;
		}
	}

	$effect(() => {
		checkHealth();
	});
</script>

<h1>Welcome to SvelteKit</h1>
<p>Visit <a href="https://svelte.dev/docs/kit">svelte.dev/docs/kit</a> to read the documentation</p>

<p>Backend status: {error ? error : status}</p>