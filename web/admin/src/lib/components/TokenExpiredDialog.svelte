<script lang="ts">
	import { tokenExpired } from '$lib/stores/auth';

	function dismiss() {
		tokenExpired.set(false);
	}
</script>

{#if $tokenExpired}
	<div class="fixed inset-0 bg-black/50 flex items-center justify-center z-50">
		<div class="bg-white dark:bg-gray-800 p-6 rounded-lg shadow-xl max-w-md">
			<h2 class="text-xl font-semibold mb-3 text-gray-900 dark:text-gray-100">
				Session Expired
			</h2>
			<p class="text-gray-600 dark:text-gray-300 mb-4">
				Your session has expired. You will be redirected to sign in.
			</p>
			<button
				on:click={dismiss}
				class="px-4 py-2 bg-blue-600 text-white rounded hover:bg-blue-700 transition-colors"
			>
				Stay (dismiss warning)
			</button>
		</div>
	</div>
{/if}
