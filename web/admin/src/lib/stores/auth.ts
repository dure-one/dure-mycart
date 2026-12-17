import { writable } from 'svelte/store'

export const accessToken = writable<string | null>(null)
export const tokenExpired = writable<boolean>(false)
// Incremented after re-auth so pages with onMount-based loading can react
export const reloadTrigger = writable(0)
