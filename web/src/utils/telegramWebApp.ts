export interface TelegramWebAppUser {
  id: number
  first_name?: string
  last_name?: string
  username?: string
  photo_url?: string
}

export interface TelegramThemeParams {
  bg_color?: string
  text_color?: string
  hint_color?: string
  link_color?: string
  button_color?: string
  button_text_color?: string
  secondary_bg_color?: string
}

export interface TelegramButton {
  show(): void
  hide(): void
  onClick(handler: () => void): void
  offClick(handler: () => void): void
}

export interface TelegramMainButton extends TelegramButton {
  setText(text: string): void
}

export interface TelegramWebApp {
  initData: string
  initDataUnsafe?: { user?: TelegramWebAppUser }
  colorScheme?: 'light' | 'dark'
  themeParams?: TelegramThemeParams
  ready(): void
  expand(): void
  BackButton?: TelegramButton
  MainButton?: TelegramMainButton
  openTelegramLink?(url: string): void
}

declare global {
  interface Window {
    Telegram?: {
      WebApp?: TelegramWebApp
    }
  }
}

export function getTelegramWebApp(): TelegramWebApp | null {
  return window.Telegram?.WebApp ?? null
}

export function applyTelegramTheme(app: TelegramWebApp): void {
  const theme = app.themeParams ?? {}
  const root = document.documentElement
  setVar(root, '--tg-bg-color', theme.bg_color)
  setVar(root, '--tg-text-color', theme.text_color)
  setVar(root, '--tg-hint-color', theme.hint_color)
  setVar(root, '--tg-link-color', theme.link_color)
  setVar(root, '--tg-button-color', theme.button_color)
  setVar(root, '--tg-button-text-color', theme.button_text_color)
  setVar(root, '--tg-secondary-bg-color', theme.secondary_bg_color)
  if (app.colorScheme) {
    root.dataset.telegramTheme = app.colorScheme
  }
}

function setVar(root: HTMLElement, name: string, value?: string): void {
  if (value) {
    root.style.setProperty(name, value)
  }
}
