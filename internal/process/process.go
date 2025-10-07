package process

import (
	"context"
	"errors"
	"sort"

	ps "github.com/shirou/gopsutil/v4/process"
)

type Proc struct {
	PID        int32   `json:"pid"`
	PPID       int32   `json:"ppid"`
	Name       string  `json:"name"`
	Exe        string  `json:"exe"`
	Cmdline    string  `json:"cmdline"`
	Username   string  `json:"username"`
	CreateTime int64   `json:"createTime"`
	CPU        float64 `json:"cpuPercent"`
	MemBytes   uint64  `json:"memBytes"`
}

func List(ctx context.Context) ([]Proc, error) {
	pids, err := ps.PidsWithContext(ctx)
	if err != nil { return nil, err }
	procs := make([]Proc, 0, len(pids))
	for _, pid := range pids {
		p, err := ps.NewProcessWithContext(ctx, pid)
		if err != nil { continue }
		name, _ := p.NameWithContext(ctx)
		exe, _ := p.ExeWithContext(ctx)
		cmd, _ := p.CmdlineWithContext(ctx)
		user, _ := p.UsernameWithContext(ctx)
		ppid, _ := p.PpidWithContext(ctx)
		ct, _ := p.CreateTimeWithContext(ctx)
		cpu, _ := p.CPUPercentWithContext(ctx)
		memInfo, _ := p.MemoryInfoWithContext(ctx)
		var mem uint64
		if memInfo != nil { mem = memInfo.RSS }
		procs = append(procs, Proc{PID: pid, PPID: ppid, Name: name, Exe: exe, Cmdline: cmd, Username: user, CreateTime: ct, CPU: cpu, MemBytes: mem})
	}
	sort.Slice(procs, func(i, j int) bool { return procs[i].PID < procs[j].PID })
	return procs, nil
}

// KillTree kills the process and its descendants best-effort.
func KillTree(ctx context.Context, pid int32) error {
	// build parent->children map
	list, err := List(ctx)
	if err != nil { return err }
	children := map[int32][]int32{}
	for _, pr := range list {
		children[pr.PPID] = append(children[pr.PPID], pr.PID)
	}
	order := postOrder(children, pid)
	if len(order) == 0 { return errors.New("pid not found or no access") }
	// kill children first
	for i := len(order)-1; i >= 0; i-- {
		_ = killPID(order[i])
	}
	// final attempt to kill root
	return killPID(pid)
}

func postOrder(tree map[int32][]int32, root int32) []int32 {
	var out []int32
	var dfs func(int32)
	dfs = func(n int32) {
		for _, c := range tree[n] { dfs(c) }
		out = append(out, n)
	}
	dfs(root)
	return out
}
