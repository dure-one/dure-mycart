-- mod_s2s_websocket: XEP-0468 Server-to-Server over WebSocket
-- Based on mod_websocket.lua adapted for S2S framing
-- Accepts: wss://domain/xmpp-s2s-websocket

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

local websocket_frames = require "prosody.net.websocket.frames";
local parse_frame = websocket_frames.parse;
local build_frame = websocket_frames.build;
local build_close = websocket_frames.build_close;

local t_concat = table.concat;

local stanza_size_limit = module:get_option_integer("s2s_stanza_size_limit", 1024 * 1024, 10000);
local frame_buffer_limit = module:get_option_integer("websocket_frame_buffer_limit", 2 * stanza_size_limit, 0);
local frame_fragment_limit = module:get_option_integer("websocket_frame_fragment_limit", 8, 0);
local stream_close_timeout = module:get_option_period("s2s_close_timeout", 5);
local consider_secure = module:get_option_boolean("consider_s2s_websocket_secure");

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

local function session_open_stream(session, from, to)
	session.send(st.stanza("open", {
		xmlns = xmlns_framing,
		from = from,
		to = to,
		id = session.streamid,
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
			session.send(stanza);
		end
		session.send(st.stanza("close", { xmlns = xmlns_framing }));
		function session.send() return false; end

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

	local listener = get_s2s_listener();
	if not listener then
		module:log("warn", "S2S service not available (s2s_ports not configured?)");
		return 503;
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

	local frameBuffer = dbuffer.new(frame_buffer_limit, frame_fragment_limit);

	add_filter(session, "bytes/in", function(data)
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
			cache[#cache+1] = filter_open_close(result);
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

if require "prosody.core.modulemanager".get_modules_for_host("*"):contains(module.name) then
	module:add_host();
end
