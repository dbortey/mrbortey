from playwright.sync_api import sync_playwright

with sync_playwright() as p:
    b = p.chromium.launch(headless=True)
    for width in (390, 820, 1440):
        page = b.new_page(viewport={"width": width, "height": 900})
        page.goto("http://127.0.0.1:8000/")
        page.wait_for_load_state("networkidle")
        nav = page.locator("nav")
        assert nav.count() == 1, f"expected one nav at {width}px"
        for label in ("Home", "Works", "About Me", "Expertise", "Start A-Project"):
            assert nav.get_by_text(label).count() >= 1, f"missing {label} at {width}px"
        page.close()
    b.close()
print("shell OK")
