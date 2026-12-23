from playwright.sync_api import sync_playwright

WIDTHS = (390, 820, 1440)
PAGES = {"home": "/", "about": "/about", "works": "/works", "contact": "/contact"}

with sync_playwright() as p:
    b = p.chromium.launch(headless=True)
    for width in WIDTHS:
        for name, path in PAGES.items():
            page = b.new_page(viewport={"width": width, "height": 1400})
            page.goto(f"http://127.0.0.1:8000{path}")
            page.wait_for_load_state("networkidle")
            page.screenshot(path=f"tests/visual/{name}-{width}.png", full_page=True)
            page.close()
    b.close()
print("captured")
