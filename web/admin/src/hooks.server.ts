const BASE_PATH = '/_'

// eslint-disable-next-line @typescript-eslint/no-explicit-any
export const handle = async ({ event, resolve }: { event: any; resolve: (event: any) => Promise<Response> }) => {
  const { url } = event as { url: URL }

  // Allow install and signin pages without authentication
  // pathname includes base path, so we check with base
  if (url.pathname === `${BASE_PATH}/install` || url.pathname === `${BASE_PATH}/signin`) {
    return resolve(event)
  }

  // For other routes, authentication check will be done client-side
  // or via API calls in the page components
  return resolve(event)
}
