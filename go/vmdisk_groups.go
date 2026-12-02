package sdk

import (
	"context"
	"fmt"
	"sort"
	"strings"
)

// Hand-written, not touched by `make gen`.

// vmdiskGroupRefPrefix starts the name of every ref of a hibernation group. A
// ref is named prefix, group, "/" and endpoint.
const vmdiskGroupRefPrefix = "@group/"

// vmdiskGroupPageLimit is the most refs that the server returns in one page.
const vmdiskGroupPageLimit = 256

// VmDiskGroupEndpoint is one endpoint of a group: its name and the ref that
// holds the version of the endpoint.
type VmDiskGroupEndpoint struct {
	_        struct{} // callers must name fields
	Endpoint string
	Ref      VmDiskRef
}

// VmDiskGroup is a hibernation group and its endpoints, in the order of the
// refs.
type VmDiskGroup struct {
	_         struct{} // callers must name fields
	Name      string
	Endpoints []VmDiskGroupEndpoint
}

// ListGroups lists the hibernation groups of a fork, sorted by name. The server
// has no group call: the groups are the refs under the group prefix, so this
// pages through them and joins them by group name. A ref with a malformed group
// name is skipped. The server has no group delete call in the admin API.
func (s *VmDisksService) ListGroups(ctx context.Context, volumeID int64, forkName string) ([]VmDiskGroup, error) {
	byName := map[string]*VmDiskGroup{}
	after := ""
	for {
		page, err := s.ListRefs(ctx, volumeID, forkName, vmdiskGroupRefPrefix, "", after, vmdiskGroupPageLimit)
		if err != nil {
			return nil, fmt.Errorf("list group refs: %w", err)
		}
		for _, ref := range page.Items {
			group, endpoint, ok := splitGroupRef(ref.Name)
			if !ok {
				continue
			}
			g := byName[group]
			if g == nil {
				g = &VmDiskGroup{Name: group}
				byName[group] = g
			}
			g.Endpoints = append(g.Endpoints, VmDiskGroupEndpoint{Endpoint: endpoint, Ref: ref})
		}
		if page.Next == "" || page.Next == "0" || page.Next == after {
			break
		}
		after = page.Next
	}
	groups := make([]VmDiskGroup, 0, len(byName))
	for _, g := range byName {
		groups = append(groups, *g)
	}
	sort.Slice(groups, func(i, j int) bool { return groups[i].Name < groups[j].Name })
	return groups, nil
}

// splitGroupRef splits a group ref name into its group and endpoint. A group
// name has no "/", so the first "/" after the prefix ends the group.
func splitGroupRef(name string) (group, endpoint string, ok bool) {
	rest, found := strings.CutPrefix(name, vmdiskGroupRefPrefix)
	if !found {
		return "", "", false
	}
	group, endpoint, found = strings.Cut(rest, "/")
	if !found || group == "" || endpoint == "" {
		return "", "", false
	}
	return group, endpoint, true
}
