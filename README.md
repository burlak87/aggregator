Стек:
Фронт:
Vie.js 3
Tailwind CSS
Pinia (State)
Vite
VueUse
Vue Router
Chart.js
Axios

Бэк:
Gin
PostgreSQL (GORM, SQLC)
Redis (go-redis)
Парсинг (Colly, Chromedp, go-proxy)
go-telegram/bot или telego

Деплой: Docker, Nginx, Terraform, Ansible, Kubernates.

AI: Бесплатные Gemini Flash / Groq (Llama3/Mixtral) через прокси/VPN. Для обхода блокировок Gemini/Groq из РФ (dev/prod): 
Gemini/Groq client: go get github.com/google/generative-ai-go (Gemini); custom HTTPX для Groq API с proxy.
go-openai (универсальный): go get github.com/sashabaranov/go-openai — адаптировать под Groq endpoints.
GoLearn/Gorgonia (локальный матчинг): go get github.com/sjwhitworth/golearn — KNN для вакансий.

VPN/Proxy для dev: Mullvad/Windscribe (EU-сервера), или Comss.one/DNS-over-HTTPS (gemini.groq.com → EU IP).
Cloud Proxy в коде: Render/Fly.io (EU deploy API-эндпоинта) или Cloudflare Workers для редиректа запросов. Пример Go: httpx.Client с ProxyURL (residential proxies от BrightData free tier).
Альтернативы: ProTalk/VK LLM (бесплатные Groq-миксы без блоков), YandexGPT (локально).
Prod-решение: Kubernetes с EU-нодой для AI-сервисов (~$20/мес).
