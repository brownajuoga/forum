package database

import (
	"database/sql"
	"log"
	"time"

	"github.com/gofrs/uuid/v5"
	"golang.org/x/crypto/bcrypt"
)

// Seed populates the database with demo data on first run.
// It is idempotent: it checks whether seed data already exists
// and exits immediately if it does, so it is safe to call on
// every startup.
func Seed(db *sql.DB) {
	// Guard: if any seeded user already exists, skip entirely.
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM users WHERE email = 'alice@forum.dev'`).Scan(&count); err != nil {
		log.Printf("[seed] guard query failed: %v", err)
		return
	}
	if count > 0 {
		return
	}

	log.Println("[seed] Seeding demo data...")

	// ------------------------------------------------------------------ users
	type seedUser struct {
		id       uuid.UUID
		email    string
		username string
		password string // plain-text; hashed below
	}

	rawUsers := []seedUser{
		{email: "alice@forum.dev", username: "alice", password: "password123"},
		{email: "bob@forum.dev", username: "bob_the_builder", password: "password123"},
		{email: "carol@forum.dev", username: "carol", password: "password123"},
		{email: "dave@forum.dev", username: "dave42", password: "password123"},
		{email: "eve@forum.dev", username: "eve_writes", password: "password123"},
		{email: "frank@forum.dev", username: "frankly_speaking", password: "password123"},
		{email: "grace@forum.dev", username: "grace_notes", password: "password123"},
	}

	users := make([]seedUser, len(rawUsers))
	for i, u := range rawUsers {
		id, err := uuid.NewV4()
		if err != nil {
			log.Printf("[seed] uuid error: %v", err)
			return
		}
		hash, err := bcrypt.GenerateFromPassword([]byte(u.password), bcrypt.DefaultCost)
		if err != nil {
			log.Printf("[seed] bcrypt error: %v", err)
			return
		}
		users[i] = seedUser{id: id, email: u.email, username: u.username, password: string(hash)}

		if _, err := db.Exec(
			`INSERT OR IGNORE INTO users (id, email, username, role, password_hash, created_at) VALUES (?, ?, ?, 'user', ?, ?)`,
			id.String(), u.email, u.username, string(hash), time.Now().Add(-time.Duration(i)*24*time.Hour),
		); err != nil {
			log.Printf("[seed] insert user %s: %v", u.email, err)
			return
		}
	}

	// ------------------------------------------------- fetch category IDs
	rows, err := db.Query(`SELECT id, name FROM categories`)
	if err != nil {
		log.Printf("[seed] fetch categories: %v", err)
		return
	}
	defer rows.Close()

	catByName := map[string]string{} // name -> id string
	for rows.Next() {
		var id, name string
		if err := rows.Scan(&id, &name); err != nil {
			log.Printf("[seed] scan category: %v", err)
			return
		}
		catByName[name] = id
	}

	// Helper to look up a category ID, panicking loudly if missing so
	// a rename in createCategories is caught immediately.
	cat := func(name string) string {
		id, ok := catByName[name]
		if !ok {
			log.Printf("[seed] category %q not found — check createCategories()", name)
		}
		return id
	}

	// ------------------------------------------------------------------ posts
	// Each entry: title, content, author index (into users[]), category names.
	// Categories are chosen so every category ends up with 2-5 posts,
	// and posts carry 1-3 categories to keep the total post count low.
	type postDef struct {
		title      string
		content    string
		authorIdx  int
		categories []string
		hoursAgo   int
	}

	postDefs := []postDef{
		// General + Tech
		{
			title:      "Welcome to the Forum!",
			content:    "Hey everyone, glad to have a place to share ideas across so many topics. Whether you are into tech, food, travel, or just random thoughts — post away! Let's keep it friendly and curious.",
			authorIdx:  0, // alice
			categories: []string{"General", "Tech"},
			hoursAgo:   200,
		},
		// General + Education
		{
			title:      "How to Get the Most Out of Online Communities",
			content:    "Online forums are goldmines of knowledge if you know how to use them. Ask specific questions, search before posting, and always give back by answering what you know. Here are a few habits that transformed how I learn online.",
			authorIdx:  6, // grace
			categories: []string{"General", "Education"},
			hoursAgo:   185,
		},
		// Tech + Science
		{
			title:      "Why I Switched from VS Code to Neovim",
			content:    "After years on VS Code I finally made the jump to Neovim. The learning curve is real but the speed gains are worth it. LSP, Treesitter, and Lazy.nvim make it a proper IDE without the electron overhead. Happy to answer questions!",
			authorIdx:  1, // bob
			categories: []string{"Tech", "Science"},
			hoursAgo:   170,
		},
		// Tech + Entertainment
		{
			title:      "GPT-4 vs Claude — A Developer's Take",
			content:    "I have been running both models through identical coding and reasoning tasks for the past month. Each has clear strengths. Claude tends to reason more carefully on multi-step problems; GPT-4 is faster for boilerplate. Neither is a clear winner — it depends on the task.",
			authorIdx:  3, // dave
			categories: []string{"Tech", "Entertainment"},
			hoursAgo:   155,
		},
		// Art & culture + Entertainment
		{
			title:      "The Renaissance of Vinyl Records",
			content:    "Sales of vinyl records have outpaced CDs for the third year running. There is something about the ritual — the sleeve art, the needle drop, the warmth of the sound — that streaming simply cannot replicate. My current weekend ritual involves a cup of coffee and a Miles Davis record.",
			authorIdx:  4, // eve
			categories: []string{"Art & culture", "Entertainment"},
			hoursAgo:   140,
		},
		// Art & culture + Education
		{
			title:      "Sketching Every Day: A 365-Day Challenge Review",
			content:    "I committed to sketching something — anything — every single day for a year. Some days it was a quick five-minute scribble; others I spent two hours on a detailed study. The improvement by month six was genuinely shocking, even to me.",
			authorIdx:  6, // grace
			categories: []string{"Art & culture", "Education"},
			hoursAgo:   125,
		},
		// Food + Health & wellness
		{
			title:      "Meal Prep Sundays Changed My Week",
			content:    "Spending two hours on Sunday prepping grains, proteins, and chopped veg saves me from decision fatigue and takeaway temptation every weeknight. Here is my current rotation and a breakdown of roughly how much it costs per meal.",
			authorIdx:  2, // carol
			categories: []string{"Food", "Health & wellness"},
			hoursAgo:   115,
		},
		// Food + Travel
		{
			title:      "The Best Street Food I Found While Backpacking Southeast Asia",
			content:    "From Penang's char kway teow to Hanoi's bún bò Huế, street food in Southeast Asia is unmatched. I kept a running list of every dish that stopped me in my tracks. Sharing it here with locations and approximate costs so you can recreate the route.",
			authorIdx:  5, // frank
			categories: []string{"Food", "Travel"},
			hoursAgo:   105,
		},
		// Travel + General
		{
			title:      "Solo Travel Tips Nobody Tells You",
			content:    "Booking late can actually be cheaper. Hostels are not just for students. Learning five phrases in the local language unlocks a completely different trip. I have been travelling solo for four years and these are the lessons that actually moved the needle.",
			authorIdx:  0, // alice
			categories: []string{"Travel", "General"},
			hoursAgo:   95,
		},
		// Travel + Art & culture
		{
			title:      "Museums Worth the Queue in Europe",
			content:    "The Louvre hype is real but the Musée d'Orsay is the better day. Berlin's Pergamon is closing for renovation — visit now. And the Rijksmuseum in Amsterdam is criminally underrated. Here is how I plan museum days to avoid the worst crowds.",
			authorIdx:  3, // dave
			categories: []string{"Travel", "Art & culture"},
			hoursAgo:   88,
		},
		// Health & wellness + Science
		{
			title:      "What the Research Actually Says About Sleep",
			content:    "Eight hours is not a magic number — it is an average. Chronotype matters. Light exposure in the morning is more impactful than most sleep supplements. I spent three months reading the primary literature so you do not have to.",
			authorIdx:  1, // bob
			categories: []string{"Health & wellness", "Science"},
			hoursAgo:   78,
		},
		// Health & wellness + Sports
		{
			title:      "Starting Strength at 35: Six Month Update",
			content:    "Deadlift went from 60 kg to 120 kg. Squat from 50 kg to 100 kg. I am not a young athlete — I work a desk job and have two kids. Here is exactly what my programming looked like and what I wish I had known earlier.",
			authorIdx:  2, // carol
			categories: []string{"Health & wellness", "Sports"},
			hoursAgo:   65,
		},
		// Education + Science
		{
			title:      "Learning to Read Scientific Papers (Without a PhD)",
			content:    "Abstract first, then conclusion, then method — never introduction first. Learn the statistical vocabulary of your field. Find a paper someone has already explained and use it as a key. These three habits made me a confident reader of primary research.",
			authorIdx:  4, // eve
			categories: []string{"Education", "Science"},
			hoursAgo:   55,
		},
		// Entertainment + Sports
		{
			title:      "Why Formula 1 Became the World's Fastest Growing Sport",
			content:    "Drive to Survive clearly helped, but the deeper story is a decade of regulation changes that made races genuinely unpredictable again. Young drivers, new circuits, and a renewed focus on racing — not just engineering dominance — makes the current era special.",
			authorIdx:  5, // frank
			categories: []string{"Entertainment", "Sports"},
			hoursAgo:   45,
		},
		// Sports + Science
		{
			title:      "How Data Science Ate Football",
			content:    "Expected goals, progressive passes, press intensity — modern football analytics have moved from niche blog statistics to mainstream broadcast graphics in under a decade. I walk through what the numbers mean and which ones actually correlate with winning.",
			authorIdx:  1, // bob
			categories: []string{"Sports", "Science"},
			hoursAgo:   30,
		},
		// Science + Tech
		{
			title:      "Quantum Computing: Hype vs Reality in 2025",
			content:    "Quantum supremacy headlines keep coming, but practical quantum advantage for everyday problems remains years away. Here is an honest breakdown of where we actually are, which problems are genuinely well-suited for quantum algorithms, and what timelines look realistic.",
			authorIdx:  6, // grace
			categories: []string{"Science", "Tech"},
			hoursAgo:   15,
		},
	}

	type insertedPost struct {
		id       string
		authorID string
	}
	insertedPosts := make([]insertedPost, 0, len(postDefs))

	for _, p := range postDefs {
		id, err := uuid.NewV4()
		if err != nil {
			log.Printf("[seed] post uuid: %v", err)
			return
		}
		authorID := users[p.authorIdx].id.String()
		createdAt := time.Now().Add(-time.Duration(p.hoursAgo) * time.Hour)

		if _, err := db.Exec(
			`INSERT OR IGNORE INTO posts (id, user_id, title, content, created_at) VALUES (?, ?, ?, ?, ?)`,
			id.String(), authorID, p.title, p.content, createdAt,
		); err != nil {
			log.Printf("[seed] insert post %q: %v", p.title, err)
			return
		}

		for _, catName := range p.categories {
			catID := cat(catName)
			if catID == "" {
				continue
			}
			if _, err := db.Exec(
				`INSERT OR IGNORE INTO post_categories (post_id, category_id) VALUES (?, ?)`,
				id.String(), catID,
			); err != nil {
				log.Printf("[seed] post_categories %q/%q: %v", p.title, catName, err)
				return
			}
		}

		insertedPosts = append(insertedPosts, insertedPost{id: id.String(), authorID: authorID})
	}

	// --------------------------------------------------------------- comments
	type commentDef struct {
		postIdx   int
		authorIdx int
		content   string
	}

	commentDefs := []commentDef{
		// Post 0 — Welcome
		{0, 1, "Great to be here! Looking forward to some good discussions."},
		{0, 2, "Thanks for setting this up. Already found a couple of threads worth bookmarking."},
		{0, 3, "Pinning this as the go-to intro post. Exactly what a new community needs."},
		// Post 1 — Online Communities
		{1, 0, "The 'search before posting' rule is one I wish more people followed. Saved me hours of repeated explanations."},
		{1, 4, "Good point about giving back. Lurking is fine but the community thrives when people share."},
		{1, 5, "I'd add: be patient with newcomers. Everyone was new once."},
		{1, 6, "Couldn't agree more on asking specific questions. Vague questions get vague answers."},
		// Post 2 — Neovim
		{2, 0, "I've been on the fence about this for months. How long until you felt productive again?"},
		{2, 3, "Helix is worth looking at too if you want modal editing without the config rabbit hole."},
		{2, 5, "The Lazy.nvim ecosystem has genuinely matured. It's not 2019 Neovim anymore."},
		// Post 3 — GPT-4 vs Claude
		{3, 2, "Interesting. I've found Claude better at explaining code it didn't write. GPT-4 hallucinates library APIs more."},
		{3, 6, "What tasks did you use for the reasoning comparison? Curious about the methodology."},
		{3, 4, "Both are tools. Choosing one and learning to prompt it well matters more than the model gap."},
		{3, 0, "Have you tried Gemini 1.5 Pro for context-heavy tasks? The 1M token window changes some comparisons."},
		// Post 4 — Vinyl
		{4, 1, "Nothing beats the tactile experience of flipping a record. Streaming is convenient but soulless for serious listening."},
		{4, 5, "Any recommendations for a first turntable that doesn't ruin the record collection?"},
		// Post 5 — Sketching Challenge
		{5, 3, "Month six improvement — do you have before/after examples? Would love to see the progression."},
		{5, 1, "I tried something similar with photography. Consistency really is the whole game."},
		{5, 2, "What medium did you use most? Pencil, ink, digital?"},
		// Post 6 — Meal Prep
		{6, 4, "This changed my life too. The key insight for me was prepping components, not full meals."},
		{6, 6, "What's your go-to protein when cooking for the week? I keep defaulting to chicken and getting bored."},
		{6, 0, "Roasted chickpeas as a topper are underrated for adding variety mid-week."},
		// Post 7 — Street Food
		{7, 2, "Penang is genuinely one of the great food cities on earth. Char kway teow at 7am is the move."},
		{7, 5, "Did you make it to Chiang Mai's Saturday Night Market? The sai ua sausage changed me."},
		{7, 3, "Saving this whole post for my trip next year. This is exactly the kind of curation I needed."},
		{7, 1, "How did you handle the budget? SEA street food is cheap but flights add up."},
		// Post 8 — Solo Travel
		{8, 4, "The 'learn five phrases' tip is underrated. Even just 'thank you' and 'excuse me' in the local language shifts interactions."},
		{8, 2, "Booking late works for flights too if you're flexible. I got half-price on a KL to Tokyo leg."},
		// Post 9 — Museums Europe
		{9, 0, "Rijksmuseum is so good. The Night Watch room alone justifies the trip."},
		{9, 5, "The Pergamon tip is crucial — people are going to regret missing it before closure."},
		{9, 1, "D'Orsay > Louvre is correct. Less overwhelming, more cohesive, better light."},
		// Post 10 — Sleep Research
		{10, 3, "The chronotype point is huge. 'Night owls are lazy' is such a harmful myth."},
		{10, 6, "What's the most counterintuitive finding you came across? Mine was that naps don't ruin night sleep for most people."},
		{10, 4, "Morning light is the one habit I've added that actually moved the needle on sleep quality."},
		{10, 2, "Do you have a good paper on light and circadian rhythm for a non-scientist? Genuinely curious."},
		// Post 11 — Starting Strength
		{11, 5, "Those are solid numbers at any age. What did injury management look like? That's my main fear starting a barbell programme."},
		{11, 0, "This is the push I needed. Have been putting off starting because I feel too old. Clearly I'm wrong."},
		{11, 6, "How many days per week? And did you use a coach or just the book?"},
		// Post 12 — Reading Papers
		{12, 1, "The 'abstract then conclusion' trick is genuinely useful. Saves so much time on papers that turn out to be irrelevant."},
		{12, 3, "Statistical literacy is the bottleneck. P-values alone have caused so much confusion in public understanding of science."},
		{12, 4, "Do you have a recommendation for getting up to speed on statistics for someone with only high school maths?"},
		// Post 13 — Formula 1
		{13, 2, "Drive to Survive is good TV but it also seriously distorted some storylines. The core product — the racing — had to improve too."},
		{13, 0, "The Las Vegas GP was a step too far for me but I understand why they did it commercially."},
		{13, 6, "Young driver talent is genuinely absurd right now. Norris, Piastri, Antonelli — the next decade will be great."},
		// Post 14 — Football Data
		{14, 4, "The xG backlash is mostly from people who misunderstand what it's trying to measure. It's not a prediction of what should have happened."},
		{14, 5, "Press intensity stats are what I find most fascinating. PPDA is a metric that genuinely changed how I watch games."},
		{14, 2, "Any good resources for getting into football analytics without a data science background?"},
		{14, 1, "The Brentford model is the clearest proof that the data approach works at scale in the real world."},
		// Post 15 — Quantum Computing
		{15, 3, "Finally a level-headed take. The 'quantum will break encryption tomorrow' headlines are exhausting."},
		{15, 5, "What timelines do you think are realistic for fault-tolerant quantum computing on practical problems?"},
		{15, 0, "Good distinction between quantum supremacy demos and actual advantage. The gap there is enormous."},
	}

	// Map postIdx → inserted post ID
	type insertedComment struct {
		id     string
		postID string
	}
	insertedComments := make([]insertedComment, 0, len(commentDefs))

	for i, c := range commentDefs {
		if c.postIdx >= len(insertedPosts) {
			continue
		}
		id, err := uuid.NewV4()
		if err != nil {
			log.Printf("[seed] comment uuid: %v", err)
			return
		}
		postID := insertedPosts[c.postIdx].id
		authorID := users[c.authorIdx].id.String()
		createdAt := time.Now().Add(-time.Duration(len(commentDefs)-i) * 30 * time.Minute)

		if _, err := db.Exec(
			`INSERT OR IGNORE INTO comments (id, post_id, user_id, parent_id, content, depth, created_at) VALUES (?, ?, ?, NULL, ?, 0, ?)`,
			id.String(), postID, authorID, c.content, createdAt,
		); err != nil {
			log.Printf("[seed] insert comment: %v", err)
			return
		}
		insertedComments = append(insertedComments, insertedComment{id: id.String(), postID: postID})
	}

	// -------------------------------------------------------------- reactions
	// Post reactions: spread likes/dislikes naturally across users.
	// No user reacts to their own post (mirrors typical forum behaviour).
	type postReaction struct {
		postIdx      int
		reactorIdx   int
		reactionType string
	}

	postReactions := []postReaction{
		{0, 1, "like"}, {0, 2, "like"}, {0, 3, "like"}, {0, 4, "like"}, {0, 5, "like"},
		{1, 0, "like"}, {1, 2, "like"}, {1, 4, "like"}, {1, 3, "dislike"},
		{2, 0, "like"}, {2, 2, "like"}, {2, 4, "like"}, {2, 6, "dislike"},
		{3, 0, "like"}, {3, 1, "like"}, {3, 5, "like"}, {3, 6, "like"}, {3, 2, "dislike"},
		{4, 0, "like"}, {4, 2, "like"}, {4, 3, "like"}, {4, 6, "dislike"},
		{5, 0, "like"}, {5, 1, "like"}, {5, 4, "like"}, {5, 6, "like"},
		{6, 1, "like"}, {6, 3, "like"}, {6, 5, "like"}, {6, 6, "like"}, {6, 0, "dislike"},
		{7, 0, "like"}, {7, 1, "like"}, {7, 3, "like"}, {7, 4, "like"}, {7, 6, "like"},
		{8, 1, "like"}, {8, 3, "like"}, {8, 4, "like"}, {8, 2, "dislike"},
		{9, 1, "like"}, {9, 2, "like"}, {9, 4, "like"}, {9, 6, "like"},
		{10, 0, "like"}, {10, 1, "like"}, {10, 4, "like"}, {10, 5, "like"}, {10, 6, "like"},
		{11, 0, "like"}, {11, 3, "like"}, {11, 4, "like"}, {11, 6, "like"}, {11, 2, "dislike"},
		{12, 0, "like"}, {12, 1, "like"}, {12, 4, "like"}, {12, 5, "like"},
		{13, 0, "like"}, {13, 1, "like"}, {13, 3, "like"}, {13, 4, "like"}, {13, 2, "dislike"},
		{14, 0, "like"}, {14, 1, "like"}, {14, 2, "like"}, {14, 3, "like"}, {14, 6, "dislike"},
		{15, 0, "like"}, {15, 1, "like"}, {15, 2, "like"}, {15, 4, "like"}, {15, 6, "like"},
	}

	for _, pr := range postReactions {
		if pr.postIdx >= len(insertedPosts) {
			continue
		}
		// Skip if this user authored the post
		post := insertedPosts[pr.postIdx]
		reactorID := users[pr.reactorIdx].id.String()
		if post.authorID == reactorID {
			continue
		}
		if _, err := db.Exec(
			`INSERT OR IGNORE INTO post_reactions (user_id, post_id, reaction_type) VALUES (?, ?, ?)`,
			reactorID, post.id, pr.reactionType,
		); err != nil {
			log.Printf("[seed] post reaction: %v", err)
			return
		}
	}

	// Comment reactions
	type commentReaction struct {
		commentIdx   int
		reactorIdx   int
		reactionType string
	}

	commentReactions := []commentReaction{
		{0, 0, "like"}, {0, 3, "like"}, {0, 4, "like"},
		{1, 1, "like"}, {1, 5, "like"},
		{3, 2, "like"}, {3, 6, "like"},
		{5, 0, "like"}, {5, 3, "like"}, {5, 1, "dislike"},
		{7, 2, "like"}, {7, 4, "like"},
		{9, 1, "like"}, {9, 5, "like"},
		{11, 6, "like"}, {11, 0, "like"},
		{13, 3, "like"}, {13, 5, "like"}, {13, 2, "dislike"},
		{15, 4, "like"}, {15, 6, "like"},
		{17, 1, "like"}, {17, 3, "like"},
		{19, 2, "like"}, {19, 6, "like"},
		{21, 0, "like"}, {21, 5, "like"}, {21, 4, "dislike"},
		{23, 1, "like"}, {23, 3, "like"},
		{25, 2, "like"}, {25, 6, "like"},
		{27, 4, "like"}, {27, 0, "like"},
		{29, 1, "like"}, {29, 5, "like"},
		{31, 3, "like"}, {31, 6, "like"}, {31, 2, "dislike"},
		{33, 0, "like"}, {33, 4, "like"},
		{35, 1, "like"}, {35, 5, "like"},
		{37, 2, "like"}, {37, 6, "like"},
	}

	for _, cr := range commentReactions {
		if cr.commentIdx >= len(insertedComments) {
			continue
		}
		reactorID := users[cr.reactorIdx].id.String()
		commentID := insertedComments[cr.commentIdx].id
		if _, err := db.Exec(
			`INSERT OR IGNORE INTO comment_reactions (user_id, comment_id, reaction_type) VALUES (?, ?, ?)`,
			reactorID, commentID, cr.reactionType,
		); err != nil {
			log.Printf("[seed] comment reaction: %v", err)
			return
		}
	}

	log.Println("[seed] Done. Demo login → alice@forum.dev / password123")
}
