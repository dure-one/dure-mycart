-- mod_s2s_cf_mtls: XEP-0468 inbound S2S auth via Cloudflare mTLS Client-Cert header (RFC 9440)
--
-- Cloudflare terminates TLS so Prosody never sees the remote server's cert directly.
-- This module reads the RFC 9440 Client-Cert header that Cloudflare injects after
-- verifying the client certificate, parses it, and sets cert_chain_status /
-- cert_identity_status so Prosody's existing mod_saslauth offers and accepts
-- SASL EXTERNAL for inbound WebSocket S2S sessions.
--
-- Required Cloudflare setup (NOT automated — must be done manually):
--   Transform Rule: strip incoming Client-Cert, then set:
--     Client-Cert: concat(":", cf.tls_client_auth.cert_der_base64, ":")
--   WAF Rule: block /xmpp-s2s-websocket if !cf.tls_client_auth.cert_verified
--             or cf.tls_client_auth.cert_revoked
--   Origin firewall: Prosody HTTP port must NOT be reachable without Cloudflare,
--     otherwise any client can inject a fake Client-Cert header.

module:set_global();

local base64    = require "prosody.util.encodings".base64;
local x509_util = require "prosody.util.x509";
local ssl       = require "ssl";

-- Step 1: Global-level hook.
-- mod_websocket_s2s.lua fires "s2s-websocket-session" via the global module's event
-- bus (handle_request is a closure over the global module from module:set_global()).
-- At this point session.from_host is not yet set (stream <open> not received yet).
module:hook("s2s-websocket-session", function(event)
	local session = event.session;
	local request = event.request;
	if not (request and request.headers) then return; end

	-- Prosody normalizes HTTP headers: hyphens → underscores (see mod_websocket.lua)
	local cert_header = request.headers.client_cert;
	if not cert_header then return; end

	-- RFC 9440: header value is :base64encodedDER:
	local cert_b64 = cert_header:match("^:([A-Za-z0-9+/=]+):$");
	if not cert_b64 then
		session.log("warn", "s2s_cf_mtls: malformed Client-Cert header (not RFC 9440 format)");
		return;
	end

	local cert_der = base64.decode(cert_b64);
	if not cert_der then
		session.log("warn", "s2s_cf_mtls: base64 decode failed for Client-Cert header");
		return;
	end

	-- x509_util.der2pem has a Lua 5.4 integer bug (division yields float for gsub max count).
	-- Build PEM manually: base64-encode DER, wrap at 64 chars per line.
	local cert_pem = "-----BEGIN CERTIFICATE-----\n"
		.. base64.encode(cert_der):gsub("(.{64})", "%1\n")
		.. "\n-----END CERTIFICATE-----\n";

	local cert = ssl.loadcertificate(cert_pem);
	if not cert then
		session.log("warn", "s2s_cf_mtls: failed to load certificate from Client-Cert header");
		return;
	end

	session.cf_mtls_cert = cert;
	session.log("info", "s2s_cf_mtls: certificate stored from Client-Cert header");
end);

function module.add_host(module)
	-- Step 2: Per-host hook.
	-- mod_s2s.lua fires "s2s-stream-features" via module:context(to):fire_event(...)
	-- on the per-host event bus. By this point session.from_host is set.
	--
	-- Priority 1 runs before mod_saslauth's default-priority (0) hook which checks
	-- cert_chain_status == "valid" and cert_identity_status == "valid" before
	-- offering SASL EXTERNAL.
	--
	-- cert_chain_status is set "valid" unconditionally: Cloudflare WAF already
	-- verified the chain (and blocks requests where cert_verified is false).
	module:hook("s2s-stream-features", function(event)
		local session = event.origin;
		if not session.cf_mtls_cert then return; end
		if session.type ~= "s2sin_unauthed" then return; end

		local from = session.from_host;
		if not from then
			session.log("warn", "s2s_cf_mtls: from_host unknown at stream-features time");
			return;
		end

		-- verify_identity(host, service, cert) → true/false
		-- "xmpp-server" matches the SRV service name used for S2S cert SANs (RFC 6120)
		local valid = x509_util.verify_identity(from, "xmpp-server", session.cf_mtls_cert);
		if valid then
			session.cert_chain_status    = "valid";
			session.cert_identity_status = "valid";
			session.log("info", "s2s_cf_mtls: cert identity verified for %s via Client-Cert header", from);
		else
			session.log("warn", "s2s_cf_mtls: cert identity mismatch for %s (cert SAN does not match domain)", from);
		end
	end, 1);
end
