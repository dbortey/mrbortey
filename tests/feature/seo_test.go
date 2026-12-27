package feature_test

import (
	"testing"

	"go.laravel.com/laraveltest"

	"app/tests"
)

const homeDescription = "David Bortey is a designer and front-end developer in Ghana crafting bold websites, brand identities, mobile apps, and digital products."

func TestHomeHasServerRenderedSEOHead(t *testing.T) {
	t.Parallel()
	client := tests.New(t)

	client.Get("/").
		AssertOK().
		AssertTitle("mrbortey").
		AssertMeta("description", homeDescription).
		AssertMeta("og:title", "mrbortey").
		AssertMeta("og:description", homeDescription).
		AssertMeta("og:type", "website").
		AssertMeta("robots", "index, follow, max-image-preview:large, max-snippet:-1, max-video-preview:-1").
		AssertMeta("twitter:card", "summary_large_image").
		AssertLink("canonical", "http://example.com/").
		AssertSchema("Person").
		AssertSchema("WebSite").
		AssertSchema("WebPage").
		AssertPropCount("preload.pages", 9).
		AssertProp("preload.pages.0", "/")
}

func TestWorksShowHasCaseStudySEOHead(t *testing.T) {
	t.Parallel()
	client := tests.New(t)

	client.Get("/works/einheit").
		AssertOK().
		AssertTitle("Einheit – mrbortey").
		AssertMeta("og:type", "article").
		AssertMeta("og:image", "http://example.com/images/works/einheit.webp").
		AssertLink("canonical", "http://example.com/works/einheit").
		AssertSchema("CreativeWork").
		AssertSchema("BreadcrumbList")
}

func TestNotFoundPageHasNoIndexHead(t *testing.T) {
	t.Parallel()
	client := tests.New(t)

	client.Get("/works/does-not-exist").
		AssertNotFound().
		AssertTitle("404 – mrbortey").
		AssertMeta("robots", "noindex, follow").
		AssertLinkMissing("canonical")
}

func TestRobotsAndSitemap(t *testing.T) {
	t.Parallel()
	client := tests.New(t, laraveltest.Env(map[string]string{
		"APP_URL": "https://mrbortey.switgh.com",
	}))

	client.Get("/robots.txt").
		AssertOK().
		AssertHeader("Content-Type", "text/plain; charset=utf-8").
		AssertSee("User-agent: *").
		AssertSee("User-agent: GPTBot").
		AssertSee("Sitemap: https://mrbortey.switgh.com/sitemap.xml").
		AssertSee("llms.txt")

	client.Get("/sitemap.xml").
		AssertOK().
		AssertHeader("Content-Type", "application/xml; charset=utf-8").
		AssertSee("<loc>https://mrbortey.switgh.com/</loc>").
		AssertSee("<loc>https://mrbortey.switgh.com/works/einheit</loc>").
		AssertSee("<loc>https://mrbortey.switgh.com/start-project</loc>")

	client.Get("/llms.txt").
		AssertOK().
		AssertHeader("Content-Type", "text/plain; charset=utf-8").
		AssertSee("# mrbortey").
		AssertSee("[Einheit](https://mrbortey.switgh.com/works/einheit)").
		AssertSee("https://mrbortey.switgh.com/llms-full.txt")

	client.Get("/llms-full.txt").
		AssertOK().
		AssertHeader("Content-Type", "text/plain; charset=utf-8").
		AssertSee("# mrbortey — Full Content").
		AssertSee("David bortey. creates designs").
		AssertSee("Some Context").
		AssertSee("### Einheit").
		AssertSee("90% conversion rate").
		AssertSee("Project types: Website, Branding")
}
