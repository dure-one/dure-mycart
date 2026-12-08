<script lang="ts">
	import { onMount } from 'svelte'
	import Main from '$lib/layouts/Main.svelte'
	import { PageHeader, PageState } from '$lib/components'
	import MessageList from '$lib/components/responder/MessageList.svelte'
	import ThreadItem from '$lib/components/responder/ThreadItem.svelte'
	import { translate } from '$lib/i18n'
	import { loadMessageThreads, loadCustomerMessages, patchThreadStatus } from '$lib/utils/responder'

	let t = $derived($translate)

	type Thread = {
		customer_id: string
		customer_name: string
		customer_email: string
		last_message_at: number
		last_message_preview: string
		unread_count: number
		status: string
		contacts: { type: string; address: string }[]
	}

	const TABS = [
		{ key: '', label: () => t('responder.tabAll') },
		{ key: 'processed', label: () => t('responder.tabProcessed') },
		{ key: 'replied', label: () => t('responder.tabReplied') },
		{ key: 'done', label: () => t('responder.tabDone') },
	] as const

	const STATUS_OPTIONS = [
		{ value: 'open', label: () => t('responder.statusOpen') },
		{ value: 'processed', label: () => t('responder.statusProcessed') },
		{ value: 'replied', label: () => t('responder.statusReplied') },
		{ value: 'done', label: () => t('responder.statusDone') },
	] as const

	let threads = $state<Thread[]>([])
	let loading = $state(true)
	let activeTab = $state('')
	let selectedThread = $state<Thread | null>(null)
	let messages = $state<any[]>([])
	let messagesLoading = $state(false)
	let avatars = $state<Record<string, string>>({})
	let statusUpdating = $state(false)

	async function sha256hex(text: string): Promise<string> {
		const bytes = new TextEncoder().encode(text.toLowerCase().trim())
		const hash = await crypto.subtle.digest('SHA-256', bytes)
		return Array.from(new Uint8Array(hash))
			.map((b) => b.toString(16).padStart(2, '0'))
			.join('')
	}

	async function loadAvatars(ts: Thread[]) {
		const entries = await Promise.all(
			ts.map(async (t) => {
				const hash = await sha256hex(t.customer_email || '')
				return [t.customer_id, `https://www.gravatar.com/avatar/${hash}?d=mp&s=40`] as const
			})
		)
		avatars = Object.fromEntries(entries)
	}

	async function loadThreads() {
		loading = true
		try {
			const params: Record<string, string> = {}
			if (activeTab) params.status = activeTab

			const response = await loadMessageThreads(params)
			if (response.success && response.result) {
				threads = response.result.threads || []
				await loadAvatars(threads)
			}
		} catch (err) {
			console.error('Failed to load threads:', err)
		} finally {
			loading = false
		}
	}

	async function selectThread(thread: Thread) {
		selectedThread = thread
		messagesLoading = true
		try {
			const response = await loadCustomerMessages(thread.customer_id)
			if (response.success && response.result) {
				messages = response.result.messages || []
			}
		} catch (err) {
			console.error('Failed to load messages:', err)
		} finally {
			messagesLoading = false
		}
	}

	async function switchTab(key: string) {
		activeTab = key
		selectedThread = null
		messages = []
		await loadThreads()
	}

	async function handleStatusChange(event: Event) {
		if (!selectedThread || statusUpdating) return
		const status = (event.target as HTMLSelectElement).value
		statusUpdating = true
		try {
			await patchThreadStatus(selectedThread.customer_id, status)
			selectedThread = { ...selectedThread, status }
			threads = threads.map((t) =>
				t.customer_id === selectedThread!.customer_id ? { ...t, status } : t
			)
		} catch (err) {
			console.error('Failed to update status:', err)
		} finally {
			statusUpdating = false
		}
	}

	onMount(loadThreads)
</script>

<Main>
	<PageHeader title={t('responder.messages')} />

	<div class="messages-layout">
		<!-- Left panel -->
		<div class="thread-panel">
			<!-- Tabs -->
			<div class="tabs" role="tablist">
				{#each TABS as tab}
					<button
						role="tab"
						class="tab-btn"
						class:active={activeTab === tab.key}
						onclick={() => switchTab(tab.key)}
						type="button"
					>
						{tab.label()}
					</button>
				{/each}
			</div>

			<!-- Thread list -->
			<div class="thread-list">
				{#if loading}
					<div class="list-state"><PageState kind="loading" /></div>
				{:else if threads.length === 0}
					<div class="list-state"><PageState kind="empty" message={t('responder.noThreads')} /></div>
				{:else}
					{#each threads as thread (thread.customer_id)}
						<ThreadItem
							{thread}
							selected={selectedThread?.customer_id === thread.customer_id}
							avatarUrl={avatars[thread.customer_id] ?? ''}
							onclick={() => selectThread(thread)}
						/>
					{/each}
				{/if}
			</div>
		</div>

		<!-- Right panel -->
		<div class="message-panel">
			{#if !selectedThread}
				<div class="empty-panel">
					<p>{t('responder.selectThread')}</p>
				</div>
			{:else}
				<!-- Customer info header -->
				<div class="panel-header">
					<div class="customer-info">
						<img
							src={avatars[selectedThread.customer_id] ?? ''}
							alt=""
							class="panel-avatar"
							onerror={(e) => { (e.currentTarget as HTMLImageElement).style.display = 'none' }}
						/>
						<div class="customer-details">
							<div class="customer-name">{selectedThread.customer_name || selectedThread.customer_email}</div>
							<div class="customer-email">{selectedThread.customer_email}</div>
							{#if selectedThread.contacts?.length > 0}
								<div class="contacts">
									{#each selectedThread.contacts as contact}
										<span class="contact-chip">{contact.type}: {contact.address}</span>
									{/each}
								</div>
							{/if}
						</div>
					</div>

					<div class="panel-actions">
						<label class="action-label" for="thread-status">{t('responder.markAs')}</label>
						<select
							id="thread-status"
							class="status-select"
							value={selectedThread.status}
							onchange={handleStatusChange}
							disabled={statusUpdating}
						>
							{#each STATUS_OPTIONS as opt}
								<option value={opt.value}>{opt.label()}</option>
							{/each}
						</select>
					</div>
				</div>

				<!-- Messages body -->
				<div class="messages-body">
					{#if messagesLoading}
						<PageState kind="loading" />
					{:else if messages.length === 0}
						<PageState kind="empty" message={t('responder.noMessages')} />
					{:else}
						<MessageList {messages} />
					{/if}
				</div>
			{/if}
		</div>
	</div>
</Main>

<style>
	.messages-layout {
		display: flex;
		height: calc(100vh - 4rem);
		overflow: hidden;
	}

	/* Left panel */
	.thread-panel {
		width: 20rem;
		flex-shrink: 0;
		display: flex;
		flex-direction: column;
		border-right: 1px solid #e5e7eb;
		background: #fff;
	}

	.tabs {
		display: flex;
		border-bottom: 1px solid #e5e7eb;
		background: #f9fafb;
		flex-shrink: 0;
	}

	.tab-btn {
		flex: 1;
		padding: 0.625rem 0.25rem;
		font-size: 0.75rem;
		font-weight: 500;
		color: #6b7280;
		border: none;
		background: none;
		cursor: pointer;
		border-bottom: 2px solid transparent;
		transition: color 0.1s, border-color 0.1s;
	}

	.tab-btn:hover {
		color: #374151;
	}

	.tab-btn.active {
		color: #3b82f6;
		border-bottom-color: #3b82f6;
	}

	.thread-list {
		flex: 1;
		overflow-y: auto;
	}

	.list-state {
		padding: 2rem 1rem;
	}

	/* Right panel */
	.message-panel {
		flex: 1;
		display: flex;
		flex-direction: column;
		overflow: hidden;
		background: #fff;
	}

	.empty-panel {
		flex: 1;
		display: flex;
		align-items: center;
		justify-content: center;
		color: #9ca3af;
		font-size: 0.875rem;
	}

	.panel-header {
		display: flex;
		align-items: flex-start;
		justify-content: space-between;
		gap: 1rem;
		padding: 1rem 1.25rem;
		border-bottom: 1px solid #e5e7eb;
		flex-shrink: 0;
	}

	.customer-info {
		display: flex;
		gap: 0.75rem;
		align-items: flex-start;
	}

	.panel-avatar {
		width: 2.5rem;
		height: 2.5rem;
		border-radius: 50%;
		object-fit: cover;
		flex-shrink: 0;
	}

	.customer-name {
		font-weight: 600;
		font-size: 0.9375rem;
		color: #111827;
	}

	.customer-email {
		font-size: 0.8125rem;
		color: #6b7280;
	}

	.contacts {
		display: flex;
		flex-wrap: wrap;
		gap: 0.25rem;
		margin-top: 0.25rem;
	}

	.contact-chip {
		display: inline-block;
		padding: 0.125rem 0.5rem;
		background: #f3f4f6;
		color: #374151;
		border-radius: 9999px;
		font-size: 0.6875rem;
	}

	.panel-actions {
		display: flex;
		align-items: center;
		gap: 0.5rem;
		flex-shrink: 0;
	}

	.action-label {
		font-size: 0.8125rem;
		color: #6b7280;
		white-space: nowrap;
	}

	.status-select {
		padding: 0.375rem 0.75rem;
		border: 1px solid #d1d5db;
		border-radius: 0.375rem;
		font-size: 0.8125rem;
		background: white;
		cursor: pointer;
	}

	.status-select:disabled {
		opacity: 0.6;
		cursor: not-allowed;
	}

	.messages-body {
		flex: 1;
		overflow-y: auto;
	}
</style>
