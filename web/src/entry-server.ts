import { createSsrApp } from './app'

export async function createApp(url: string) {
  const { app, router } = createSsrApp()
  await router.push(url)
  await router.isReady()
  return { app, router }
}
