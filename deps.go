// Package aggregator закрепляет прямые зависимости проекта, которые ещё не
// используются в коде, чтобы go mod tidy не удалял их из go.mod.
package aggregator

import (
	_ "github.com/chromedp/chromedp"
	_ "github.com/gin-gonic/gin"
	_ "github.com/gocolly/colly"
	_ "github.com/joho/godotenv"
	_ "github.com/redis/go-redis/v9"
	_ "gorm.io/gorm"
)
