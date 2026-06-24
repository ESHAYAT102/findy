package main

import "strings"

// ponytail: public-profile URLs only; instance-specific or private networks need explicit entries later.
func defaultSites() []Site {
	sites := make([]Site, 0, 48)

	for _, line := range strings.Split(rawSites, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		name, template, ok := strings.Cut(line, "|")
		if !ok {
			continue
		}

		sites = append(sites, Site{
			Name:        strings.TrimSpace(name),
			URLTemplate: strings.TrimSpace(template),
		})
	}

	return sites
}

const rawSites = `
# Mainstream
About.me|https://about.me/{username}
Bluesky|https://bsky.app/profile/{username}
Facebook|https://www.facebook.com/{username}
Instagram|https://www.instagram.com/{username}
LinkedIn|https://www.linkedin.com/in/{username}
Pinterest|https://www.pinterest.com/{username}
Reddit|https://www.reddit.com/user/{username}
Snapchat|https://www.snapchat.com/add/{username}
Threads|https://www.threads.net/@{username}
TikTok|https://www.tiktok.com/@{username}
Tumblr|https://{username}.tumblr.com
X|https://x.com/{username}
YouTube|https://www.youtube.com/@{username}

# Video / audio
Bandcamp|https://{username}.bandcamp.com
Dailymotion|https://www.dailymotion.com/{username}
Kick|https://kick.com/{username}
Mixcloud|https://www.mixcloud.com/{username}/
SoundCloud|https://soundcloud.com/{username}
Twitch|https://www.twitch.tv/{username}
Vimeo|https://vimeo.com/{username}

# Creative
ArtStation|https://www.artstation.com/{username}
Behance|https://www.behance.net/{username}
DeviantArt|https://www.deviantart.com/{username}
Dribbble|https://dribbble.com/{username}
Flickr|https://www.flickr.com/people/{username}
VSCO|https://vsco.co/{username}

# Writing / communities
Goodreads|https://www.goodreads.com/{username}
Hacker News|https://news.ycombinator.com/user?id={username}
Letterboxd|https://letterboxd.com/{username}/
Medium|https://medium.com/@{username}
Product Hunt|https://www.producthunt.com/@{username}
Quora|https://www.quora.com/profile/{username}
Substack|https://{username}.substack.com

# Developer / professional
CodePen|https://codepen.io/{username}
Daily.dev|https://app.daily.dev/@{username}
Dev.to|https://dev.to/{username}
GitHub|https://github.com/{username}
GitLab|https://gitlab.com/{username}
Hashnode|https://hashnode.com/@{username}
Kaggle|https://www.kaggle.com/{username}
Replit|https://replit.com/@{username}
ResearchGate|https://www.researchgate.net/profile/{username}
`
