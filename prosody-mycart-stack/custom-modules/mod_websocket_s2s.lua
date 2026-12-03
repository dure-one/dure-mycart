-- mod_s2s_websocket: XEP-0468 Server-to-Server over WebSocket
-- Based on mod_websocket.lua adapted for S2S framing
-- Accepts:  wss://domain/xmpp-s2s-websocket  (inbound)
-- Connects: discovers remote endpoint via XEP-0156 host-meta.json (outbound)

module:set_global();

local add_task = require "prosody.util.timer".add_task;
local add_filter = require "prosody.util.filters".add_filter;
local sha1 = require "prosody.util.hashes".sha1;
local base64 = require "prosody.util.encodings".base64.encode;
local st = require "prosody.util.stanza";
local parse_xml = require "prosody.util.xml".parse;
local contains_token = require "prosody.util.http".contains_token;
local portmanager = require "prosody.core.portmanager";
local log = module._log;
local dbuffer = require "prosody.util.dbuffer";
local http = require "prosody.net.http";
local json = require "prosody.util.json";
local server = require "prosody.net.server";
local net_connect = require "prosody.net.connect";
local basic_resolver = require "prosody.net.resolvers.basic";
local random = require "prosody.util.random";

local websocket_frames = require "prosody.net.websocket.frames";
local parse_frame = websocket_frames.parse;
local build_frame = websocket_frames.build;
local build_close = websocket_frames.build_close;

local t_concat = table.concat;

local stanza_size_limit = module:get_option_integer("s2s_stanza_size_limit", 1024 * 1024, 10000);
local frame_buffer_limit = module:get_option_integer("websocket_frame_buffer_limit", 2 * stanza_size_limit, 0);
local frame_fragment_limit = module:get_option_integer("websocket_frame_fragment_limit", 8, 0);
local stream_close_timeout = module:get_option_period("s2s_close_timeout", 5);
local consider_secure = module:get_option_boolean("consider_websocket_s2s_secure");
-- consider_websocket_s2s_secure=true marks sessions secure regardless of TLS.
-- The path proxy→Prosody is plaintext; that segment must be network-isolated
-- (loopback or Cloudflare Tunnel) or stanzas are visible in cleartext.
if consider_secure then
	module:log("warn", "consider_websocket_s2s_secure is enabled — sessions marked secure "
		.. "regardless of TLS; ensure the internal proxy→Prosody path is network-isolated");
end

local max_ws_per_host = module:get_option_integer("s2s_ws_max_sessions_per_host", 5, 1);
local ws_sessions_by_ip = {}; -- IP → open WS S2S session count

-- XEP-0468: S2S uses a distinct framing namespace from C2S (XEP-0477)
local xmlns_framing = "urn:ietf:params:xml:ns:xmpp-framing-server";
local xmlns_streams = "http://etherx.jabber.org/streams";
local xmlns_server = "jabber:server";
local xmlns_dialback = "jabber:server:dialback";

module:depends("s2s");
local sessions = module:shared("s2s/sessions");
local s2s_listener;

local function get_s2s_listener()
	if not s2s_listener then
		local svc = portmanager.get_service("s2s");
		if svc then s2s_listener = svc.listener; end
	end
	return s2s_listener;
end

-- Convert between WebSocket S2S framing and raw XMPP stream
local function filter_open_close(data)
	if not data:find(xmlns_framing, 1, true) then return data; end
	local oc = parse_xml(data);
	if not oc or oc.attr.xmlns ~= xmlns_framing then return data; end

	if oc.name == "open" then
		oc.name = "stream:stream";
		oc.attr.xmlns = xmlns_server;
		oc.attr["xmlns:stream"] = xmlns_streams;
		oc.attr["xmlns:db"] = xmlns_dialback;
		return "<?xml version='1.0'?>" .. oc:top_tag();
	elseif oc.name == "close" then
		return "</stream:stream>";
	end
	return data;
end

-- ── Outbound S2S WebSocket discovery (XEP-0468 / XEP-0156) ─────────────────

-- SSRF guard: href hostname must equal or be a subdomain of the target domain.
-- A poisoned host-meta.json cannot redirect to arbitrary internal IPs.
local function ws_url_valid_for_domain(url, domain)
	local hostname = url:match("^wss://([^/:]+)");
	if not hostname then return false; end
	hostname = hostname:lower();
	domain = domain:lower();
	return hostname == domain or hostname:sub(-(#domain + 1)) == ("." .. domain);
end

local rel_s2s_ws = "urn:xmpp:alt-connections:s2s-websocket";
local endpoint_cache = {};
local cache_ttl          = module:get_option_integer("s2s_ws_cache_ttl",          3600, 60);
local cache_negative_ttl = module:get_option_integer("s2s_ws_cache_negative_ttl",  600, 10);

-- Fetch https://<domain>/.well-known/host-meta.json and return the first
-- urn:xmpp:alt-connections:s2s-websocket href that starts with wss://.
-- Results are cached (positive: cache_ttl, negative: cache_negative_ttl).
local function discover_s2s_ws(domain, callback)
	local cached = endpoint_cache[domain];
	if cached and cached.expires > os.time() then
		callback(cached.url); return;
	end
	http.request("https://" .. domain .. "/.well-known/host-meta.json", {}, function(body, code)
		if code == 200 and body then
			local ok, data = pcall(json.decode, body);
			if ok and data and type(data.links) == "table" then
				for _, link in ipairs(data.links) do
					if link.rel == rel_s2s_ws
					   and type(link.href) == "string"
					   and link.href:match("^wss://")
					   and ws_url_valid_for_domain(link.href, domain) then
						endpoint_cache[domain] = { url = link.href, expires = os.time() + cache_ttl };
						callback(link.href); return;
					end
				end
			end
		end
		endpoint_cache[domain] = { url = nil, expires = os.time() + cache_negative_ttl };
		callback(nil);
	end);
end

-- Handle a single decoded WebSocket frame on the outbound (client) side.
-- Returns frame payload string, "" to skip, or nil to abort.
local function handle_outbound_frame(frame, conn)
	local opcode = frame.opcode;
	module:log("debug", "handle_outbound_frame: opcode=0x%x FIN=%s len=%d RSV=%s%s%s",
		opcode, tostring(frame.FIN), #(frame.data or ""),
		tostring(frame.RSV1 or false), tostring(frame.RSV2 or false), tostring(frame.RSV3 or false));
	if frame.RSV1 or frame.RSV2 or frame.RSV3 then
		conn:write(build_close(1002, "Reserved bits must be zero"));
		conn:close(); return nil;
	end
	if opcode == 0x9 then -- Ping → Pong
		conn:write(build_frame({ opcode = 0xA, FIN = true, MASK = false, data = frame.data }));
		return "";
	elseif opcode == 0xA then return ""; -- Pong
	elseif opcode == 0x8 then return nil; -- Close
	elseif opcode ~= 0x1 then return ""; end
	return frame.data;
end

local session_open_stream; -- forward declaration; defined below

-- Open an outbound WebSocket (wss://) connection to ws_url and wire it into
-- session.  Calls on_error(reason) on failure so the caller can fall back to
-- normal DNS S2S.
local function connect_s2s_ws_out(session, ws_url, on_error)
	local ws_host = ws_url:match("^wss://([^/:]+)");
	local ws_port = tonumber(ws_url:match("^wss://[^:]+:(%d+)")) or 443;
	local ws_path = ws_url:match("^wss://[^/]+(/.*)$") or "/xmpp-s2s-websocket";

	if not ws_host then
		module:log("warn", "Cannot parse S2S WS URL: %s", ws_url);
		on_error("invalid-url"); return;
	end

	-- RFC 6455 §4.1: key is 16 random bytes base64-encoded (24 chars).
	-- Purpose is to prove the connection is intentional (anti-caching), not cryptographic.
	local ws_key = base64(random.bytes(16));
	local upgraded  = false;
	local http_buf  = "";
	local out_fb    = dbuffer.new(frame_buffer_limit, frame_fragment_limit);
	local fired_err = false;

	local function fire_error(reason)
		if not fired_err then fired_err = true; on_error(reason); end
	end

	local function process_ws_frames(conn, data)
		module:log("debug", "process_ws_frames[%s]: %d bytes", tostring(session and session.to_host), #data);
		if not out_fb:write(data) then
			session:close({ condition = "resource-constraint", text = "frame buffer exceeded" });
			return;
		end
		local cache = {};
		local frame, length = parse_frame(out_fb);
		module:log("debug", "process_ws_frames parse: frame=%s length=%s", tostring(frame ~= nil), tostring(length));
		while frame do
			out_fb:discard(length);
			local result = handle_outbound_frame(frame, conn);
			module:log("debug", "handle_outbound_frame result: type=%s len=%s", type(result), result and tostring(#result) or "nil");
			if result == nil then return; end
			if result ~= "" then
				module:log("debug", "s2s_ws_in PRE-CONVERT result_len=%d", #result);
				local ok, converted = pcall(filter_open_close, result);
				if not ok then
					module:log("error", "filter_open_close error: %s", converted);
				else
					module:log("debug", "s2s_ws_in[%s]: %s", tostring(session and session.to_host), converted:sub(1,400));
					cache[#cache+1] = converted;
				end
			end
			frame, length = parse_frame(out_fb);
		end
		if #cache > 0 then
			local listener = get_s2s_listener();
			if listener and listener.onincoming then
				listener.onincoming(conn, t_concat(cache, ""));
			end
		end
	end

	local conn_listener = {
		onconnect = function(conn)
			module:log("debug", "TCP+TLS connected to %s for outbound S2S WS, sending upgrade (key=%d chars)", ws_host, #ws_key);
			conn:write(
				"GET " .. ws_path .. " HTTP/1.1\r\n" ..
				"Host: " .. ws_host .. "\r\n" ..
				"Upgrade: websocket\r\n" ..
				"Connection: Upgrade\r\n" ..
				"Sec-WebSocket-Key: " .. ws_key .. "\r\n" ..
				"Sec-WebSocket-Protocol: xmpp\r\n" ..
				"Sec-WebSocket-Version: 13\r\n\r\n"
			);
		end;

		onincoming = function(conn, data)
			if upgraded then process_ws_frames(conn, data); return; end
			http_buf = http_buf .. data;
			local eoh = http_buf:find("\r\n\r\n", 1, true);
			if not eoh then return; end
			local header_block = http_buf:sub(1, eoh - 1);
			local remainder    = http_buf:sub(eoh + 4);
			http_buf = "";
			local status = header_block:match("^HTTP/%S+ (%d+)");
			if status == "101" then
				upgraded = true;
				session.conn    = conn;
				session.secure  = true;
				session.ws_s2s  = true; -- XEP-0468/XEP-0288: WS S2S session flag
				-- Register conn→session mapping and initialize stream parser (session.data)
				local listener = get_s2s_listener();
				if listener and listener.register_outgoing then
					listener.register_outgoing(conn, session);
				end
				-- RFC 6455 §5.1: client frames MUST be masked — add AFTER register_outgoing
				add_filter(session, "stanzas/out", function(stanza)
					stanza = st.clone(stanza);
					local attr = stanza.attr;
					attr.xmlns = attr.xmlns or xmlns_server;
					if stanza.name:find("^stream:") then
						attr["xmlns:stream"] = attr["xmlns:stream"] or xmlns_streams;
					end
					return stanza;
				end, -1000);
				add_filter(session, "bytes/out", function(out_data)
					return build_frame({ FIN = true, opcode = 0x01,
					                     data = tostring(out_data), MASK = true });
				end);
				-- Override open_stream to use XEP-0468 WebSocket framing
				session.open_stream = session_open_stream;
				module:log("debug", "S2S WebSocket upgraded to %s", session.to_host);
				session:open_stream(session.from_host, session.to_host);
				-- Periodic ping to prevent Cloudflare/proxy 100s idle timeout
				local function outbound_ping()
					if not session.destroyed and session.conn == conn then
						conn:write(build_frame({ opcode = 0x9, FIN = true, MASK = true }));
						add_task(55, outbound_ping);
					end
				end
				add_task(55, outbound_ping);
				if #remainder > 0 then process_ws_frames(conn, remainder); end
			else
				module:log("warn", "S2S WS upgrade rejected by %s: HTTP %s",
				           session.to_host, status or "?");
				conn:close(); fire_error("upgrade-rejected");
			end
		end;

		ondisconnect = function(conn, err)
			module:log("debug", "connect_s2s_ws_out ondisconnect: upgraded=%s err=%s", tostring(upgraded), tostring(err));
			if not upgraded then
				fire_error(err or "disconnected");
			elseif session and not session.destroyed then
				session:close();
			end
		end;

		ondetach = function() end;

		onfail = function(data, err)
			fire_error(err or "connect-failed");
		end;
	};

	-- Build SSL context; Prosody 13.0 certmanager path.
	local ssl_params = { mode = "client", verify = "peer", servername = ws_host };
	local ok, certmgr = pcall(require, "prosody.core.certmanager");
	local ssl_ctx;
	if ok then
		local ctx, err = certmgr.create_context(session.from_host, "client",
		                                         nil, nil, ssl_params);
		if ctx then
			ssl_ctx = ctx;
		else
			module:log("warn", "Cannot build SSL ctx for S2S WS to %s: %s",
			           ws_host, tostring(err));
			fire_error("ssl-error"); return;
		end
	else
		module:log("warn", "certmanager not available for S2S WS outbound");
		fire_error("ssl-unavailable"); return;
	end

	module:log("debug", "connect_s2s_ws_out: starting net.connect to %s:%d", ws_host, ws_port);
	local resolver = basic_resolver.new(ws_host, ws_port, "tcp",
	    { sslctx = ssl_ctx, servername = ws_host, allow_insecure = true });
	net_connect.connect(resolver, conn_listener, {});
end

-- ── End outbound helpers ────────────────────────────────────────────────────

local function session_open_stream(session, from, to)
	session.log("debug", "S2S WS session_open_stream called: from=%s to=%s streamid=%s",
		tostring(from), tostring(to), tostring(session.streamid));
	session.sends2s(st.stanza("open", {
		xmlns = xmlns_framing,
		from = from,
		to = to,
		id = session.streamid or "",
		version = "1.0",
	}));
end

local function session_close(session, reason)
	local log = session.log or log;
	if session.conn then
		if session.notopen then
			session:open_stream();
		end
		if reason then
			local stanza = st.stanza("stream:error");
			if type(reason) == "string" then
				stanza:tag(reason, { xmlns = "urn:ietf:params:xml:ns:xmpp-streams" });
			elseif type(reason) == "table" then
				if reason.condition then
					stanza:tag(reason.condition, { xmlns = "urn:ietf:params:xml:ns:xmpp-streams" });
					if reason.text then
						stanza:tag("text", { xmlns = "urn:ietf:params:xml:ns:xmpp-streams" }):text(reason.text);
					end
				end
			end
			session.sends2s(stanza);
		end
		session.sends2s(st.stanza("close", { xmlns = xmlns_framing }));
		function session.sends2s() return false; end

		local conn = session.conn;
		if reason then
			add_task(stream_close_timeout, function()
				conn:close();
			end);
		else
			conn:close();
		end
	end
end

local function validate_frame(frame, max_length)
	local opcode = frame.opcode;
	if frame.RSV1 or frame.RSV2 or frame.RSV3 then
		return false, 1002, "Reserved bits must be zero";
	end
	if opcode == 0x0 or opcode == 0x1 then
		if #frame.data > max_length then
			return false, 1009, "Frame too large";
		end
	elseif opcode >= 0x8 then
		if not frame.FIN then
			return false, 1002, "Control frames must not be fragmented";
		end
		if #frame.data > 125 then
			return false, 1002, "Control frame too large";
		end
	end
	return true;
end

function handle_request(event)
	local request, response = event.request, event.response;
	local conn = response.conn;

	conn.starttls = false;

	if not request.headers.sec_websocket_key or request.method ~= "GET" then
		return 400;
	end

	local wants_xmpp = contains_token(request.headers.sec_websocket_protocol or "", "xmpp");
	if not wants_xmpp then
		module:log("debug", "S2S WebSocket client did not request xmpp subprotocol: %s",
			request.headers.sec_websocket_protocol or "(none)");
		return 501;
	end

	-- Reject browser-style cross-origin connections (CORS bypass via WebSocket).
	-- S2S peers are servers; they never send an http:// or https:// Origin header.
	local origin = request.headers.origin;
	if origin and origin:match("^https?://") then
		module:log("warn", "S2S WS rejected browser-style Origin header: %s", origin);
		return 403;
	end

	local listener = get_s2s_listener();
	if not listener then
		module:log("warn", "S2S service not available (s2s_ports not configured?)");
		return 503;
	end

	-- Per-IP connection cap: guard against file descriptor exhaustion.
	local remote_ip = request.ip or "unknown";
	local ip_count = ws_sessions_by_ip[remote_ip] or 0;
	if ip_count >= max_ws_per_host then
		module:log("warn", "S2S WS rate limit: %d connections from %s, rejecting", ip_count, remote_ip);
		return 429;
	end

	local function websocket_close(code, message)
		conn:write(build_close(code, message));
		conn:close();
	end

	local function handle_frame(frame)
		module:log("debug", "S2S WebSocket frame: opcode=%x, %d bytes", frame.opcode, #frame.data);

		local ok, err_status, err_text = validate_frame(frame, stanza_size_limit);
		if not ok then
			websocket_close(err_status, err_text);
			return nil;
		end

		local opcode = frame.opcode;
		if opcode == 0x9 then -- Ping
			frame.opcode = 0xA;
			frame.MASK = false;
			conn:write(build_frame(frame));
			return "";
		elseif opcode == 0xA then -- Pong
			return "";
		elseif opcode ~= 0x1 then
			return "";
		end

		return frame.data;
	end

	-- Set s2s listener now so onconnect can register the session.
	conn:setlistener(listener);
	listener.onconnect(conn);

	local session = sessions[conn];
	if not session then
		module:log("warn", "No S2S session created for WebSocket connection");
		websocket_close(1011, "Session setup failed");
		return "";
	end

	session.ip = request.ip;
	session.secure = consider_secure or request.secure or session.secure;
	session.websocket_request = request;
	session.open_stream = session_open_stream;
	session.close = session_close;
	-- Store IP for cleanup in s2s-destroyed hook
	session._ws_remote_ip = remote_ip;
	ws_sessions_by_ip[remote_ip] = (ws_sessions_by_ip[remote_ip] or 0) + 1;

	-- Periodic ping to prevent Cloudflare/proxy 100s idle timeout
	local function inbound_ping()
		if not session.destroyed and session.conn == conn then
			conn:write(build_frame({ opcode = 0x9, FIN = true }));
			add_task(55, inbound_ping);
		end
	end
	add_task(55, inbound_ping);

	local frameBuffer = dbuffer.new(frame_buffer_limit, frame_fragment_limit);

	add_filter(session, "bytes/in", function(data)
		session.log("debug", "S2S WS bytes/in filter: %d bytes", #data);
		if not frameBuffer:write(data) then
			session.log("warn", "s2s websocket frame buffer full");
			session:close({ condition = "resource-constraint", text = "frame buffer exceeded" });
			return;
		end

		local cache = {};
		local frame, length = parse_frame(frameBuffer);

		while frame do
			frameBuffer:discard(length);
			local result = handle_frame(frame);
			if result == nil then break; end
			local converted = filter_open_close(result);
			session.log("debug", "S2S WS bytes/in converted: %s", converted:sub(1, 200));
			cache[#cache+1] = converted;
			frame, length = parse_frame(frameBuffer);
		end

		return t_concat(cache, "");
	end);

	add_filter(session, "stanzas/out", function(stanza)
		stanza = st.clone(stanza);
		local attr = stanza.attr;
		attr.xmlns = attr.xmlns or xmlns_server;
		if stanza.name:find("^stream:") then
			attr["xmlns:stream"] = attr["xmlns:stream"] or xmlns_streams;
		end
		return stanza;
	end, -1000);

	add_filter(session, "bytes/out", function(data)
		session.log("debug", "S2S WS bytes/out filter: %d bytes", #tostring(data));
		return build_frame({ FIN = true, opcode = 0x01, data = tostring(data) });
	end);

	response.status_code = 101;
	response.headers.upgrade = "websocket";
	response.headers.connection = "Upgrade";
	response.headers.sec_webSocket_accept = base64(sha1(
		request.headers.sec_websocket_key .. "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"
	));
	response.headers.sec_webSocket_protocol = "xmpp";

	module:fire_event("s2s-websocket-session", { session = session, request = request });
	session.log("debug", "S2S WebSocket handshake complete");
	return "";
end

local function keepalive(event)
	local session = event.session;
	if session.open_stream == session_open_stream then
		return session.conn:write(build_frame({ opcode = 0x9, FIN = true }));
	end
end

function module.add_host(module)
	module:hook("s2s-read-timeout", keepalive, -0.9);

	-- Outbound: WebSocket-only. Intercept s2sout-pre-connect, try WS; fail if unavailable.
	-- No fallback to DirectTLS or STARTTLS.
	module:hook("s2sout-pre-connect", function(event)
		local session = event.session;
		-- dialback_verify sessions MUST use TCP 5269, never WS — prevents loop and
		-- ensures Cloudflare is NOT in the dialback verification path (KEY INVARIANT).
		if session.db_verify then return; end
		if session._ws_tried then return; end
		local to_host = session.to_host;
		module:log("debug", "s2sout-pre-connect: WS discovery for %s", to_host);

		discover_s2s_ws(to_host, function(ws_url)
			if not ws_url then
				module:log("warn", "s2sout: no WS endpoint for %s, trying BOSH fallback", to_host);
				if not module:fire_event("s2sout-pre-connect-bosh", event) then
					session:close({ condition = "remote-connection-failed",
					                text = "no S2S transport endpoint" });
				end
				return;
			end
			session._ws_tried = true;
			module:log("debug", "s2sout-pre-connect: WS URL %s for %s", ws_url, to_host);
			connect_s2s_ws_out(session, ws_url, function(err)
				module:log("warn", "Outbound S2S WS to %s failed: %s, trying BOSH", to_host, tostring(err));
				if not module:fire_event("s2sout-pre-connect-bosh", event) then
					session:close({ condition = "remote-connection-failed" });
				end
			end);
		end);

		return true; -- cancel TCP attempt; WS-only
	end, 100);

	-- Decrement per-IP session counter when a WS S2S session is destroyed.
	-- _ws_ip_decremented guards against double-decrement if both the per-host
	-- and global hooks fire for the same session.
	module:hook("s2s-destroyed", function(ev)
		local session = ev.session;
		local ip = session and session._ws_remote_ip;
		if ip and not session._ws_ip_decremented then
			session._ws_ip_decremented = true;
			local n = ws_sessions_by_ip[ip] or 0;
			ws_sessions_by_ip[ip] = n > 1 and (n - 1) or nil;
		end
	end);

	module:depends("http");
	module:provides("http", {
		name = "s2s-websocket";
		default_path = "xmpp-s2s-websocket";
		cors = { enabled = true };
		route = {
			["GET"] = handle_request;
			["GET /"] = handle_request;
		};
	});
end

-- Global-level s2s-destroyed hook: catches sessions fired in global (s2smanager)
-- context, e.g. unauthenticated sessions destroyed before host negotiation completes.
-- The _ws_ip_decremented flag prevents double-decrement if the per-host hook also fires.
module:hook("s2s-destroyed", function(ev)
	local session = ev.session;
	local ip = session and session._ws_remote_ip;
	if ip and not session._ws_ip_decremented then
		session._ws_ip_decremented = true;
		local n = ws_sessions_by_ip[ip] or 0;
		ws_sessions_by_ip[ip] = n > 1 and (n - 1) or nil;
	end
end);
