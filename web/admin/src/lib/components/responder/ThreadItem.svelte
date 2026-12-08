<script lang="ts">
	interface Props {
		thread: {
			customer_id: string
			customer_name: string
			customer_email: string
			last_message_at: number
			last_message_preview: string
			unread_count: number
			status: string
			contacts: { type: string; address: string }[]
		}
		selected: boolean
		avatarUrl: string
		onclick: () => void
	}

	let { thread, selected, avatarUrl, onclick }: Props = $props()

	function formatTime(ts: number): string {
		if (!ts) return ''
		const d = new Date(ts * 1000)
		const now = new Date()
		const isToday = d.toDateString() === now.toDateString()
		if (isToday) {
			return d.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })
		}
		return d.toLocaleDateString([], { month: 'short', day: 'numeric' })
	}

	function initials(name: string, email: string): string {
		const src = name || email || '?'
		return src
			.split(/[\s@.]+/)
			.slice(0, 2)
			.map((p) => p[0]?.toUpperCase() ?? '')
			.join('')
	}
</script>

<button
	class="thread-item"
	class:selected
	{onclick}
	type="button"
>
	<div class="avatar-wrap">
		{#if avatarUrl}
			<img src={avatarUrl} alt="" class="avatar" onerror={(e) => { (e.currentTarget as HTMLImageElement).style.display = 'none' }} />
		{:else}
			<div class="avatar-initials">{initials(thread.customer_name, thread.customer_email)}</div>
		{/if}
		<!-- online indicator: placeholder, always offline until presence API exists -->
		<span class="online-dot offline" title="Offline"></span>
	</div>

	<div class="thread-body">
		<div class="thread-header">
			<span class="thread-name">{thread.customer_name || thread.customer_email}</span>
			<div class="thread-meta">
				{#if thread.unread_count > 0}
					<span class="unread-badge">{thread.unread_count}</span>
				{/if}
				<span class="thread-time">{formatTime(thread.last_message_at)}</span>
			</div>
		</div>
		<p class="thread-preview">{thread.last_message_preview || ''}</p>
	</div>
</button>

<style>
	.thread-item {
		display: flex;
		gap: 0.75rem;
		width: 100%;
		padding: 0.75rem 1rem;
		text-align: left;
		background: none;
		border: none;
		border-bottom: 1px solid #f3f4f6;
		cursor: pointer;
		transition: background 0.1s;
	}

	.thread-item:hover {
		background: #f9fafb;
	}

	.thread-item.selected {
		background: #eff6ff;
		border-left: 3px solid #3b82f6;
	}

	.avatar-wrap {
		position: relative;
		flex-shrink: 0;
	}

	.avatar {
		width: 2.5rem;
		height: 2.5rem;
		border-radius: 50%;
		object-fit: cover;
	}

	.avatar-initials {
		width: 2.5rem;
		height: 2.5rem;
		border-radius: 50%;
		background: #e5e7eb;
		color: #6b7280;
		display: flex;
		align-items: center;
		justify-content: center;
		font-size: 0.75rem;
		font-weight: 600;
	}

	.online-dot {
		position: absolute;
		bottom: 1px;
		right: 1px;
		width: 0.625rem;
		height: 0.625rem;
		border-radius: 50%;
		border: 2px solid white;
	}

	.online-dot.offline {
		background: #d1d5db;
	}

	.thread-body {
		flex: 1;
		min-width: 0;
	}

	.thread-header {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 0.5rem;
		margin-bottom: 0.25rem;
	}

	.thread-name {
		font-size: 0.875rem;
		font-weight: 500;
		color: #111827;
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
	}

	.thread-meta {
		display: flex;
		align-items: center;
		gap: 0.25rem;
		flex-shrink: 0;
	}

	.unread-badge {
		display: inline-flex;
		align-items: center;
		justify-content: center;
		min-width: 1.25rem;
		height: 1.25rem;
		padding: 0 0.25rem;
		background: #3b82f6;
		color: white;
		border-radius: 9999px;
		font-size: 0.6875rem;
		font-weight: 600;
	}

	.thread-time {
		font-size: 0.6875rem;
		color: #9ca3af;
		white-space: nowrap;
	}

	.thread-preview {
		font-size: 0.75rem;
		color: #6b7280;
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
		margin: 0;
	}
</style>
