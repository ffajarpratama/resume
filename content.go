package main

import "html/template"

// Content transcribed from "Fajar Pratama Purwantoro Putra - Resume (2026) v3 (2).pdf"
// (source of truth, kept at repo root). Edit here, templates stay dumb.

type Profile struct {
	Name        string
	Title       string
	Location    string
	Email       string
	Phone       string
	// template.URL: html/template strips tel: hrefs from plain strings.
	PhoneHref template.URL
	WhatsAppURL string
	LinkedIn    string
	LinkedInURL string
	GitHub      string
	GitHubURL   string
	Summary     string
}

type SkillGroup struct {
	Label string
	Items []string
}

// ProjectEntry is a sub-project inside an Experience role. Org and
// Descriptor are optional and render as one muted meta line under Name.
type ProjectEntry struct {
	Name       string
	Org        string
	Descriptor string
	Bullets    []string
}

type Experience struct {
	Role     string
	Period   string
	Company  string
	Location string
	Projects []ProjectEntry
	Bullets  []string // direct bullets when no sub-projects (freelance, intern)
}

// Project is a filterable card distilled from an experience sub-project.
type Project struct {
	Name        string
	Org         string
	Description string
	Period      string
	// Category is the single language filter tag (Go/Node.js/PHP);
	// Stack is display-only tech-stack pills, never used for filtering.
	Category []string
	Stack    []string
}

type Education struct {
	Degree string
	Period string
	School string
}

var profile = Profile{
	Name:        "Fajar Pratama Purwantoro Putra",
	Title:       "Senior Backend Engineer",
	Location:    "Jakarta, Indonesia",
	Email:       "fajarpratama.dev@gmail.com",
	Phone:       "+62 822-4308-9903",
	PhoneHref:   "tel:+6282243089903",
	WhatsAppURL: "https://wa.me/6282243089903",
	LinkedIn:    "linkedin.com/in/ffajarpratama",
	LinkedInURL: "https://linkedin.com/in/ffajarpratama",
	GitHub:      "github.com/ffajarpratama",
	GitHubURL:   "https://github.com/ffajarpratama",
	Summary:     "Backend Engineer with 4.5+ years of experience building and scaling production Go services for platforms serving 290K+ registered users and processing 2M+ transactions. Experienced in backend architecture, distributed integrations, performance optimization, asynchronous processing, and automated data pipelines.",
}

var skills = []SkillGroup{
	{Label: "Languages & Frameworks", Items: []string{"Go (Chi, Fiber)", "Node.js (Fastify, Express.js)", "PHP (Laravel, Lumen)", "SQL"}},
	{Label: "Databases & Storage", Items: []string{"PostgreSQL", "MySQL", "MongoDB", "Redis"}},
	{Label: "Architecture & System", Items: []string{"Clean Architecture", "REST APIs", "Worker Pools", "Priority-Queue Schedulers", "Microservices"}},
	{Label: "Tools & Infrastructure", Items: []string{"Docker", "AWS (EC2, S3)", "Git", "Postman", "Bugsnag", "OpenTelemetry"}},
}

var experiences = []Experience{
	{
		Role:     "Senior Backend Developer",
		Period:   "Sep 2024 - Oct 2026",
		Company:  "Elemes Group",
		Location: "South Tangerang",
		Projects: []ProjectEntry{
			{
				Name:       "MUFApp & MUF Console",
				Org:        "Mandiri Utama Finance",
				Descriptor: "Automotive Financing Platform",
				Bullets: []string{
					"Architected and maintained 750+ REST API endpoints across 8 modules and 2 domains in a core Go backend service for an automotive financing platform serving 290K+ registered users and 52K+ MAU.",
					"Integrated 20+ partner APIs across core financing, OCR, and superapp gateways into a Go service layer using custom signed REST clients with standardized distributed tracing for end-to-end request visibility, processing 2M+ transactions (580K+/month at peak).",
					"Diagnosed and resolved a critical query-performance issue in scoreboard/leaderboard analytics by redesigning the query strategy from raw aggregation to materialized views, cutting latency from 1.6s to 10.8ms (99.3% reduction).",
					"Designed a push-notification dispatch pipeline that batched multicast messages per API call, delivering 3M+ notifications.",
					"Led and mentored junior engineers through task planning, technical breakdowns, and code reviews, maintaining code quality and consistent sprint delivery.",
				},
			},
			{
				Name:       "Leadsync",
				Org:        "Mandiri Utama Finance",
				Descriptor: "Leads Management System & Sales CRM",
				Bullets: []string{
					"Designed a leads lifecycle state machine with role-based access control across a multi-branch sales organization, handling 32K+ leads/month at peak, up from dozens per month.",
					"Developed and maintained scheduled workflows across daily, hourly, and weekly intervals, including a concurrent SFTP ingestion pipeline processing 348K+ orders over 29 months, and automated Google Sheets reporting for executive and branch operations.",
				},
			},
		},
	},
	{
		Role:     "Backend Developer",
		Period:   "Mar 2022 - Sep 2024",
		Company:  "Elemes Group",
		Location: "South Tangerang",
		Projects: []ProjectEntry{
			{
				Name:       "Kelas Bersama",
				Org:        "Tempo Institute",
				Descriptor: "Online Learning Platform",
				Bullets: []string{
					"Developed backend services for an online learning platform serving 5,000+ users using Fastify, MongoDB, Redis, and Docker.",
				},
			},
			{
				Name:       "Rewash",
				Descriptor: "Multi-outlet Laundry Franchise",
				Bullets: []string{
					"Maintained and scaled 10-15 PHP (Lumen) microservices distributed across 3 servers for a multi-outlet laundry franchise, powering POS transactions and real-time IoT device communication over MQTT.",
					"Diagnosed and resolved critical application-level performance bottlenecks across core service endpoints, cutting API response latency from ~5s to ~200ms (96% reduction).",
				},
			},
		},
	},
	{
		Role:     "Freelance Backend Engineer",
		Period:   "Dec 2024 - Sep 2026",
		Company:  "Independent",
		Location: "",
		Bullets: []string{
			"Designed and deployed a customer loyalty platform for Bright Gas, covering membership tiering, receipt validation, and dynamic point calculations, processing 7,700+ receipts and awarding 171K+ points for 600+ registered users.",
			"Designed and deployed a digital wedding invitation SaaS platform, covering invitation customization, order lifecycle management, payment processing, and automated financial reporting.",
		},
	},
	{
		Role:     "Backend Developer Intern",
		Period:   "Jan 2021 - Jul 2021",
		Company:  "Refactory",
		Location: "Yogyakarta",
		Bullets: []string{
			"Built internal HR tools (attendance tracking, room booking) using Laravel, Express.js, and MySQL within an Agile/Scrum framework.",
			"Published and maintained Postman API documentation to support integration with frontend and mobile applications.",
		},
	},
}

// Projects are distilled from experience sub-projects plus the
// user-maintained list in "[Fajar] Projects for Web Portfolio.md"
// (paraphrased; periods as recorded there). Freelance products are
// included, tagged by stack like everything else; Org is left empty
// when the product name already says it (meta line shows period only).
var projects = []Project{
	{
		Name:        "MUFApp & MUF Console",
		Org:         "Mandiri Utama Finance",
		Description: "Core Go backend for an automotive financing platform serving 290K+ users: 750+ REST endpoints, 20+ partner integrations, and 2M+ transactions. Also SFTP core synchronization, materialized-view analytics, and a batch worker dispatching 3M+ push notifications.",
		Period:      "Oct 2023 - Oct 2026",
		Category:    []string{"Go"},
		Stack:       []string{"Go", "PostgreSQL", "MongoDB", "Redis"},
	},
	{
		Name:        "Leadsync",
		Org:         "Mandiri Utama Finance",
		Description: "Multi-branch leads management and sales CRM handling 32K+ leads/month. Features a lead lifecycle state machine with RBAC, cross-service sync with MUFApp, concurrent SFTP ingestion of 348K+ orders, and a real-time credit simulation calculator.",
		Period:      "Jul 2024 - Oct 2026",
		Category:    []string{"Go"},
		Stack:       []string{"Go", "PostgreSQL", "MongoDB"},
	},
	{
		Name:        "Kelas Bersama",
		Org:         "Tempo Institute",
		Description: "Online learning platform for 5,000+ learners and partner instructors. Built enrollment, multi-partner webinars, an automated revenue profit-sharing engine, e-signed certifications, and Midtrans partner payouts.",
		Period:      "Mar 2022 - Aug 2023",
		Category:    []string{"Node.js"},
		Stack:       []string{"Fastify", "MongoDB", "Redis", "Midtrans"},
	},
	{
		Name:        "Rewash",
		Description: "10-15 PHP (Lumen) microservices across 3 servers powering POS and real-time IoT over MQTT; API latency cut from ~5s to ~200ms.",
		Period:      "Oct 2022 - Jul 2023",
		Category:    []string{"PHP"},
		Stack:       []string{"Lumen", "MySQL", "MongoDB", "MQTT"},
	},
	{
		Name:        "Lajoe Store & POS",
		Description: "Unified marketplace and offline POS backend for preloved retail, synchronizing online orders with Jabodetabek store operations via Xendit payments and SiCepat shipping.",
		Period:      "Aug 2023 - Aug 2024",
		Category:    []string{"Go"},
		Stack:       []string{"Go", "MySQL", "Redis", "Xendit"},
	},
	{
		Name:        "Dokumo",
		Description: "Enterprise document management system with division-based access control and structured e-signature approvals, plus OpenAI-powered text extraction and document summarization.",
		Period:      "Aug 2025",
		Category:    []string{"Go"},
		Stack:       []string{"Go", "PostgreSQL", "OpenAI"},
	},
	{
		Name:        "Masmiinah",
		Description: "Multi-tenant sharia community finance SaaS with donation and zakat modules, immutable ledgers for transparent fund tracking, and real-time notifications.",
		Period:      "Sep 2023 - Feb 2025",
		Category:    []string{"Go"},
		Stack:       []string{"Go", "MySQL"},
	},
	{
		Name:        "Bright Gas Loyalty Platform",
		Org:         "Independent (Freelance)",
		Description: "End-to-end loyalty platform with membership tiering, receipt validation, and dynamic point calculations — 7,700+ receipts and 171K+ points for 600+ users. Production infrastructure provisioned and hardened on VPS from scratch.",
		Period:      "Sep 2025 - Sep 2026",
		Category:    []string{"Go"},
		Stack:       []string{"Go", "PostgreSQL", "Docker"},
	},
	{
		Name:        "Anggun Praya",
		Org:         "Independent (Freelance)",
		Description: "Digital wedding invitation SaaS with customizable invitation templates, end-to-end order lifecycle management, online payments, and automated financial reporting.",
		Period:      "Dec 2024 - Apr 2026",
		Category:    []string{"Go"},
		Stack:       []string{"Go", "PostgreSQL", "Docker"},
	},
	{
		Name:        "Hookd",
		Org:         "Personal Project",
		Description: "Webhook delivery middleware built on the transactional outbox pattern, with idempotent request processing, exponential backoff with jitter retries, and dead-letter queue handling.",
		Period:      "Oct 2026 - Present",
		Category:    []string{"Go"},
		Stack:       []string{"Go", "PostgreSQL"},
	},
	{
		Name:        "OASYS",
		Org:         "Refactory",
		Description: "Internal HR system covering employee records, attendance tracking, and leave workflows, with Postman API documentation for the frontend and mobile teams.",
		Period:      "Mar 2021 - Jul 2021",
		Category:    []string{"PHP"},
		Stack:       []string{"Laravel", "MySQL"},
	},
}

// projectFilters is the ordered filter list rendered by templates. "All" matches everything.
var projectFilters = []string{"All", "Go", "Node.js", "PHP"}

func filterProjects(tag string) []Project {
	if tag == "" || tag == "All" {
		return projects
	}
	out := make([]Project, 0, len(projects))
	for _, p := range projects {
		for _, t := range p.Category {
			if t == tag {
				out = append(out, p)
				break
			}
		}
	}
	return out
}

func validTag(tag string) bool {
	if tag == "" {
		return true
	}
	for _, f := range projectFilters {
		if f == tag {
			return true
		}
	}
	return false
}

var education = Education{
	Degree: "Bachelor of Science in Informatics",
	Period: "2017 - 2021",
	School: "Universitas Islam Indonesia, Yogyakarta",
}
