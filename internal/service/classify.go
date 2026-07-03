package service

import (
	"strings"

	"aggregator/internal/repository"
)

// classifyJobs проставляет work_format/level/specialization/industry/relocation
// по тексту вакансии (title + description + requirements + skills), если парсер их не дал.
func classifyJobs(jobs []repository.Job) {
	for i := range jobs {
		text := jobs[i].Title + " " + jobs[i].Description + " " + jobs[i].Requirements + " " + strings.Join(jobs[i].Skills, " ")
		if jobs[i].WorkFormat == "" {
			jobs[i].WorkFormat = ClassifyWorkFormat(text)
		}
		if jobs[i].Level == "" {
			jobs[i].Level = ClassifyLevel(text)
		}
		if jobs[i].Specialization == "" {
			jobs[i].Specialization = ClassifySpecialization(jobs[i].Title)
		}
		if jobs[i].Industry == "" {
			jobs[i].Industry = ClassifyIndustry(jobs[i].Title + " " + jobs[i].Company + " " + jobs[i].Description)
		}
		if !jobs[i].Relocation {
			jobs[i].Relocation = DetectRelocation(text)
		}
	}
}

// ClassifyWorkFormat определяет формат работы (remote|hybrid|office) по тексту
// вакансии (title + description + requirements). Пусто, если признаков нет.
// Гибрид проверяется раньше remote, т.к. в тексте гибрида часто есть «удалённо».
func ClassifyWorkFormat(text string) string {
	t := strings.ToLower(text)
	switch {
	case containsAny(t, "гибрид", "hybrid", "частичн", "part-remote", "part remote"):
		return "hybrid"
	case containsAny(t, "удал", "remote", "из дома", "from home", "wfh", "дистанцион"):
		return "remote"
	case containsAny(t, "офис", "office", "on-site", "on site", "onsite"):
		return "office"
	}
	return ""
}

// ClassifyLevel определяет уровень (junior|middle|senior|lead) по тексту. Пусто,
// если признаков нет. Порядок: lead -> senior -> junior -> middle.
func ClassifyLevel(text string) string {
	t := strings.ToLower(text)
	switch {
	case containsAny(t, "lead", "тимлид", "team lead", "teamlead", "head of", "руководител"):
		return "lead"
	case containsAny(t, "senior", "сеньор", "синьор", "ведущ", "старш"):
		return "senior"
	case containsAny(t, "junior", "джуниор", "джун", "младш", "стаж", "intern", "trainee"):
		return "junior"
	case containsAny(t, "middle", "мидл", "миддл"):
		return "middle"
	}
	return ""
}

// ClassifySpecialization определяет специализацию по заголовку вакансии.
// Пусто, если признаков нет. Порядок веток важен: узкие роли (QA, DevOps,
// дизайн, аналитика) проверяются раньше общего «разработка», иначе
// «QA engineer» ушёл бы в development по слову engineer.
func ClassifySpecialization(title string) string {
	t := strings.ToLower(title)
	switch {
	case containsAny(t, "qa", "тестиров", "tester", "sdet", "автотест"):
		return "qa"
	case containsAny(t, "devops", "sre", "site reliability", "сисадмин", "системный администратор", "инфраструктурн"):
		return "devops"
	case containsAny(t, "дизайн", "designer", "ux", "ui/", "ui-", "графич", "иллюстратор", "арт-директор", "art director"):
		return "design"
	case containsAny(t, "3d", "моделлер", "modeler", "modeller", "художник", "artist", "cad", "bim", "чертёжник", "чертежник"):
		return "modeling"
	case containsAny(t, "аналитик", "analyst", "analytics"):
		return "analytics"
	case containsAny(t, "data scien", "machine learning", "ml engineer", "ml-инженер", "data engineer", "инженер данных", "нейросет", "deep learning", "computer vision"):
		return "data"
	case containsAny(t, "менеджер", "manager", "product owner", "владелец продукта", "scrum", "скрам", "delivery", "руководител", "head of", "директор"):
		return "management"
	case containsAny(t, "маркетолог", "marketing", "smm", "seo", "таргетолог", "контент-"):
		return "marketing"
	case containsAny(t, "рекрутер", "recruiter", "hr ", "hr-", "кадров"):
		return "hr"
	case containsAny(t, "поддержк", "support", "хелпдеск", "helpdesk"):
		return "support"
	case containsAny(t, "разработчик", "developer", "программист", "engineer", "инженер", "backend", "frontend", "фронтенд", "бэкенд", "fullstack", "android", "ios", "архитектор", "architect", "верстальщик", "тимлид", "teamlead", "техлид"):
		return "development"
	}
	return ""
}

// ClassifyIndustry определяет индустрию по названию вакансии, компании и
// описанию. Пусто, если признаков нет. Crypto раньше fintech («криптобиржа»),
// узкие домены раньше общих it_services.
func ClassifyIndustry(text string) string {
	t := strings.ToLower(text)
	switch {
	case containsAny(t, "крипт", "crypto", "blockchain", "блокчейн", "web3", "defi"):
		return "crypto"
	case containsAny(t, "финтех", "fintech", "банк", "bank", "платёжн", "платежн", "финанс", "страхов", "инвестиц", "брокер"):
		return "fintech"
	case containsAny(t, "gamedev", "game", "гейм", "unity", "unreal", "игров"):
		return "gamedev"
	case containsAny(t, "e-commerce", "ecommerce", "маркетплейс", "marketplace", "ритейл", "retail", "интернет-магазин"):
		return "ecommerce"
	case containsAny(t, "edtech", "образован", "обучени", "онлайн-школ", "университет"):
		return "edtech"
	case containsAny(t, "медицин", "здоров", "клиник", "фарм", "healthtech", "medtech", "телемедицин"):
		return "healthtech"
	case containsAny(t, "телеком", "telecom", "оператор связи"):
		return "telecom"
	case containsAny(t, "логистик", "достав", "перевозк", "logistics", "транспорт"):
		return "logistics"
	case containsAny(t, "недвижим", "proptech"):
		return "realestate"
	case containsAny(t, "аутсорс", "аутстафф", "outsourc", "outstaff", "интегратор", "консалтинг", "consulting", "студия разработки", "software house"):
		return "it_services"
	case containsAny(t, "медиа", "реклам", "adtech"):
		return "media"
	}
	return ""
}

// DetectRelocation ищет признаки помощи с релокацией в тексте вакансии.
func DetectRelocation(text string) bool {
	t := strings.ToLower(text)
	return containsAny(t,
		"релокац", "релокейт", "relocation", "relocate",
		"помощь с переезд", "помощь при переезд", "оплата переезда",
		"visa sponsorship", "визовая поддержка", "рабочая виза")
}

func containsAny(s string, subs ...string) bool {
	for _, sub := range subs {
		if strings.Contains(s, sub) {
			return true
		}
	}
	return false
}
