-- mod_bosh_s2s: S2S over BOSH (XEP-0124 / XEP-0206 adapted for server-to-server)
-- Based on mod_bosh.lua; swaps c2s sessionmanager for s2smanager and uses
-- jabber:server stream semantics.
--
-- Non-standard extension: no XMPP server discovers this endpoint automatically.
-- Both endpoints must be explicitly configured to use /s2s-bosh for federation.
-- Authentication via Server Dialback (XEP-0220) or SASL EXTERNAL if the reverse
-- proxy forwards client TLS certificates.

module:set_global();

local new_xmpp_stream    = require "prosody.util.xmppstream".new;
local s2smanager         = require "prosody.core.s2smanager";
local portmanager        = require "prosody.core.portmanager";
local new_uuid           = require "prosody.util.uuid".generate;
local core_process_stanza = prosody.core_process_stanza;
local st                 = require "prosody.util.stanza";
local log                = module._log;
local math_min           = math.min;
local tostring, type     = tostring, type;
local traceback          = debug.traceback;
local runner             = require "prosody.util.async".runner;
local nameprep           = require "prosody.util.encodings".stringprep.nameprep;
local cache              = require "prosody.util.cache";
local MAX_RID            = 0xFFFFFFFF;

local xmlns_streams      = "http://etherx.jabber.org/streams";
local xmlns_xmpp_streams = "urn:ietf:params:xml:ns:xmpp-streams";
local xmlns_bosh         = "http://jabber.org/protocol/httpbind";
local xmlns_xbosh        = "urn:xmpp:xbosh";
local xmlns_server       = "jabber:server";
local xmlns_dialback     = "jabber:server:dialback";

-- BOSH stream parser: default namespace is jabber:server (not jabber:client)
local stream_callbacks = {
	stream_ns = xmlns_bosh, stream_tag = "body", default_ns = xmlns_server
};

local BOSH_HOLD         = 1;
local BOSH_MAX_REQUESTS = 2;

local bosh_max_inactivity = module:get_option_period("bosh_s2s_max_inactivity", 60);
local bosh_max_polling    = module:get_option_period("bosh_s2s_max_polling", 5);
local bosh_max_wait       = module:get_option_period("bosh_s2s_max_wait", 120);
local consider_secure     = module:get_option_boolean("consider_bosh_s2s_secure");
-- s2s uses a larger stanza limit than c2s
local unauthed_stanza_size_limit = module:get_option_integer("s2s_stanza_size_limit", 512000, 1000);
local max_child_elements = module:get_option_integer("s2s_max_child_elements", 25000, 0);

local t_insert, t_remove, t_concat = table.insert, table.remove, table.concat;

-- Shared session table (keyed by sid)
local sessions = module:shared("sessions");
-- Per-domain session count for rate limiting (#9)
local sessions_by_domain = module:shared("sessions_by_domain");
local max_sessions_per_domain = module:get_option_integer("bosh_s2s_max_sessions_per_domain", 5, 1);

local measure_active   = module:measure("active_sessions",   "amount");
local measure_inactive = module:measure("inactive_sessions", "amount");
local report_bad_host  = module:measure("bad_host",  "rate");
local report_bad_sid   = module:measure("bad_sid",   "rate");
local report_new_sid   = module:measure("new_sid",   "rate");
local report_timeout   = module:measure("timeout",   "rate");

module:hook("stats-update", function ()
	local active, inactive = 0, 0;
	for _, session in pairs(sessions) do
		if #session.requests > 0 then active = active + 1;
		else inactive = inactive + 1; end
	end
	measure_active(active);
	measure_inactive(inactive);
end);

function on_destroy_request(request)
	local log = request.log or log;
	log("debug", "Request destroyed: %s", request);
	local session = sessions[request.context.sid];
	if session then
		log = session.log or log;
		local requests = session.requests;
		for i, r in ipairs(requests) do
			if r == request then t_remove(requests, i); break; end
		end
		local max_inactive = session.bosh_max_inactive;
		if max_inactive and #requests == 0 then
			if session.inactive_timer then session.inactive_timer:stop(); end
			session.inactive_timer = module:add_timer(max_inactive, session_timeout, session,
				request.context, "BOSH S2S client silent for over "..max_inactive.." seconds");
			(session.log or log)("debug", "BOSH S2S session marked inactive (for %ds)", max_inactive);
		end
		if session.bosh_wait_timer then
			session.bosh_wait_timer:stop();
			session.bosh_wait_timer = nil;
		end
	end
end

function session_timeout(now, session, context, reason) -- luacheck: ignore 212/now 212/context
	if not session.destroyed then
		report_timeout();
		session:close("connection-timeout");  -- bosh_close_stream decrements sessions_by_domain
	end
end

function handle_POST(event)
	local request, response = event.request, event.response;
	local log = request.log or log;
	response.on_destroy = on_destroy_request;
	local body = request.body;

	local context = { request = request, response = response, notopen = true };
	local stream = new_xmpp_stream(context, stream_callbacks, unauthed_stanza_size_limit, {
		max_elements = max_child_elements;
	});
	response.context = context;
	context.stream = stream;

	local headers = response.headers;
	headers.content_type = "text/xml; charset=utf-8";

	local ok, err = stream:feed(body);
	if not ok then
		module:log("warn", "Error parsing BOSH S2S payload: %s", err);
		local close_reply = st.stanza("body", { xmlns = xmlns_bosh, type = "terminate",
			["xmlns:stream"] = xmlns_streams, condition = "bad-request" });
		return tostring(close_reply);
	end

	local session = sessions[context.sid];
	if session then
		if session.inactive_timer and #session.requests > 0 then
			session.inactive_timer:stop();
			session.inactive_timer = nil;
		end
		if session.bosh_wait_timer then
			session.bosh_wait_timer:stop();
			session.bosh_wait_timer = nil;
		end

		local r = session.requests;
		while #r > 0 and r[1].finished do t_remove(r, 1) end
		log("debug", "S2S BOSH session %s has %d/%d requests open", context.sid, #r, BOSH_HOLD);
		if #r > BOSH_HOLD then
			if #session.send_buffer > 0 then
				session.rawsend(t_concat(session.send_buffer));
				session.send_buffer = {};
			else
				session.rawsend("");
			end
		elseif #session.send_buffer > 0 then
			local resp = t_concat(session.send_buffer);
			session.send_buffer = {};
			session.rawsend(resp);
		end

		if not response.finished then
			log("debug", "No pending data, holding request");
		end

		if session.bosh_terminate then
			session.log("debug", "Closing S2S BOSH session with %d requests open", #session.requests);
			session:close();
			return nil;
		else
			if session.bosh_wait and #session.requests > 0 then
				session.bosh_wait_timer = module:add_timer(session.bosh_wait,
					after_bosh_wait, session.requests[1], session);
			end
			return true;
		end
	elseif response.finished or context.ignore_request then
		return;
	end
	module:log("warn", "Unable to associate S2S BOSH request with session (incomplete request?)");
	report_bad_sid();
	local close_reply = st.stanza("body", { xmlns = xmlns_bosh, type = "terminate",
		["xmlns:stream"] = xmlns_streams, condition = "item-not-found" });
	return tostring(close_reply).."\n";
end

function after_bosh_wait(now, request, session) -- luacheck: ignore 212
	if request.conn then session.rawsend(""); end
end

local function bosh_reset_stream(session) session.notopen = true; end

local stream_xmlns_attr = { xmlns = xmlns_xmpp_streams };
local function bosh_close_stream(session, reason)
	(session.log or log)("info", "BOSH S2S client disconnected: %s",
		(reason and reason.condition or reason) or "session close");

	local close_reply = st.stanza("body", { xmlns = xmlns_bosh, type = "terminate",
		["xmlns:stream"] = xmlns_streams });

	if reason then
		close_reply.attr.condition = "remote-stream-error";
		if type(reason) == "string" then
			close_reply:tag("stream:error"):tag(reason, { xmlns = xmlns_xmpp_streams });
		elseif st.is_stanza(reason) then
			close_reply = reason;
		elseif type(reason) == "table" then
			if reason.condition then
				close_reply:tag("stream:error"):tag(reason.condition, stream_xmlns_attr):up();
				if reason.text then
					close_reply:tag("text", stream_xmlns_attr):text(reason.text):up();
				end
				if reason.extra then close_reply:add_child(reason.extra); end
			end
		end
		log("info", "Disconnecting S2S BOSH peer, <stream:error>: %s", close_reply);
	end

	local response_body = tostring(close_reply);
	for _, held_request in ipairs(session.requests) do
		held_request:send(response_body);
	end
	sessions[session.sid] = nil;
	if session.from_host and not session._bosh_domain_decremented then
		session._bosh_domain_decremented = true;
		if sessions_by_domain[session.from_host] then
			sessions_by_domain[session.from_host] = math.max(0, sessions_by_domain[session.from_host] - 1);
		end
	end
	s2smanager.destroy_session(session);
end

local runner_callbacks = {};

function stream_callbacks.streamopened(context, attr)
	local request, response = context.request, context.response;
	local log = request.log or log;
	local sid, rid = attr.sid, tonumber(attr.rid);
	log("debug", "BOSH S2S body open (sid: %s)", sid or "<none>");
	context.rid = rid;

	if not sid then
		-- New incoming s2s BOSH session
		context.notopen = nil;

		if not attr.to then
			log("debug", "BOSH S2S client connected without 'to' attribute");
			report_bad_host();
			local close_reply = st.stanza("body", { xmlns = xmlns_bosh, type = "terminate",
				["xmlns:stream"] = xmlns_streams, condition = "improper-addressing" });
			response:send(tostring(close_reply));
			return;
		end

		local to_host = nameprep(attr.to);
		if not to_host then
			log("debug", "BOSH S2S client sent invalid 'to' domain: %s", attr.to);
			report_bad_host();
			local close_reply = st.stanza("body", { xmlns = xmlns_bosh, type = "terminate",
				["xmlns:stream"] = xmlns_streams, condition = "improper-addressing" });
			response:send(tostring(close_reply));
			return;
		end

		-- Intentionally no local-host existence check here: the connecting party
		-- is a remote server, not a local client. The local VirtualHost exists
		-- only as the destination, not the authenticating entity.

		local from_host = nameprep(attr.from or "");

		local wait = tonumber(attr.wait);
		if not rid or not wait or wait < 0 or wait % 1 ~= 0 then
			log("debug", "BOSH S2S client sent invalid rid or wait: rid=%s wait=%s", attr.rid, attr.wait);
			local close_reply = st.stanza("body", { xmlns = xmlns_bosh, type = "terminate",
				["xmlns:stream"] = xmlns_streams, condition = "bad-request" });
			response:send(tostring(close_reply));
			return;
		end
		wait = math_min(wait, bosh_max_wait);

		-- S2S requires 'from'; reject sessions without it (#B1)
		if from_host == "" then
			log("debug", "BOSH S2S: rejected session without 'from' attribute");
			report_bad_host();
			local close_reply = st.stanza("body", { xmlns = xmlns_bosh, type = "terminate",
				["xmlns:stream"] = xmlns_streams, condition = "improper-addressing" });
			response:send(tostring(close_reply));
			return;
		end

		-- Per-domain session cap (#9)
		local domain_count = sessions_by_domain[from_host] or 0;
		if domain_count >= max_sessions_per_domain then
			module:log("warn", "BOSH S2S: session cap (%d) reached for %s", max_sessions_per_domain, from_host);
			local close_reply = st.stanza("body", { xmlns = xmlns_bosh, type = "terminate",
				["xmlns:stream"] = xmlns_streams, condition = "policy-violation" });
			response:send(tostring(close_reply));
			return;
		end

		sid = new_uuid();
		-- authid is the XMPP stream ID used in XEP-0220 dialback key HMAC; kept
		-- separate from sid so the session identifier is not the dialback secret input (#3)
		local authid = new_uuid();

		-- Create incoming s2s session over the HTTP conn
		local session = s2smanager.new_incoming(request.conn);
		session.sid         = sid;
		session.to_host     = to_host;
		session.from_host   = from_host;
		session.type        = "s2sin_unauthed";
		session.rid         = rid - 1;
		session.streamid    = authid;
		session.bosh_wait   = wait;
		session.bosh_max_inactive = bosh_max_inactivity;
		session.bosh_responses = cache.new(BOSH_HOLD + 1):table();
		session.requests    = {};
		session.send_buffer = {};
		session.stanza_size_limit = unauthed_stanza_size_limit;
		session.reset_stream  = bosh_reset_stream;
		session.close         = bosh_close_stream;
		session.dispatch_stanza = core_process_stanza;
		session.notopen       = true;
		session.secure        = consider_secure or request.secure;
		session.filter        = function(type, data) return data; end;
		sessions[sid]         = session;
		if from_host ~= "" then
			sessions_by_domain[from_host] = (sessions_by_domain[from_host] or 0) + 1;
		end

		session.thread = runner(function(stanza)
			session:dispatch_stanza(stanza);
		end, runner_callbacks, session);

		session.log("debug", "BOSH S2S session created for %s → %s from %s",
			from_host or "?", to_host, session.ip or "?");
		log("info", "New BOSH S2S session, sid '%s'", sid);
		report_new_sid();

		module:fire_event("bosh-s2s-session", { session = session, request = request });

		local creating_session = true;
		local r = session.requests;

		-- rawsend: queues outgoing XML into send_buffer and flushes via held HTTP request.
		-- Uses jabber:server namespace (not jabber:client).
		function session.rawsend(s)
			if st.is_stanza(s) and not s.attr.xmlns then
				s = st.clone(s);
				s.attr.xmlns = xmlns_server;
			end
			s = session.filter("bytes/out", tostring(s));
			if not s then return true end
			t_insert(session.send_buffer, tostring(s));

			-- Skip requests already sent (async cleanup may not have run yet)
			while r[1] and r[1].finished do t_remove(r, 1) end
			local oldest_request = r[1];
			if oldest_request and not session.bosh_processing then
				log("debug", "BOSH S2S: flushing via held request");
				local body_attr = {
					xmlns = xmlns_bosh,
					["xmlns:stream"] = xmlns_streams,
					["xmlns:db"]     = xmlns_dialback,
					type = session.bosh_terminate and "terminate" or nil;
					sid  = sid;
				};
				if creating_session then
					creating_session = nil;
					body_attr.requests = tostring(BOSH_MAX_REQUESTS);
					body_attr.hold     = tostring(BOSH_HOLD);
					body_attr.inactivity = tostring(bosh_max_inactivity);
					body_attr.polling  = tostring(bosh_max_polling);
					body_attr.wait     = tostring(session.bosh_wait);
					body_attr.authid   = session.streamid;
					body_attr.secure   = (consider_secure or request.secure) and "true" or nil;
					body_attr.ver      = "1.6";
					body_attr.from     = session.to_host;
					body_attr["xmlns:xmpp"] = xmlns_xbosh;
					body_attr["xmpp:version"] = "1.0";
				end
				local response_xml = st.stanza("body", body_attr):top_tag()
					..t_concat(session.send_buffer).."</body>";
				session.bosh_responses[oldest_request.context.rid] = response_xml;
				oldest_request:send(response_xml);
				session.send_buffer = {};
			end
			return true;
		end

		-- sends2s: alias so the s2s router can push outbound stanzas into this session
		session.send = session.rawsend;
		session.sends2s = session.send;

		request.sid = sid;
	end

	local session = sessions[sid];
	if not session then
		log("info", "BOSH S2S client used unknown sid '%s'", sid);
		report_bad_sid();
		response:send(tostring(st.stanza("body", {
			xmlns = xmlns_bosh, type = "terminate", condition = "item-not-found"
		})));
		context.notopen = nil;
		return;
	end

	session.conn   = request.conn;
	session.stream = context.stream;

	if session.stanza_size_limit then
		session.stream:set_stanza_size_limit(session.stanza_size_limit);
	end

	if session.rid then
		local diff = rid - session.rid;
		session.log("debug", "rid: %d, sess: %d, diff: %d", rid, session.rid, diff);
		if diff ~= 1 then
			context.sid = sid;
			context.notopen = nil;
			if diff == 2 then
				context.defer = true;
				session.bosh_deferred = {
					context = context, sid = sid, rid = rid,
					terminate = attr.type == "terminate"
				};
				return;
			end
			context.ignore = true;
			if session.bosh_responses[rid] then
				session.log("debug", "rid repeated, replaying cached response");
				response:send(session.bosh_responses[rid]);
				return;
			elseif diff == 0 then
				session.log("debug", "current rid repeated, ignoring stanzas");
				t_insert(session.requests, response);
				context.sid = sid;
				return;
			end
			session.log("debug", "rid out of range: %d (diff %d)", rid, diff);
			response:send(tostring(st.stanza("body", {
				xmlns = xmlns_bosh, type = "terminate", condition = "item-not-found"
			})));
			return;
		end
		session.rid = rid;
		if rid >= MAX_RID then
			session.log("warn", "BOSH S2S: RID overflow for %s, closing", session.from_host);
			response:send(tostring(st.stanza("body", {
				xmlns = xmlns_bosh, type = "terminate", condition = "undefined-condition"
			})));
			s2smanager.destroy_session(session, "RID overflow");
			return;
		end
	end

	if attr.type == "terminate" then session.bosh_terminate = true; end

	context.notopen = nil;
	t_insert(session.requests, response);
	context.sid = sid;
	session.bosh_processing = true;

	-- xmpp:restart resets stream; treat same as new stream open
	if attr[xmlns_xbosh .. "\1restart"] == "true" then session.notopen = true; end

	-- Send s2s stream features on first (or restarted) stream
	if session.notopen then
		local features = st.stanza("stream:features", { ["xmlns:db"] = xmlns_dialback });
		if prosody.hosts[session.to_host] then
			module:context(session.to_host):fire_event(
				"s2s-stream-features", { origin = session, features = features });
		else
			module:fire_event(
				"s2s-stream-features", { origin = session, features = features });
		end
		session.rawsend(features);
		session.notopen = nil;
	end
end

local function handleerr(err)
	log("error", "Traceback[bosh-s2s]: %s", traceback(err, 2));
end

function runner_callbacks:error(err) -- luacheck: ignore 212/self
	return handleerr(err);
end

function stream_callbacks.handlestanza(context, stanza)
	if context.ignore then return; end
	local session = sessions[context.sid];
	if session then
		if stanza.attr.xmlns == xmlns_bosh then stanza.attr.xmlns = nil; end
		local ns = stanza.attr.xmlns;
		if ns and ns ~= xmlns_server then
			-- <bidi/> must not grant outgoing routing before dialback completes (#2)
			if ns == "urn:xmpp:bidi" and stanza.name == "bidi"
			   and session.type == "s2sin_unauthed" then
				session._bidi_pending = true;
				session.log("debug", "BOSH S2S: <bidi/> deferred until authentication");
				return;
			end
			-- Stream-level element (e.g. <bidi/>, <stream:features/> sub-elements):
			-- fire as a stanza/ event so hook_tag handlers (mod_s2s_bidi, etc.) pick it up.
			if prosody.hosts[session.to_host] then
				prosody.hosts[session.to_host].events.fire_event(
					"stanza/"..ns..":"..stanza.name, { origin = session, stanza = stanza });
			else
				prosody.events.fire_event(
					"stanza/"..ns..":"..stanza.name, { origin = session, stanza = stanza });
			end
			return;
		end
		if context.defer and session.bosh_deferred then
			log("debug", "Deferring S2S BOSH stanza");
			t_insert(session.bosh_deferred, stanza);
		else
			stanza = session.filter("stanzas/in", stanza);
			session.thread:run(stanza);
		end
	else
		log("debug", "No S2S BOSH session for stanza (sid: %s)", context.sid or "none");
	end
end

function stream_callbacks.streamclosed(context)
	local session = sessions[context.sid];
	if session then
		if not context.defer and session.bosh_deferred then
			local deferred = session.bosh_deferred;
			local deferred_context = deferred.context;
			session.bosh_deferred = nil;
			log("debug", "Handling deferred S2S BOSH stanzas from rid %d", deferred.rid);
			session.rid = deferred.rid;
			t_insert(session.requests, deferred_context.response);
			for _, stanza in ipairs(deferred) do
				stream_callbacks.handlestanza(deferred_context, stanza);
			end
			if deferred.terminate then session.bosh_terminate = true; end
		end
		session.bosh_processing = false;
		if #session.send_buffer > 0 then session.rawsend(""); end
	end
end

function stream_callbacks.error(context, error)
	if not context.sid then
		log("debug", "Error parsing BOSH S2S request: %s", error);
		local close_reply = st.stanza("body", { xmlns = xmlns_bosh, type = "terminate",
			["xmlns:stream"] = xmlns_streams, condition = "bad-request" });
		context.response:send(tostring(close_reply));
		return;
	end
	local session = sessions[context.sid];
	(session and session.log or log)("warn", "Error parsing BOSH S2S request: %s", error);
	if error == "stream-error" then
		session:close();
	else
		session:close({ condition = "bad-format", text = "Error processing stream" });
	end
end

-- ── Outbound BOSH S2S ───────────────────────────────────────────────────────

local http          = require "prosody.net.http";
local json          = require "prosody.util.json";
local xml_parse     = require "prosody.util.xml".parse;
local rand_bytes    = require "prosody.util.random".bytes;
local os_time       = os.time;
local math_floor    = math.floor;

local s2s_bosh_idle_timeout = module:get_option_period("s2s_bosh_idle_timeout", 300);

-- Validate that a BOSH URL's hostname is the target domain or a subdomain of it,
-- and that the scheme is HTTPS. Rejects SSRF via poisoned host-meta responses (#1 #6).
local function bosh_url_valid_for_domain(url, domain)
	local host = url:match("^https://([^/:]+)");
	if not host then return false; end  -- reject plain HTTP
	host   = host:lower();
	domain = domain:lower();
	return host == domain or host:sub(-(#domain + 1)) == ("." .. domain);
end

local rel_s2s_bosh        = "urn:xmpp:alt-connections:s2s-xbosh";
local bosh_endpoint_cache = {};
local bosh_cache_ttl          = module:get_option_integer("s2s_bosh_cache_ttl",          3600, 60);
local bosh_cache_negative_ttl = module:get_option_integer("s2s_bosh_cache_negative_ttl",  600, 10);

local s2s_listener_ref;
local function get_s2s_listener()
	if not s2s_listener_ref then
		local svc = portmanager.get_service("s2s");
		s2s_listener_ref = svc and svc.listener;
	end
	return s2s_listener_ref;
end

local function discover_s2s_bosh(domain, callback)
	local cached = bosh_endpoint_cache[domain];
	if cached and cached.expires > os_time() then callback(cached.url); return; end
	http.request("https://" .. domain .. "/.well-known/host-meta.json",
		{ max_redirects = 0 }, function(body, code)
		if code == 200 and body then
			local ok, data = pcall(json.decode, body);
			if ok and data and type(data.links) == "table" then
				for _, link in ipairs(data.links) do
					if link.rel == rel_s2s_bosh and type(link.href) == "string" then
					if not bosh_url_valid_for_domain(link.href, domain) then
						module:log("warn", "BOSH S2S: SSRF rejected: href %q is not HTTPS or does not match domain %q", link.href, domain);
					else
						bosh_endpoint_cache[domain] = { url = link.href, expires = os_time() + bosh_cache_ttl };
						callback(link.href); return;
					end
					end
				end
			end
		end
		bosh_endpoint_cache[domain] = { url = nil, expires = os_time() + bosh_cache_negative_ttl };
		callback(nil);
	end);
end

local function connect_s2s_bosh_out(session, bosh_url, on_error)
	local rid        = string.unpack(">I4", rand_bytes(4)); -- cryptographically random 32-bit seed (#7)
	local sid        = nil;
	local out_buffer = {};
	local polling    = false;
	local destroyed  = false;
	local idle_timer = nil;
	local listener   = get_s2s_listener();

	if not listener or not listener.register_outgoing then
		on_error("no-s2s-listener"); return;
	end

	-- Fake conn wires up the s2s stream parser; actual writes go via BOSH below.
	-- write() must do the BOSH buffering: mod_s2s.lua streamopened sets session.sends2s
	-- to use conn.write, overwriting our override below — so writes must land here.
	local fake_conn = setmetatable({}, { __index = function() return function() end; end });
	function fake_conn:write(data)
		if not destroyed and type(data) == "string" and data ~= "" then
			module:log("debug", "BOSH S2S fake_conn:write %s bytes to %s: %q", #data, tostring(session and session.to_host), data:sub(1,120));
			t_insert(out_buffer, data);
			if sid and not polling then do_poll(); end
		end
		return true;
	end
	function fake_conn:ip()      return bosh_url:match("^https?://([^/:]+)") or ""; end
	function fake_conn:ssl()     return nil; end
	function fake_conn:close()
		if destroyed then return; end  -- already closed, prevent double-terminate
		module:log("debug", "BOSH S2S fake_conn:close called for %s", tostring(session and session.to_host));
		destroyed = true;
		if sid then
			rid = rid + 1;
			http.request(bosh_url, {
				method  = "POST",
				headers = { ["Content-Type"] = "text/xml; charset=utf-8" },
				body    = "<body xmlns='" .. xmlns_bosh .. "' sid='" .. sid ..
				          "' rid='" .. tostring(rid) .. "' type='terminate'/>",
			}, function() end);
		end
	end;

	-- Wire up s2s stream parser; session.conn must be set before streamopened fires.
	session.conn = fake_conn;
	listener.register_outgoing(fake_conn, session);

	-- Idle timeout: close session if no successful poll within s2s_bosh_idle_timeout (#10)
	local function reset_idle_timer()
		if idle_timer then idle_timer:stop(); end
		idle_timer = module:add_timer(s2s_bosh_idle_timeout, function()
			if not destroyed then
				module:log("warn", "BOSH S2S out: idle timeout for %s", session.to_host);
				destroyed = true;
				session:close({ condition = "connection-timeout" });
			end
		end);
	end

	local do_poll;
	local schedule_poll;

	-- Override sends2s AFTER register_outgoing sets it up.
	session.sends2s = function(s)
		if destroyed then return false; end
		if st.is_stanza(s) and not s.attr.xmlns then
			s = st.clone(s);
			s.attr.xmlns = xmlns_server;
		end
		t_insert(out_buffer, tostring(s));
		if sid and not polling then do_poll(); end
		return true;
	end;
	session.send = session.sends2s;

	schedule_poll = function()
		if destroyed or not sid then return; end
		module:add_timer(0.5, function()
			if not polling and not destroyed and sid then do_poll(); end
		end);
	end;

	do_poll = function()
		if destroyed or not sid then return; end
		if rid >= MAX_RID then -- RID overflow: close cleanly (#8)
			destroyed = true;
			session:close({ condition = "undefined-condition", text = "RID overflow" });
			return;
		end
		polling = true;
		rid = rid + 1;
		local stanzas = t_concat(out_buffer);
		out_buffer = {};
		-- Include xmlns:db and xmlns:stream so stanzas using those prefixes are namespace-valid.
		local poll_body = "<body xmlns='" .. xmlns_bosh
		          .. "' xmlns:db='jabber:server:dialback'"
		          .. " xmlns:stream='http://etherx.jabber.org/streams'"
		          .. " sid='" .. sid
		          .. "' rid='" .. tostring(rid) .. "'>" .. stanzas .. "</body>";
		module:log("debug", "BOSH S2S poll send to %s: %s", session.to_host, poll_body:sub(1,400));
		http.request(bosh_url, {
			method  = "POST",
			headers = { ["Content-Type"] = "text/xml; charset=utf-8" },
			body    = poll_body,
		}, function(resp_body, code)
			polling = false;
			if destroyed then return; end
			if code ~= 200 then
				module:log("warn", "BOSH S2S out poll to %s: HTTP %d", session.to_host, code);
				on_error("http-" .. tostring(code)); return;
			end
			local parsed = xml_parse(resp_body);
			if not parsed then
				module:log("warn", "BOSH S2S out: bad XML in poll response from %s", session.to_host);
				on_error("parse-error"); return;
			end
			module:log("debug", "BOSH S2S poll resp from %s: type=%s body=%q", session.to_host, tostring(parsed.attr.type), resp_body:sub(1,300));
			if parsed.attr.type == "terminate" then session:close(); return; end
			local children = {};
			for _, child in ipairs(parsed.tags) do t_insert(children, tostring(child)); end
			local body_content = t_concat(children);
			if body_content ~= "" then
				listener.onincoming(fake_conn, body_content);
			end
			reset_idle_timer();
			schedule_poll();
		end);
	end;

	-- Override open_stream: the initial BOSH POST opens the XMPP stream.
	session.open_stream = function(session_self, from, to)
		from = from or session_self.from_host or module.host;
		to   = to   or session_self.to_host;
		if not from or not to then
			module:log("error", "BOSH S2S open_stream: from=%s to=%s — cannot open stream", tostring(from), tostring(to));
			on_error("missing-host"); return;
		end
		if rid >= MAX_RID then destroyed = true; session:close({ condition = "undefined-condition", text = "RID overflow" }); return; end
		rid  = rid + 1;
		out_buffer = {};
		http.request(bosh_url, {
			method  = "POST",
			headers = { ["Content-Type"] = "text/xml; charset=utf-8" },
			body    = "<body xmlns='" .. xmlns_bosh .. "'"
			         .. " xmlns:xmpp='" .. xmlns_xbosh .. "'"
			         .. " to='" .. to .. "' from='" .. from .. "'"
			         .. " rid='" .. tostring(rid) .. "'"
			         .. " wait='5' hold='1' xmpp:version='1.0'/>",
		}, function(resp_body, code)
			if destroyed then return; end
			if code ~= 200 then
				module:log("warn", "BOSH S2S out init to %s: HTTP %d", to, code);
				on_error("http-" .. tostring(code)); return;
			end
			local parsed = xml_parse(resp_body);
			if not parsed or not parsed.attr.sid then
				module:log("warn", "BOSH S2S out: no sid from %s — resp: %q", to, (resp_body or ""):sub(1,300));
				on_error("no-sid"); return;
			end
			sid = parsed.attr.sid;
			local resp_from = parsed.attr.from;
			-- Dialback (XEP-0220) keys are HMAC'd over the remote's stream id, which
			-- BOSH S2S carries as 'authid' (deliberately != sid). Using sid here makes
			-- every key the remote verifies come back type='invalid'.
			local stream_id = parsed.attr.authid or sid;
			local body_children = {};
			for _, child in ipairs(parsed.tags) do t_insert(body_children, tostring(child)); end
			local body_content = t_concat(body_children);
			module:log("debug", "BOSH S2S init resp: sid=%s body_content=%q", sid, body_content:sub(1,200));
			-- Feed synthetic <stream:stream> + features to the s2s state machine.
			local stream_xml = "<stream:stream"
				.. " from='" .. (resp_from or to) .. "'"
				.. " to='" .. from .. "'"
				.. " xmlns='jabber:server'"
				.. " xmlns:stream='http://etherx.jabber.org/streams'"
				.. " id='" .. stream_id .. "'"
				.. " version='1.0'>"
				.. body_content;
			if listener.onincoming then
				listener.onincoming(fake_conn, stream_xml);
			end
			reset_idle_timer();
			schedule_poll();
		end);
	end;

	session:open_stream(session.from_host, session.to_host);
end

local function GET_response(event)
	return module:fire_event("http-message", {
		response = event.response;
		title = "Prosody BOSH S2S endpoint";
		message = "BOSH S2S endpoint (custom s2s-over-BOSH federation). Point a configured peer at this URL.";
		warning = not (consider_secure or event.request.secure)
			and "This endpoint is not considered secure!" or nil;
	}) or "BOSH S2S endpoint.";
end

function module.add_host(module)
	module:depends("s2s");
	module:depends("http");

	-- Outbound: hook fired by mod_websocket_s2s when WS fails; BOSH is the fallback.
	module:hook("s2sout-pre-connect-bosh", function(event)
		local session = event.session;
		if session._bosh_tried then return; end
		local to_host = session.to_host;
		module:log("debug", "s2sout-pre-connect-bosh: BOSH discovery for %s", to_host);
		discover_s2s_bosh(to_host, function(bosh_url)
			local function safe_close_bosh(reason)
				if session.close then session:close(reason);
				else s2smanager.destroy_session(session, reason and reason.condition or "connection-failed"); end
			end
			if not bosh_url then
				module:log("warn", "s2sout-bosh: no BOSH S2S endpoint for %s", to_host);
				safe_close_bosh({ condition = "remote-connection-failed",
				                  text = "no BOSH S2S endpoint" });
				return;
			end
			session._bosh_tried = true;
			connect_s2s_bosh_out(session, bosh_url, function(err)
				module:log("warn", "BOSH S2S to %s failed: %s", to_host, tostring(err));
				safe_close_bosh({ condition = "remote-connection-failed" });
			end);
		end);
		return true;
	end, 90);

	-- Standalone outbound: intercept s2sout-pre-connect directly when mod_websocket_s2s
	-- is absent. Priority 90 (< WS module's 100) so WS takes precedence when both loaded
	-- (WS hooks at 100 and returns true, stopping propagation before this fires).
	-- db_verify sessions also route via BOSH: required when TCP 5269 and WS are both
	-- unavailable (e.g. Cloudflare-proxied servers). XEP-0220 allows unauthenticated
	-- verify sessions; dialback key exchange completes over the BOSH session.
	module:hook("s2sout-pre-connect", function(event)
		local session = event.session;
		if session._bosh_tried then return; end  -- prevent retry
		local to_host = session.to_host;
		module:log("debug", "s2sout-pre-connect(bosh-standalone): BOSH discovery for %s", to_host);
		-- Replace resolver with a hang resolver: net.connect calls next() but never gets a
		-- callback, so no TCP attempt is ever started. This prevents onfail from firing and
		-- destroying the session before our async BOSH init completes. The resolver hangs
		-- until the s2s_timeout (300s) fires, but BOSH establishes the session well before that.
		event.resolver = { hostname = "bosh-intercept",
			next = function(_, _cb) end,  -- intentionally never calls back
			last_error = "s2s-bosh-standalone intercept" };
		local function safe_close(reason)
			if session.close then session:close(reason);
			else s2smanager.destroy_session(session, reason and reason.condition or "connection-failed"); end
		end
		discover_s2s_bosh(to_host, function(bosh_url)
			if not bosh_url then
				module:log("warn", "s2sout(bosh-standalone): no BOSH endpoint for %s", to_host);
				safe_close({ condition = "remote-connection-failed", text = "no BOSH S2S endpoint" });
				return;
			end
			session._bosh_tried = true;
			connect_s2s_bosh_out(session, bosh_url, function(err)
				module:log("warn", "BOSH S2S to %s failed: %s", to_host, tostring(err));
				safe_close({ condition = "remote-connection-failed" });
			end);
		end);
		return true;  -- cancel TCP attempt; async BOSH connect in progress
	end, 90);

	-- Decrement per-domain counter when any BOSH S2S session is destroyed (#B3).
	-- Covers inactivity-timeout path where session_timeout calls s2smanager.destroy_session
	-- directly, bypassing bosh_close_stream (which also decrements). Guard prevents double-decrement.
	module:hook("s2s-destroyed", function(event)
		local session = event.session;
		local from = session and session.from_host;
		if from and not session._bosh_domain_decremented then
			session._bosh_domain_decremented = true;
			if sessions_by_domain[from] then
				sessions_by_domain[from] = math.max(0, sessions_by_domain[from] - 1);
			end
		end
	end);

	-- Replay deferred <bidi/> once dialback auth completes (#2)
	module:hook("s2s-authenticated", function(event)
		local session = event.session;
		if session._bidi_pending then
			session._bidi_pending = nil;
			session.log("debug", "BOSH S2S: replaying deferred <bidi/> post-auth");
			local bidi_st = st.stanza("bidi", { xmlns = "urn:xmpp:bidi" });
			local target = prosody.hosts[session.to_host];
			if target then
				target.events.fire_event("stanza/urn:xmpp:bidi:bidi", { origin = session, stanza = bidi_st });
			else
				prosody.events.fire_event("stanza/urn:xmpp:bidi:bidi", { origin = session, stanza = bidi_st });
			end
		end
	end);

	module:provides("http", {
		default_path = "/s2s-bosh";
		cors = { enabled = true };
		route = {
			["GET"]    = GET_response;
			["GET /"]  = GET_response;
			["POST"]   = handle_POST;
			["POST /"] = handle_POST;
		};
	});
end

if require "prosody.core.modulemanager".get_modules_for_host("*"):contains(module.name) then
	module:add_host();
end
