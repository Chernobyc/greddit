package main

var expansionTopics = []demoTopic{
	{
		community: webCommunity, author: maya, score: 2,
		title: "A forms checklist for server-rendered apps",
		body:  "I tested our sign-up form with JavaScript off, on a narrow screen, and with a slow connection. Preserving the username after a failed submit made more difference than adding another animation.",
		threads: []demoThread{
			{comment: "Try submitting each form with Enter as well. That exposed a missing submit button in ours.", reply: "Good catch. I added it to the checklist alongside checking focus after an error."},
		},
	},
	{
		community: linuxCommunity, author: noah, score: 1,
		title: "What do you keep out of your dotfiles repo?",
		body:  "I moved shell aliases, editor settings, and terminal colors into Git. Machine-specific paths and credentials still live in local files that the shared config can include.",
		threads: []demoThread{
			{comment: "I keep a short README with the order in which the configuration files are loaded."},
		},
	},
	{
		community: collegeCommunity, author: ava, score: 3,
		title: "A five-minute demo plan that actually fits",
		body:  "Our run-through took eleven minutes the first time. We cut it to one workflow: start with a guest view, sign in, create something, then show what changed in a second session.",
		threads: []demoThread{
			{comment: "Pre-open the second browser profile so you can switch accounts without stopping the demo.", reply: "We tried that in rehearsal and saved almost a minute."},
		},
	},
	{
		community: photoCommunity, author: leo, score: 0,
		title: "One lens, one neighborhood, one hour",
		body:  "I walked the same few streets with a 35 mm lens and took ten photographs of doors. By the end I had started looking at shadows and reflections instead of trying to find new subjects.",
	},
	{
		community: goCommunity, author: eli, score: 1,
		title: "A small pattern for testing HTML handlers",
		body:  "I test the status code and the important links in the response. For the handlers that write to PostgreSQL, I also check what a second request sees after the redirect.",
		threads: []demoThread{
			{comment: "Checking behavior through the redirect catches a lot of wiring bugs that a repository test misses."},
		},
	},
	{
		community: booksCommunity, author: iris, score: 4,
		title: "Reading notes for The Little Prince",
		body:  "The scenes that stayed with me were the short conversations. I started marking where a character changes the subject instead of answering, and the second reading felt very different.",
		threads: []demoThread{
			{comment: "The fox chapter reads differently when you slow down and read it aloud.", reply: "I will try that for our reading group next week."},
		},
	},
	{
		community: webCommunity, author: ava, score: 2,
		title: "How do you make a comment thread readable on mobile?",
		body:  "Our nested replies looked fine at desktop width. On a phone, the indentation took up most of the available space, so we switched to one visible reply level and a narrow border.",
		threads: []demoThread{
			{comment: "A small border and a consistent gap do most of the work. Long links are the next thing I would test.", reply: "Those were overflowing too. Breaking long words fixed it without touching the stored text."},
			{comment: "Keep enough room around the vote buttons for touch."},
		},
	},
	{
		community: linuxCommunity, author: eli, score: -1,
		title: "Do we need a dashboard for a two-service homelab?",
		body:  "I added a dashboard before I had any useful metrics. For a database and a small web server, the container health checks and recent logs might be enough for now.",
		threads: []demoThread{
			{comment: "I would still keep disk-space alerts. They caught a backup filling my server last month."},
		},
	},
	{
		community: goCommunity, author: alice, score: 6,
		title: "What changed when we moved SQL out of our handlers",
		body:  "Handlers now parse forms and return HTML. The service decides if a user may act, and PostgreSQL checks ownership again at the moment of writing. Reviewing a change is much easier when it touches one named query.",
		threads: []demoThread{
			{comment: "Which layer decides whether a failed write should be a 403 or a 404?", reply: "The service identifies missing records and ownership errors. The handler maps those to HTTP statuses."},
			{comment: "I like keeping the write condition and database uniqueness rules visible in SQL.", reply: "It also made concurrent registration tests easier to explain."},
		},
	},
	{
		community: photoCommunity, author: iris, score: 2,
		title: "Photographing a rainy campus after class",
		body:  "The overcast light looked flat until I started using wet sidewalks as part of the frame. The simplest edit was to leave the color alone and crop closer to the reflection.",
		threads: []demoThread{
			{comment: "Try exposing for the reflection. The sky can go bright without taking attention away from the street."},
		},
	},
	{
		community: collegeCommunity, author: bob, score: 5,
		title: "What belongs on the database diagram for the report?",
		body:  "I included account, content, and interaction tables. The migration bookkeeping table is present in the generated report, but I describe it separately so the relationships are easy to follow.",
		threads: []demoThread{
			{comment: "The diagram is also a good place to show what happens when a post is deleted.", reply: "I added a short note next to the comment and vote relationships."},
		},
	},
	{
		community: booksCommunity, author: maya, score: 0,
		title: "A short book for a long train ride",
		body:  "I'm looking for a standalone story I can finish in two or three hours. A mystery or a small science fiction story would be ideal.",
	},
	{
		community: linuxCommunity, author: noah, score: 5,
		title: "From a clean checkout to a local stack in one command",
		body:  "I asked a friend to start the project from a ZIP. The main snag was opening the terminal in the wrong directory. The README now starts with the filename they should look for.",
		threads: []demoThread{
			{comment: "Mention whether the first startup needs internet. A cold image cache surprised us in a classroom.", reply: "Added that, plus what should be visible when Compose finishes."},
		},
	},
	{
		community: webCommunity, author: maya, score: 6,
		title: "Small HTMX swaps that keep the page usable",
		body:  "We replace one form after a vote or subscription. The same form works as a regular POST, which made it easy to test the feature before adding HTMX.",
		threads: []demoThread{
			{comment: "Does the vote keep its selected state when you come back to the feed?", reply: "Yes, the full feed reads the viewer's vote from PostgreSQL too."},
			{comment: "I would test the expired-session path. A fragment swap can hide that a login redirect happened."},
		},
	},
	{
		community: goCommunity, author: ava, score: 2,
		title: "Keeping the Go package docs useful",
		body:  "I stopped repeating parameter types in comments and started documenting behavior callers need to know. For example, an empty user from session lookup represents a guest.",
	},
	{
		community: photoCommunity, author: leo, score: 4,
		title: "How I choose three frames from a photo walk",
		body:  "First I delete near-identical frames from the selection. Then I pick a wide shot, something closer, and a detail. The sequence usually says more than my three most dramatic pictures.",
		threads: []demoThread{
			{comment: "I try the same exercise with the photos in reverse order. Sometimes the detail makes a better opener."},
		},
	},
	{
		community: booksCommunity, author: iris, score: 5,
		title: "A tiny format for reading notes that I actually maintain",
		body:  "Every entry gets one quote, one thought in my own words, and one question. It fits on a single screen and gives me something to revisit months later.",
		threads: []demoThread{
			{comment: "The question is my favorite part. It gives the notes somewhere to go.", reply: "Exactly. Some of mine turn into prompts for the group discussion."},
		},
	},
	{
		community: collegeCommunity, author: eli, score: 1,
		title: "How we split work on a small team project",
		body:  "Instead of dividing the app by language, we took one feature at a time. Each person owned a small path from database to page and wrote down the parts the next person would reuse.",
	},
	{
		community: goCommunity, author: noah, score: -2,
		title: "Should every SQL call have its own service wrapper?",
		body:  "I tried wrapping every generated query before I had business rules. Then a simple read moved through four files. The wrappers that enforce permissions are the ones I still find useful.",
	},
	{
		community: linuxCommunity, author: noah, score: 3,
		title: "Learning just enough about systemd unit files",
		body:  "I only needed a working directory, a command, and a restart policy. Reading the service logs showed which environment variables I had forgotten to set.",
	},
	{
		community: webCommunity, author: ava, score: 3,
		title: "One empty state for each kind of feed",
		body:  "An empty global feed can point people to the directory. An empty subscriptions feed should explain where its posts come from. On an empty second page, a link back is enough.",
	},
	{
		community: photoCommunity, author: leo, score: 1,
		title: "Trying a weekly photo prompt with friends",
		body:  "This week's prompt is texture. I'm going to look for surfaces behind the library before sunset. The only rule is one image at the end of the week.",
	},
	{
		community: collegeCommunity, author: bob, score: 3,
		title: "What our first integration test caught",
		body:  "We forgot to run a migration on a fresh database. The test that starts PostgreSQL from scratch was the first one to notice. Now it is the first check after changing the schema.",
		threads: []demoThread{
			{comment: "Do you also check that the documented startup command works from a ZIP?", reply: "Yes, we run that separately because it catches missing generated files and build-context mistakes."},
		},
	},
	{
		community: booksCommunity, author: iris, score: 1,
		title: "What makes a technical book easy to revisit?",
		body:  "For me it is an index and small examples I can rerun. A good explanation is easier to recover when I can find the example that made it click.",
	},
	{
		community: linuxCommunity, author: eli, score: 4,
		title: "Keeping demo data after stopping containers",
		body:  "I stopped the stack and restarted it before a presentation. The database volume kept the accounts and posts, and the demonstration picked up where I left off.",
	},
	{
		community: goCommunity, author: alice, score: 3,
		title: "Questions for the first Go study group",
		body:  "Bring one small program or a function you want to understand better. We will read the code in pairs and spend the last ten minutes sharing one thing we learned.",
		threads: []demoThread{
			{comment: "Could someone bring a small example with a cancelled context?", reply: "I will bring a request and a database call so we can follow it from the handler."},
		},
	},
}
