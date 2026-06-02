package seed

import (
	"context"
	"fmt"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
)

func SeedLabEnvironments(ctx context.Context, pool *pgxpool.Pool) error {
	var count int
	if err := pool.QueryRow(ctx, "SELECT COUNT(*) FROM lab_environments").Scan(&count); err != nil {
		return fmt.Errorf("seed lab: %w", err)
	}
	if count > 0 {
		log.Println("seed: lab_environments already populated, skipping")
		return nil
	}

	type env struct {
		slug, name, topic, difficulty, sessionType, description, objectives, hints string
	}
	envs := []env{
		{
			slug: "linux-oom-kill", name: "Container OOM Kill",
			topic: "linux", difficulty: "senior", sessionType: "terminal",
			description: "A Node.js container named checkout-7f9 has been restarting every ~40 minutes for 6 hours. The host has 24 GB free. The on-call engineer closed the alert as transient twice. It is not transient.",
			objectives: `[{"id":"o1","text":"Confirm this is an OOM kill, not an application crash"},{"id":"o2","text":"Identify which cgroup limit is being enforced"},{"id":"o3","text":"Read the kernel ring buffer evidence"},{"id":"o4","text":"Propose and explain the fix"}]`,
			hints:     `["Exit codes above 128 mean the process was killed by a signal. 137 = 128 + 9 (SIGKILL).","The host having free memory is irrelevant. Containers run under cgroup limits.","dmesg -T | grep -i 'killed process' — this is always your first command."]`,
		},
		{
			slug: "linux-disk-full-ghost", name: "Disk Full — du Shows Nothing",
			topic: "linux", difficulty: "mid", sessionType: "terminal",
			description: "df -h shows / at 97%. du -sh /* shows only 3.8 GB used. The application team is getting ENOSPC errors. An earlier SRE ran df, saw 97%, ran du, got confused, and closed the ticket as filesystem corruption. The server has not been rebooted.",
			objectives: `[{"id":"o1","text":"Explain the discrepancy between df and du"},{"id":"o2","text":"Identify the process holding the deleted file descriptor open"},{"id":"o3","text":"Recover the space without rebooting"}]`,
			hints:     `["df shows disk blocks used. du shows file sizes. They can differ when files are deleted but still held open.","lsof | grep deleted — shows files deleted from the filesystem but still open by a process.","The process holding the file open keeps the space allocated. Restarting it releases the space."]`,
		},
		{
			slug: "docker-network-isolation", name: "Containers Cannot Reach Each Other",
			topic: "docker", difficulty: "mid", sessionType: "terminal",
			description: "api-service cannot reach db-service. Both containers are on the same host. docker ps shows both running and healthy.",
			objectives: `[{"id":"o1","text":"Identify the Docker network mode in use"},{"id":"o2","text":"Explain why the containers cannot communicate"},{"id":"o3","text":"Describe the fix and verify connectivity"}]`,
			hints:     `["docker inspect <container> shows the network configuration in the NetworkSettings section.","Default bridge network does not provide DNS resolution by name. User-defined networks do.","docker network create mynet && docker run --network mynet ... enables name resolution."]`,
		},
		{
			slug: "linux-fd-exhaustion", name: "File Descriptor Exhaustion",
			topic: "linux", difficulty: "senior", sessionType: "terminal",
			description: "Application is throwing EMFILE errors. The system ulimit -n shows 65536. The service owner says nothing changed. The errors started 2 hours ago.",
			objectives: `[{"id":"o1","text":"Distinguish system-wide limits from per-process limits"},{"id":"o2","text":"Identify the process holding excessive file descriptors"},{"id":"o3","text":"Explain the fix without a restart"}]`,
			hints:     `["ulimit -n shows the shell's limit, not the process's. Check /proc/<PID>/limits for the actual process limit.","ls /proc/<PID>/fd | wc -l — counts open FDs for a specific process.","Systemd unit files set LimitNOFILE independently of the system ulimit."]`,
		},
		{
			slug: "incident-friday-deploy", name: "Friday Deploy Decision",
			topic: "incident", difficulty: "senior", sessionType: "written",
			description: "Your teammate Aisha wants to ship a database schema migration to production at 4pm on a Friday. The migration adds a non-nullable column to the orders table with no default value. It has been reviewed and tested in staging. She is asking if you think it's fine to proceed.",
			objectives: `[{"id":"w1","text":"Identify the specific risks of this scenario"},{"id":"w2","text":"Give a clear recommendation with reasoning"},{"id":"w3","text":"Describe conditions or mitigations if proceeding"}]`,
			hints:     `[]`,
		},
		{
			slug: "incident-comms-outage", name: "Write an Incident Slack Message",
			topic: "incident", difficulty: "mid", sessionType: "written",
			description: "The payment service has been returning 503 errors for 8 minutes. You have confirmed it is not the database. You suspect a memory leak in the latest deploy 45 minutes ago. Engineers are investigating. Write the incident Slack message to post in #incidents right now.",
			objectives: `[{"id":"c1","text":"State what is happening and who is affected"},{"id":"c2","text":"Communicate what is known and what is not known"},{"id":"c3","text":"State what is being done and when the next update is"}]`,
			hints:     `[]`,
		},
	}

	for _, e := range envs {
		_, err := pool.Exec(ctx, `
			INSERT INTO lab_environments (slug, name, topic, difficulty, session_type, description, objectives, hints)
			VALUES ($1, $2, $3, $4, $5, $6, $7::jsonb, $8::jsonb)
			ON CONFLICT (slug) DO NOTHING
		`, e.slug, e.name, e.topic, e.difficulty, e.sessionType, e.description, e.objectives, e.hints)
		if err != nil {
			return fmt.Errorf("seed lab env %q: %w", e.slug, err)
		}
	}

	log.Println("seed: seeded 6 lab environments (4 terminal, 2 written)")
	return nil
}
