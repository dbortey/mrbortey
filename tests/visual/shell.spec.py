from playwright.sync_api import sync_playwright

BASE = "http://127.0.0.1:8000"
PAGES = {
    "/": "mrbortey",
    "/about": "About – mrbortey",
    "/works": "Works – mrbortey",
    "/works/einheit": "Einheit – mrbortey",
    "/start-project": "Start Project – mrbortey",
}
NAV_LABELS = ("Home", "Works", "About Me", "Start A-Project")

with sync_playwright() as p:
    browser = p.chromium.launch(headless=True)
    for width in (390, 820, 1440):
        for path, title in PAGES.items():
            page = browser.new_page(viewport={"width": width, "height": 900})
            response = page.goto(BASE + path, wait_until="networkidle")
            assert response is not None and response.status == 200, f"{path} status {response and response.status}"
            assert page.title() == title, f"{path} title {page.title()!r}, expected {title!r}"

            nav = page.locator("nav")
            assert nav.count() == 1, f"expected one nav at {width}px on {path}"
            for label in NAV_LABELS:
                assert nav.get_by_text(label, exact=True).count() >= 1, (
                    f"missing {label} at {width}px on {path}"
                )
            page.close()
    browser.close()
print("shell OK")
