package seed

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

// SeedDevOpsMap seeds the DevOps/SRE curated competency map.
// Idempotent — safe to call multiple times.
func SeedDevOpsMap(ctx context.Context, pool *pgxpool.Pool) error {
	// --- Map ---
	mapID := upsertUUID(ctx, pool, `
		INSERT INTO competency_maps (slug, name, description, map_type, is_active)
		VALUES ('devops-sre-v2', 'DevOps/SRE', 'Curated competency map for DevOps and Site Reliability Engineering', 'curated', TRUE)
		ON CONFLICT (slug) DO UPDATE SET is_active = TRUE
		RETURNING id
	`)
	if mapID == "" {
		return fmt.Errorf("failed to get or create competency map")
	}

	// ============================================================
	// Domain 1 — Linux
	// ============================================================
	linuxID := upsertUUID(ctx, pool, `
		INSERT INTO map_domains (map_id, slug, name, description, sort_order)
		VALUES ($1, 'linux', 'Linux', 'Linux system administration and internals', 1)
		ON CONFLICT (map_id, slug) DO UPDATE SET name = EXCLUDED.name
		RETURNING id
	`, mapID)

	// Category 1.1 — Process Fundamentals
	procCatID := upsertUUID(ctx, pool, `
		INSERT INTO skill_categories (domain_id, slug, name, description, sort_order)
		VALUES ($1, 'process-fundamentals', 'Process Fundamentals', 'Understanding Linux processes from boot to shutdown', 1)
		ON CONFLICT (domain_id, slug) DO UPDATE SET name = EXCLUDED.name
		RETURNING id
	`, linuxID)

	procSkills := insertSkills(ctx, pool, procCatID, []skillDef{
		{slug: "what-is-a-process", name: "What Is a Process", skillType: "CONCEPT", sessionType: "Written", maxLevel: 2, sortOrder: 1,
			levels: []levelDef{
				{level: 1, desc: "Define what a process is and how it differs from a program"},
				{level: 2, desc: "Explain process lifecycle: fork, exec, exit, wait"},
			}},
		{slug: "ps", name: "ps", skillType: "CMD", sessionType: "Terminal", maxLevel: 3, sortOrder: 2,
			levels: []levelDef{
				{level: 1, desc: "Run ps aux and identify key columns (PID, CPU, MEM)"},
				{level: 2, desc: "Use ps with custom format specifiers and filtering"},
				{level: 3, desc: "Combine ps with grep, awk, and sort for ad-hoc analysis"},
			}},
		{slug: "proc-filesystem", name: "proc Filesystem", skillType: "CONCEPT", sessionType: "Terminal", maxLevel: 3, sortOrder: 3,
			levels: []levelDef{
				{level: 1, desc: "Navigate /proc and read basic process info from /proc/{pid}/status"},
				{level: 2, desc: "Interpret /proc/{pid}/fd, /proc/{pid}/maps, and /proc/{pid}/environ"},
				{level: 3, desc: "Use /proc entries to debug production issues (fd leaks, memory mapping)"},
			}},
		{slug: "process-states", name: "Process States", skillType: "CONCEPT", sessionType: "Written", maxLevel: 3, sortOrder: 4,
			levels: []levelDef{
				{level: 1, desc: "List the Linux process states (R, S, D, Z, T, X) and what each means"},
				{level: 2, desc: "Identify why processes enter uninterruptible sleep (D) and zombie (Z) states"},
				{level: 3, desc: "Diagnose and resolve D-state and Z-state processes in production"},
			}},
		{slug: "top-htop", name: "top / htop", skillType: "CMD", sessionType: "Terminal", maxLevel: 2, sortOrder: 5,
			levels: []levelDef{
				{level: 1, desc: "Run top, sort by CPU and memory, identify resource-heavy processes"},
				{level: 2, desc: "Use htop interactive features: tree view, filtering, and process management"},
			}},
	})

	// Category 1.2 — Memory Internals
	memCatID := upsertUUID(ctx, pool, `
		INSERT INTO skill_categories (domain_id, slug, name, description, sort_order)
		VALUES ($1, 'memory-internals', 'Memory Internals', 'Linux memory management and troubleshooting', 2)
		ON CONFLICT (domain_id, slug) DO UPDATE SET name = EXCLUDED.name
		RETURNING id
	`, linuxID)

	memSkills := insertSkills(ctx, pool, memCatID, []skillDef{
		{slug: "virtual-memory", name: "Virtual Memory", skillType: "CONCEPT", sessionType: "Written", maxLevel: 3, sortOrder: 1,
			levels: []levelDef{
				{level: 1, desc: "Explain virtual memory and the difference between physical and virtual memory"},
				{level: 2, desc: "Describe how page tables, swapping, and demand paging work"},
				{level: 3, desc: "Analyze memory pressure and interpret /proc/meminfo and /proc/vmstat"},
			}},
		{slug: "memory-pressure-psi", name: "Memory Pressure / PSI", skillType: "CONCEPT", sessionType: "Terminal", maxLevel: 3, sortOrder: 2,
			levels: []levelDef{
				{level: 1, desc: "Define memory pressure and explain what Pressure Stall Information (PSI) measures"},
				{level: 2, desc: "Read /proc/pressure/memory and interpret full, some, and avg metrics"},
				{level: 3, desc: "Set up PSI monitoring to trigger alerts before OOM occurs"},
			}},
		{slug: "oom-killer", name: "OOM Killer", skillType: "CONCEPT", sessionType: "Written", maxLevel: 3, sortOrder: 3,
			levels: []levelDef{
				{level: 1, desc: "Explain when the OOM killer activates and how it selects processes"},
				{level: 2, desc: "Interpret dmesg OOM logs and identify the killed process and triggering conditions"},
				{level: 3, desc: "Tune oom_score_adj and configure systemd OOM handling to protect critical services"},
			}},
		{slug: "dmesg", name: "dmesg", skillType: "CMD", sessionType: "Terminal", maxLevel: 2, sortOrder: 4,
			levels: []levelDef{
				{level: 1, desc: "Run dmesg to view kernel ring buffer messages"},
				{level: 2, desc: "Filter dmesg output by facility and level to diagnose hardware and driver issues"},
			}},
	})

	// ============================================================
	// Domain 2 — Docker
	// ============================================================
	dockerID := upsertUUID(ctx, pool, `
		INSERT INTO map_domains (map_id, slug, name, description, sort_order)
		VALUES ($1, 'docker', 'Docker', 'Container fundamentals with Docker', 2)
		ON CONFLICT (map_id, slug) DO UPDATE SET name = EXCLUDED.name
		RETURNING id
	`, mapID)

	// Category 2.1 — Container Lifecycle
	contCatID := upsertUUID(ctx, pool, `
		INSERT INTO skill_categories (domain_id, slug, name, description, sort_order)
		VALUES ($1, 'container-lifecycle', 'Container Lifecycle', 'Building, running, and debugging containers', 1)
		ON CONFLICT (domain_id, slug) DO UPDATE SET name = EXCLUDED.name
		RETURNING id
	`, dockerID)

	dockerSkills := insertSkills(ctx, pool, contCatID, []skillDef{
		{slug: "what-is-a-container", name: "What Is a Container", skillType: "CONCEPT", sessionType: "Written", maxLevel: 2, sortOrder: 1,
			levels: []levelDef{
				{level: 1, desc: "Define a container and explain how it differs from a virtual machine"},
				{level: 2, desc: "Describe the building blocks: namespaces, cgroups, union filesystems"},
			}},
		{slug: "docker-run", name: "docker run", skillType: "CMD", sessionType: "Terminal", maxLevel: 3, sortOrder: 2,
			levels: []levelDef{
				{level: 1, desc: "Run a basic container with docker run and understand the lifecycle"},
				{level: 2, desc: "Mount volumes, set environment variables, and expose ports"},
				{level: 3, desc: "Use resource constraints (--memory, --cpus), restart policies, and entrypoint overrides"},
			}},
		{slug: "docker-inspect", name: "docker inspect", skillType: "CMD", sessionType: "Terminal", maxLevel: 2, sortOrder: 3,
			levels: []levelDef{
				{level: 1, desc: "Use docker inspect to explore container configuration and state"},
				{level: 2, desc: "Extract specific fields with --format and debug container networking and mounts"},
			}},
		{slug: "pid-1-problem", name: "PID 1 Problem", skillType: "PATTERN", sessionType: "Written", maxLevel: 3, sortOrder: 4,
			levels: []levelDef{
				{level: 1, desc: "Explain why PID 1 has special signal-handling semantics in containers"},
				{level: 2, desc: "Describe how zombie processes accumulate and why they are problematic"},
				{level: 3, desc: "Use tini or dumb-init as container entrypoint to solve the PID 1 problem"},
			}},
	})

	// ============================================================
	// Domain 3 — Incident Response
	// ============================================================
	irID := upsertUUID(ctx, pool, `
		INSERT INTO map_domains (map_id, slug, name, description, sort_order)
		VALUES ($1, 'incident-response', 'Incident Response', 'Technical incident diagnosis, escalation, and resolution', 3)
		ON CONFLICT (map_id, slug) DO UPDATE SET name = EXCLUDED.name
		RETURNING id
	`, mapID)

	// Category 3.1 — Technical Diagnosis
	diagCatID := upsertUUID(ctx, pool, `
		INSERT INTO skill_categories (domain_id, slug, name, description, sort_order)
		VALUES ($1, 'technical-diagnosis', 'Technical Diagnosis', 'Systematic approach to diagnosing production incidents', 1)
		ON CONFLICT (domain_id, slug) DO UPDATE SET name = EXCLUDED.name
		RETURNING id
	`, irID)

	irSkills := insertSkills(ctx, pool, diagCatID, []skillDef{
		{slug: "hypothesis-driven-diagnosis", name: "Hypothesis-Driven Diagnosis", skillType: "PATTERN", sessionType: "Written", maxLevel: 3, sortOrder: 1,
			levels: []levelDef{
				{level: 1, desc: "Formulate a clear hypothesis when investigating an incident"},
				{level: 2, desc: "Design targeted experiments to confirm or disprove each hypothesis"},
				{level: 3, desc: "Execute systematic elimination across the stack (app → network → OS → hardware) under time pressure"},
			}},
		{slug: "blast-radius-assessment", name: "Blast Radius Assessment", skillType: "JUDGMENT", sessionType: "Written", maxLevel: 3, sortOrder: 2,
			levels: []levelDef{
				{level: 1, desc: "Define blast radius and identify which users/services are impacted"},
				{level: 2, desc: "Trace dependency chains to determine secondary impact"},
				{level: 3, desc: "Make containment decisions that minimize blast radius while maintaining service"},
			}},
	})

	// Category 3.2 — Judgment
	judgeCatID := upsertUUID(ctx, pool, `
		INSERT INTO skill_categories (domain_id, slug, name, description, sort_order)
		VALUES ($1, 'judgment', 'Judgment', 'Decision-making during high-pressure incidents', 2)
		ON CONFLICT (domain_id, slug) DO UPDATE SET name = EXCLUDED.name
		RETURNING id
	`, irID)

	judgeSkills := insertSkills(ctx, pool, judgeCatID, []skillDef{
		{slug: "escalation-decision", name: "Escalation Decision", skillType: "JUDGMENT", sessionType: "Written", maxLevel: 3, sortOrder: 1,
			levels: []levelDef{
				{level: 1, desc: "Identify situations that require escalation to senior engineers or management"},
				{level: 2, desc: "Structure escalation communications with clear severity, impact, and requested help"},
				{level: 3, desc: "Balance speed of escalation against incident criticality without over-escalating"},
			}},
		{slug: "roll-back-vs-push-forward", name: "Roll Back vs. Push Forward", skillType: "JUDGMENT", sessionType: "Written", maxLevel: 4, sortOrder: 2,
			levels: []levelDef{
				{level: 1, desc: "Explain when to roll back a deployment vs. pushing a forward fix"},
				{level: 2, desc: "Evaluate the risk and time-to-fix of each approach based on the specific failure"},
				{level: 3, desc: "Make a rapid call under uncertainty with incomplete information"},
				{level: 4, desc: "Lead a post-incident review that identifies process improvements for future rollback/fix-forward decisions"},
			}},
	})

	// ============================================================
	// Prerequisites
	// ============================================================
	// Build lookup: "category_slug:skill_slug" -> skill UUID
	lookup := make(map[string]string)
	for _, s := range procSkills {
		lookup["process-fundamentals:"+s.slug] = s.id
	}
	for _, s := range memSkills {
		lookup["memory-internals:"+s.slug] = s.id
	}
	for _, s := range dockerSkills {
		lookup["container-lifecycle:"+s.slug] = s.id
	}
	for _, s := range irSkills {
		lookup["technical-diagnosis:"+s.slug] = s.id
	}
	for _, s := range judgeSkills {
		lookup["judgment:"+s.slug] = s.id
	}

	prereqSpecs := []struct{ skill, prereq string; hard bool }{
		// Process Fundamentals
		{"process-fundamentals:ps", "process-fundamentals:what-is-a-process", true},
		{"process-fundamentals:proc-filesystem", "process-fundamentals:what-is-a-process", true},
		{"process-fundamentals:process-states", "process-fundamentals:what-is-a-process", true},
		{"process-fundamentals:top-htop", "process-fundamentals:ps", false},
		// Memory Internals
		{"memory-internals:memory-pressure-psi", "memory-internals:virtual-memory", true},
		{"memory-internals:oom-killer", "memory-internals:virtual-memory", true},
		{"memory-internals:oom-killer", "memory-internals:memory-pressure-psi", true},
		{"memory-internals:dmesg", "memory-internals:virtual-memory", false},
		// Docker
		{"container-lifecycle:docker-run", "container-lifecycle:what-is-a-container", true},
		{"container-lifecycle:docker-inspect", "container-lifecycle:docker-run", false},
		{"container-lifecycle:pid-1-problem", "container-lifecycle:what-is-a-container", true},
	}

	for _, p := range prereqSpecs {
		skillID := lookup[p.skill]
		prereqID := lookup[p.prereq]
		if skillID == "" || prereqID == "" {
			continue
		}
		_, _ = pool.Exec(ctx, `
			INSERT INTO skill_prerequisites (skill_id, prereq_id, is_hard)
			VALUES ($1, $2, $3)
			ON CONFLICT (skill_id, prereq_id) DO NOTHING
		`, skillID, prereqID, p.hard)
	}

	return nil
}

// --- helper types and functions ---

type levelDef struct {
	level int
	desc  string
}

type skillDef struct {
	slug        string
	name        string
	skillType   string
	sessionType string
	maxLevel    int
	sortOrder   int
	levels      []levelDef
}

type skillResult struct {
	id   string
	slug string
}

func upsertUUID(ctx context.Context, pool *pgxpool.Pool, query string, args ...any) string {
	var id string
	err := pool.QueryRow(ctx, query, args...).Scan(&id)
	if err != nil {
		return ""
	}
	return id
}

func insertSkills(ctx context.Context, pool *pgxpool.Pool, catID string, defs []skillDef) []skillResult {
	var results []skillResult
	for _, d := range defs {
		id := upsertUUID(ctx, pool, `
			INSERT INTO skills (category_id, slug, name, description, skill_type, session_type, max_level, sort_order)
			VALUES ($1, $2, $3, '', $4, $5, $6, $7)
			ON CONFLICT (category_id, slug) DO UPDATE SET name = EXCLUDED.name
			RETURNING id
		`, catID, d.slug, d.name, d.skillType, d.sessionType, d.maxLevel, d.sortOrder)
		if id == "" {
			continue
		}
		results = append(results, skillResult{id: id, slug: d.slug})

		for _, l := range d.levels {
			_, _ = pool.Exec(ctx, `
				INSERT INTO skill_levels (skill_id, level, description)
				VALUES ($1, $2, $3)
				ON CONFLICT (skill_id, level) DO UPDATE SET description = EXCLUDED.description
			`, id, l.level, l.desc)
		}
	}
	return results
}
