import { createClientApp } from './app'
import { useThemeStore } from './stores/theme'
import './style.css'

const { app } = createClientApp()

// инициализируем тему до монтирования (читает localStorage / системную)
useThemeStore().init()

app.mount('#app')
