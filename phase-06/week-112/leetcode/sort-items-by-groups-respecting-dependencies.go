func sortItems(n int, m int, group []int, beforeItems [][]int) []int {
    // topological sorting

	// assign every node a group, create a new group for the ones that don't have one
	m = slices.Max(group)
	for i, g := range group {
		if g == -1 {
			group[i] = m + 1
			m++
		}

	}

	// create directed edges across groups denoting precedence
	// and take note of of in-group edges as well

	group_graph := make(map[int][]int)
	deg_group_graph := make(map[int]int)

	node_graph := make(map[int][]int)
	deg_node_graph := make(map[int]int)

	for u, vs := range beforeItems {
		groupu := group[u]
		for _, v := range vs {
			groupv := group[v]

			if _, ok := node_graph[v]; !ok {
				node_graph[v] = make([]int, 0)
			}

			node_graph[v] = append(node_graph[v], u)

			deg_node_graph[u]++

			if groupv != groupu {
				if _, ok := group_graph[groupv]; !ok {
					group_graph[groupv] = make([]int, 0)
				}

				group_graph[groupv] = append(group_graph[groupv], groupu)

				deg_group_graph[groupu]++
			}

		}
	}

	// use topolgical sorting to order the groups; if cycle (len != n), return []
	sorted_groups := make([]int, 0)

	zero_groups := make([]int, 0)

	for k := 0; k <= m; k++ {
		if deg, _ := deg_group_graph[k]; deg == 0 {
			zero_groups = append(zero_groups, k)
		}
	}

	for len(zero_groups) > 0 {

		l := len(zero_groups)
		for i := 0; i < l; i++ {
			node := zero_groups[i]

			sorted_groups = append(sorted_groups, node)

			for _, nei := range group_graph[node] {
				deg_group_graph[nei]--
				if deg_group_graph[nei] == 0 {
					zero_groups = append(zero_groups, nei)
				}
			}
		}

		zero_groups = zero_groups[l:]
	}

	if len(sorted_groups) != m+1 {
		return []int{}
	}

	// use topological sorting to order the nodes within each group, if cycle return []
	sorted_nodes := make([]int, 0)

	zero_nodes := make([]int, 0)

	for k := 0; k < n; k++ {
		if deg, _ := deg_node_graph[k]; deg == 0 {
			zero_nodes = append(zero_nodes, k)
		}
	}

	for len(zero_nodes) > 0 {

		l := len(zero_nodes)
		for i := 0; i < l; i++ {
			node := zero_nodes[i]

			sorted_nodes = append(sorted_nodes, node)

			for _, nei := range node_graph[node] {
				deg_node_graph[nei]--
				if deg_node_graph[nei] == 0 {
					zero_nodes = append(zero_nodes, nei)
				}
			}
		}

		zero_nodes = zero_nodes[l:]
	}

	if len(sorted_nodes) != n {
		return []int{}
	}

	// enumerate the nodes, group by group
	grouped_nodes := make(map[int][]int)
	for _, u := range sorted_nodes {
		groupu := group[u]
		if _, ok := grouped_nodes[groupu]; !ok {
			grouped_nodes[groupu] = make([]int, 0)
		}

		grouped_nodes[groupu] = append(grouped_nodes[groupu], u)
	}

	res := make([]int, 0)
	for _, g := range sorted_groups {
		for _, node := range grouped_nodes[g] {
			res = append(res, node)
		}
	}

	return res
}
