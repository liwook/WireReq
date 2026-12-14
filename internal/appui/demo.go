package appui

func newDemoWorkspace() ([]*treeNode, map[string]*request, []*historyEntry, []*request, []*request, []string) {
	login := newHTTPRequest("req-login", "登录", "POST", "https://api.example.com/v1/login", 0,
		[]kvSeed{
			seed("source", "web"),
			seed("remember", "true"),
		},
		[]kvSeed{
			seed("Content-Type", "application/json"),
			seed("Accept", "application/json"),
		},
		bodyJSON,
		`{
  "username": "demo",
  "password": "demo-password"
}`,
		authNone, "",
		[]variantSeed{
			{
				id: "login-200", name: "登录成功", status: 200, duration: 742, contentType: "application/json",
				headers: []kvSeed{seed("Content-Type", "application/json"), seed("Cache-Control", "no-store")},
				body: `{
  "accessToken": "demo-session-token",
  "tokenType": "Bearer",
  "expiresIn": 3600,
  "user": {
    "id": "u_10001",
    "name": "演示用户",
    "role": "admin"
  }
}`,
			},
			{
				id: "login-401", name: "用户名或密码错误", status: 401, duration: 58, contentType: "application/json",
				headers: []kvSeed{seed("Content-Type", "application/json")},
				body: `{
  "code": "INVALID_CREDENTIALS",
  "message": "用户名或密码错误"
}`,
			},
			{
				id: "login-429", name: "请求过于频繁", status: 429, duration: 21, contentType: "application/json",
				headers: []kvSeed{seed("Content-Type", "application/json"), seed("Retry-After", "30")},
				body: `{
  "code": "RATE_LIMITED",
  "message": "请求过于频繁，请稍后再试",
  "retryAfter": 30
}`,
			},
		},
	)

	captcha := newHTTPRequest("req-captcha", "获取验证码", "GET", "https://api.example.com/v1/auth/captcha", 0,
		[]kvSeed{seed("scene", "login")},
		[]kvSeed{seed("Accept", "application/json")},
		bodyNone, "", authNone, "",
		[]variantSeed{
			{
				id: "captcha-200", name: "验证码已生成", status: 200, duration: 48, contentType: "application/json",
				headers: []kvSeed{seed("Content-Type", "application/json")},
				body: `{
  "captchaId": "cap_demo_01",
  "expiresIn": 300,
  "scene": "login"
}`,
			},
			{
				id: "captcha-429", name: "请求过于频繁", status: 429, duration: 19, contentType: "application/json",
				headers: []kvSeed{seed("Content-Type", "application/json"), seed("Retry-After", "60")},
				body: `{
  "code": "RATE_LIMITED",
  "message": "请求过于频繁，请稍后再试"
}`,
			},
		},
	)

	getUser := newHTTPRequest("req-user", "获取用户", "GET", "https://api.example.com/v1/users/me", 0,
		[]kvSeed{
			seed("include", "profile"),
			{key: "verbose", value: "true"},
		},
		[]kvSeed{seed("Accept", "application/json")},
		bodyNone, "", authBearer, "demo-token",
		[]variantSeed{
			{
				id: "user-200", name: "用户信息", status: 200, duration: 132, contentType: "application/json",
				headers: []kvSeed{seed("Content-Type", "application/json")},
				body: `{
  "id": "u_10001",
  "name": "演示用户",
  "role": "admin"
}`,
			},
			{
				id: "user-401", name: "登录已失效", status: 401, duration: 41, contentType: "application/json",
				headers: []kvSeed{seed("Content-Type", "application/json")},
				body: `{
  "code": "UNAUTHORIZED",
  "message": "登录状态已失效"
}`,
			},
		},
	)

	orders := newHTTPRequest("req-orders", "订单列表", "POST", "https://api.example.com/v1/orders/query", 2,
		nil,
		[]kvSeed{
			seed("Content-Type", "application/json"),
			seed("Accept", "application/json"),
		},
		bodyJSON,
		`{
  "page": 1,
  "pageSize": 20,
  "status": "all"
}`,
		authBearer, "demo-token",
		[]variantSeed{
			{
				id: "orders-200", name: "订单列表", status: 200, duration: 218, contentType: "application/json",
				headers: []kvSeed{seed("Content-Type", "application/json")},
				body: `{
  "page": 1,
  "pageSize": 20,
  "total": 42,
  "items": [
    {
      "id": "1001",
      "status": "shipped",
      "amount": 128.00
    },
    {
      "id": "1002",
      "status": "pending",
      "amount": 39.90
    }
  ]
}`,
			},
			{
				id: "orders-500", name: "服务异常", status: 500, duration: 510, contentType: "application/json",
				headers: []kvSeed{seed("Content-Type", "application/json")},
				body: `{
  "code": "INTERNAL_ERROR",
  "message": "服务暂时不可用",
  "requestId": "req_demo_5c91"
}`,
			},
		},
	)

	wsNotify := newWSRequest("req-ws-notify", "WebSocket 连接", "wss://api.example.com/ws/notifications",
		[]kvSeed{
			seed("Authorization", "Bearer demo-token"),
			seed("X-Client", "WireReq"),
		},
		"json",
		[]*wsMessage{
			{
				id: "ws-1", direction: wsReceived, kind: "JSON", at: "14:32:11",
				content: `{
  "type": "connected",
  "sessionId": "ws_demo_01",
  "heartbeat": 30
}`,
			},
			{
				id: "ws-2", direction: wsSent, kind: "JSON", at: "14:32:12",
				content: `{
  "type": "subscribe",
  "channel": "orders"
}`,
			},
			{
				id: "ws-3", direction: wsReceived, kind: "JSON", at: "14:32:14",
				content: `{
  "type": "order.updated",
  "orderId": "1001",
  "status": "shipped"
}`,
			},
			{
				id: "ws-4", direction: wsSent, kind: "文本", at: "14:32:31",
				content: "ping",
			},
			{
				id: "ws-5", direction: wsReceived, kind: "文本", at: "14:32:31",
				content: "pong",
			},
		},
	)

	collection := &treeNode{
		id:   "collection-sample",
		name: "示例项目",
		children: []*treeNode{
			{
				id:   "folder-users",
				name: "用户模块",
				children: []*treeNode{
					requestNode(getUser),
					requestNode(login),
					requestNode(captcha),
				},
			},
			{
				id:   "folder-orders",
				name: "订单",
				children: []*treeNode{
					requestNode(orders),
				},
			},
			requestNode(wsNotify),
		},
	}

	requests := map[string]*request{
		getUser.id:  getUser,
		login.id:    login,
		captcha.id:  captcha,
		orders.id:   orders,
		wsNotify.id: wsNotify,
	}

	history := []*historyEntry{
		{id: "hist-1", req: login, method: "POST", name: "登录", url: login.url.Peek(), status: 200, at: "14:32:08"},
		{id: "hist-2", req: captcha, method: "GET", name: "获取验证码", url: captcha.url.Peek(), status: 200, at: "14:31:40"},
		{id: "hist-3", req: orders, method: "POST", name: "订单列表", url: orders.url.Peek(), status: 500, at: "14:28:15"},
		{id: "hist-4", req: getUser, method: "GET", name: "获取用户", url: getUser.url.Peek(), status: 200, at: "14:25:03"},
	}

	return []*treeNode{collection}, requests, history,
		[]*request{login, captcha, orders},
		[]*request{wsNotify},
		[]string{"collection-sample", "folder-users", "folder-orders"}
}
