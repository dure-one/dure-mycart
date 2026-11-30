<script lang="ts">
	import { Dialog as DialogPrimitive } from 'bits-ui';
	import { tokenExpired, accessToken } from '$lib/stores/auth';
	import { apiPost } from '$lib/utils/api';
	import { showMessage } from '$lib/utils/message';
	import FormInput from '$lib/components/form/Input.svelte';
	import FormButton from '$lib/components/form/Button.svelte';
	import { translate } from '$lib/i18n';

	let t = $derived($translate);

	let email = $state('');
	let password = $state('');
	let emailError = $state('');
	let passwordError = $state('');
	let isSubmitting = $state(false);

	$effect(() => {
		console.log('[DEBUG] LoginDialog tokenExpired changed:', $tokenExpired);
	});

	function validateEmail(value: string) {
		if (!value) return t('auth.emailRequired');
		if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(value)) return t('auth.emailInvalid');
		return '';
	}

	function validatePassword(value: string) {
		if (!value) return t('auth.passwordRequired');
		if (value.length < 6) return t('auth.passwordMinLength');
		return '';
	}

	async function handleSubmit() {
		emailError = validateEmail(email);
		passwordError = validatePassword(password);

		if (emailError || passwordError) return;

		isSubmitting = true;
		try {
			const res = await apiPost('/api/sign/in', { email, password });
			if (res?.success) {
				accessToken.set(res.result?.access_token ?? null);
				tokenExpired.set(false);
				email = '';
				password = '';
				showMessage(t('auth.loginSuccess'), 'success');
			} else {
				showMessage(res?.result || res?.message || t('auth.loginFailed'), 'error');
			}
		} catch (error) {
			showMessage(t('auth.networkError'), 'error');
		} finally {
			isSubmitting = false;
		}
	}

	function closeDialog() {
		tokenExpired.set(false);
		email = '';
		password = '';
		emailError = '';
		passwordError = '';
	}
</script>

<DialogPrimitive.Root bind:open={$tokenExpired}>
	<DialogPrimitive.Portal>
		<DialogPrimitive.Overlay
			class="fixed inset-0 z-50 bg-black/50 data-[state=open]:animate-in data-[state=closed]:animate-out data-[state=closed]:fade-out-0 data-[state=open]:fade-in-0"
		/>
		<DialogPrimitive.Content
			class="fixed left-1/2 top-1/2 z-50 w-full max-w-md -translate-x-1/2 -translate-y-1/2 bg-white dark:bg-gray-800 p-6 rounded-lg shadow-xl data-[state=open]:animate-in data-[state=closed]:animate-out data-[state=closed]:fade-out-0 data-[state=open]:fade-in-0 data-[state=closed]:zoom-out-95 data-[state=open]:zoom-in-95"
		>
			<DialogPrimitive.Title
				class="text-xl font-semibold mb-3 text-gray-900 dark:text-gray-100"
			>
				{t('auth.sessionExpired')}
			</DialogPrimitive.Title>
			<DialogPrimitive.Description class="text-gray-600 dark:text-gray-300 mb-4">
				{t('auth.pleaseSignInAgain')}
			</DialogPrimitive.Description>

			<form
				onsubmit={(e) => {
					e.preventDefault();
					handleSubmit();
				}}
				class="space-y-4"
			>
				<FormInput
					id="email-reauth"
					type="email"
					title={t('auth.email')}
					ico="at-symbol"
					error={emailError}
					bind:value={email}
				/>
				<FormInput
					id="password-reauth"
					type="password"
					title={t('auth.password')}
					ico="finger-print"
					error={passwordError}
					bind:value={password}
				/>

				<div class="flex gap-2 justify-end">
					<DialogPrimitive.Close asChild let:builder>
						<button
							use:builder.action
							{...builder}
							onclick={closeDialog}
							type="button"
							class="px-4 py-2 text-gray-700 dark:text-gray-300 hover:bg-gray-100 dark:hover:bg-gray-700 rounded transition-colors"
						>
							{t('common.cancel')}
						</button>
					</DialogPrimitive.Close>
					<FormButton
						type="submit"
						name={isSubmitting ? t('common.loading') : t('auth.login')}
						variant="primary"
						ico="arrow-right"
						disabled={isSubmitting}
					/>
				</div>
			</form>
		</DialogPrimitive.Content>
	</DialogPrimitive.Portal>
</DialogPrimitive.Root>
