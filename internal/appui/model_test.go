package appui

import (
	"slices"
	"testing"
)

func requestIDs(nodes []*treeNode) []string {
	var ids []string
	var walk func([]*treeNode)
	walk = func(list []*treeNode) {
		for _, node := range list {
			if node.request != nil {
				ids = append(ids, node.request.id)
				continue
			}
			walk(node.children)
		}
	}
	walk(nodes)
	return ids
}

func TestFilterTree(t *testing.T) {
	collections, _, _, _, _, _ := newDemoWorkspace()

	all := requestIDs(filterTree(collections, ""))
	if len(all) != 5 {
		t.Fatalf("unfiltered tree has %d requests, want 5", len(all))
	}

	orders := requestIDs(filterTree(collections, "订单"))
	if !slices.Equal(orders, []string{"req-orders"}) {
		t.Fatalf("订单 filter = %v, want [req-orders]", orders)
	}

	ws := requestIDs(filterTree(collections, "websocket"))
	if !slices.Equal(ws, []string{"req-ws-notify"}) {
		t.Fatalf("websocket filter = %v, want [req-ws-notify]", ws)
	}

	if got := filterTree(collections, "no-such-request"); len(got) != 0 {
		t.Fatalf("empty filter returned %d roots", len(got))
	}
}

func TestFilterHistory(t *testing.T) {
	_, _, history, _, _, _ := newDemoWorkspace()
	if got := len(filterHistory(history, "")); got != len(history) {
		t.Fatalf("unfiltered history = %d, want %d", got, len(history))
	}
	filtered := filterHistory(history, "GET")
	if len(filtered) != 2 {
		t.Fatalf("GET history = %d entries, want 2", len(filtered))
	}
	for _, entry := range filtered {
		if entry.method != "GET" {
			t.Errorf("GET filter returned %+v", entry)
		}
	}
}

func TestKVListAddAndRemove(t *testing.T) {
	list := newKVList("test", []kvSeed{
		seed("one", "1"),
		{key: "two", value: "2"},
	})
	if got := len(list.rows.Peek()); got != 2 {
		t.Fatalf("initial rows = %d, want 2", got)
	}
	if list.rows.Peek()[0].enabled.Peek() != true {
		t.Error("seed rows should be enabled")
	}
	if list.rows.Peek()[1].enabled.Peek() != false {
		t.Error("disabled seed row was enabled")
	}

	list.add()
	rows := list.rows.Peek()
	if len(rows) != 3 {
		t.Fatalf("rows after add = %d, want 3", len(rows))
	}
	added := rows[2]
	if added.id == rows[0].id || added.id == rows[1].id {
		t.Errorf("added row id %q is not unique", added.id)
	}
	if added.key.Peek() != "" || added.value.Peek() != "" || !added.enabled.Peek() {
		t.Errorf("new row defaults = %+v", added)
	}

	list.remove(rows[1].id)
	rows = list.rows.Peek()
	if got := len(rows); got != 2 {
		t.Fatalf("rows after remove = %d, want 2", got)
	}
	if rows[0].key.Peek() != "one" || rows[1].key.Peek() != "" {
		t.Errorf("remove left wrong rows: %+v", rows)
	}
}

func TestScratchRequestDefaults(t *testing.T) {
	http := newScratchHTTP("scratch-http")
	if http.kind != modeHTTP || http.name != "未命名请求" || http.method.Peek() != "GET" {
		t.Errorf("http scratch defaults = %+v", http)
	}
	if len(http.variants) != 0 || http.selected.Peek() != nil {
		t.Error("new HTTP request should not have saved response variants")
	}

	ws := newScratchWS("scratch-ws")
	if ws.kind != modeWS || ws.method.Peek() != "WS" {
		t.Errorf("ws scratch defaults = %+v", ws)
	}
}
