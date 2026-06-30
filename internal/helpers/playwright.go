package helpers

import (
	"github.com/playwright-community/playwright-go"
)

func FetchWithPlaywright(url string) (string, error) {
	pw, err := playwright.Run()
	if err != nil {
		return "", err
	}
	defer pw.Stop()

	browser, err := pw.Chromium.Launch()
	if err != nil {
		return "", err
	}
	defer browser.Close()

	page, err := browser.NewPage()
	if err != nil {
		return "", err
	}

	_, err = page.Goto(url)
	if err != nil {
		return "", err
	}

	err = page.WaitForLoadState(playwright.PageWaitForLoadStateOptions{
		State: playwright.LoadStateNetworkidle,
	})
	if err != nil {
		return "", err
	}

	// _, _ := page.WaitForLoadState("networkidle")

	content, err := page.Content()
	if err != nil {
		return "", err
	}

	return content, nil
}
