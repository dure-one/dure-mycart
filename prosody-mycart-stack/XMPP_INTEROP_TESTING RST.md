# XMPP Interop Testing — dure.co

**Date**: 2026-12-03  
**Server**: Prosody 13.0, dure.co  
**Tool**: [xmpp-interop-testing](https://xmpp-interop-testing.github.io/) `ghcr.io/xmpp-interop-testing/xmpp_interop_tests:latest` (Smack 4.6.0-alpha1)  
**Duration**: 363.871 s  

---

## Summary

| Result | Count |
|---|---|
| Total | 592 |
| **Passed** | **440** (74.3%) |
| Failed | 70 (11.8%) |
| Impossible / skipped | 82 (13.8%) |
| Errors | 0 |

Exit code: 2 (failures present).

---

## Test Environment

Tests run inside Docker on the dure.co server (`35.212.193.170`) using a PROXY-protocol bridge to reach Prosody's internal C2S port directly.  Connections were plaintext (`securityMode=disabled`); xmpp-proxy was bypassed because it enforces STARTTLS and the test framework cannot do two-stage TLS in the same session.

```
Docker container (xmpp_interop_tests)
  → 172.19.0.1:5222  (Python PROXY-header bridge)
  → 172.19.0.2:15222 (Prosody internal C2S with PROXY protocol)
```

Admin account used for test-user provisioning (XEP-0133): `admin@dure.co`.

---

## Failures (70)

### 1. XEP-0133 ServiceAdministrationIntegrationTest — 44 failures

All 44 service administration tests return `XMPPError: item-not-found - cancel`.

Prosody's `mod_admin_adhoc` implements only a small subset of XEP-0133 (add user, delete user, change password, kick user). The test suite expects the full XEP-0133 command set including: restart/shutdown service, disable/reenable users, blacklist/whitelist, MOTD, announcements, admin list, idle/active/registered user queries, session management, and welcome messages.

**Failed tests:**

| Test | Error |
|---|---|
| `testRestartServiceNoParams` | `item-not-found - cancel` |
| `testGetCommandsForUser` | `item-not-found - cancel` |
| `testGetCommandsForAdmin` | `item-not-found - cancel` |
| `testAddUser` | `item-not-found - cancel` |
| `testAddUserWithMismatchedPassword` | `item-not-found - cancel` |
| `testAddUserWithRemoteJid` | `item-not-found - cancel` |
| `testAddUserWithInvalidJid` | `item-not-found - cancel` |
| `testDeleteUser` | `item-not-found - cancel` |
| `testDeleteUserWithFullJid` | `item-not-found - cancel` |
| `testDisableUser` | `item-not-found - cancel` |
| `testDisableUserGetsSessionsTerminated` | `item-not-found - cancel` |
| `testDisableUserCantLogin` | `item-not-found - cancel` |
| `testDisableUserDoesntAffectRoster` | `item-not-found - cancel` |
| `testReenableUser` | `item-not-found - cancel` |
| `testReenableUserCanLogin` | `item-not-found - cancel` |
| `testReenableNonExistingUser` | `item-not-found - cancel` |
| `testReenableRemoteUser` | `item-not-found - cancel` |
| `testEndUserSessionFullJid` | `item-not-found - cancel` |
| `testEndUserSessionBareJid` | `item-not-found - cancel` |
| `testEndUserSessionTwoUsers` | `item-not-found - cancel` |
| `testChangePassword` | `item-not-found - cancel` |
| `testUserRoster` | `item-not-found - cancel` |
| `testGetUserLastLoginTime` | `item-not-found - cancel` |
| `testGetUserStatistics` | `item-not-found - cancel` |
| `testEditBlackList` | `item-not-found - cancel` |
| `testEditWhiteList` | `item-not-found - cancel` |
| `testGetRegisteredUsersNumber` | `item-not-found - cancel` |
| `testDisabledUsersNumber` | `item-not-found - cancel` |
| `testGetOnlineUsersNumber` | `item-not-found - cancel` |
| `testGetActiveUsersNumber` | `item-not-found - cancel` |
| `testGetIdleUsersNumber` | `item-not-found - cancel` |
| `testGetRegisteredUsersList` | `item-not-found - cancel` |
| `testDisabledUsersList` | `item-not-found - cancel` |
| `testGetOnlineUsersListSimple` | `item-not-found - cancel` |
| `testGetActiveUsersListSimple` | `item-not-found - cancel` |
| `testGetIdleUsersList` | `item-not-found - cancel` |
| `testSendAnnouncementToOnlineUsers` | `item-not-found - cancel` |
| `testSetMOTD` | `item-not-found - cancel` |
| `testEditMOTD` | `item-not-found - cancel` |
| `testDeleteMOTD` | `item-not-found - cancel` |
| `testSetWelcome` | `item-not-found - cancel` |
| `testDeleteWelcome` | `item-not-found - cancel` |
| `testEditAdminList` | `item-not-found - cancel` |
| `testShutdownServiceNoParams` | `item-not-found - cancel` |

**Root cause**: `mod_admin_adhoc` does not register XEP-0133 commands for most of the above. These are Prosody architectural gaps, not configuration issues.

---

### 2. RFC 6121 §8.5.3.2.1 MessageIntegrationTest — 9 failures

Message sent to a full JID that is offline (e.g., `user@dure.co/not-online-XXXXX`) is delivered to the user's other connected resources instead of being silently dropped.

RFC 6121 §8.5.3.2.1: a message addressed to a full JID for a resource that is not online SHOULD NOT be delivered to other resources.

**Failed tests (all with same pattern):**

| Test | Error |
|---|---|
| `testNormalMultipleResourcesPrioPositive` | Sent to offline full JID; delivered to `two-5fhft`, `8CNHUU6` |
| `testNormalOneResourcePrioPositive` | Sent to offline full JID; delivered to `two-5fhft` |
| `testNormalOneResourcePrioZero` | Sent to offline full JID; delivered to `two-5fhft` |
| `testNormalMultipleResourcesPrioPositiveAndNegative` | Delivered to other resource |
| `testNormalMultipleResourcesPrioDifferentPositive` | Delivered to other resource |
| `testNormalMultipleResourcesPrioZero` | Delivered to other resources |
| `testNormalMultipleResourcesPrioZeroAndNegative` | Delivered to other resource |
| `testNormalMultipleResourcesPrioDifferentNonNegative` | Delivered to other resource |
| `testNormalMultipleResourcesPrioDifferentNonNegativeAndNegative` | Delivered to other resource |

**Root cause**: Prosody delivers `type='normal'` messages addressed to an offline full JID to the user's available resources. Per RFC 6121 §8.5.3.2.1, the server MUST NOT do this for explicit full JID addressing.

---

### 3. RFC 6121 §2 Roster error semantics — 7 failures

#### 3a. Wrong error code for unauthorized roster access (3 failures)

Roster Set/Update addressed to another user returns `service-unavailable` instead of `forbidden`.

| Test | Expected | Got |
|---|---|---|
| `RFC6121Section2_1_SyntaxIntegrationTest.testRosterSetAddressedToDifferentUser` | `<forbidden>` | `<service-unavailable>` |
| `RFC6121Section2_3_AddIntegrationTest.testRosterSetNotAuthorized` | `<forbidden>` | `<service-unavailable>` |
| `RFC6121Section2_4_UpdateIntegrationTest.testRosterUpdateNotAuthorized` | `<forbidden>` | `<service-unavailable>` |

**Root cause**: Prosody returns `service-unavailable` for roster operations addressed to other users. RFC 6121 §2.1.1 requires `forbidden`.

#### 3b. No error for invalid roster groups (4 failures)

Roster set with duplicate group names or zero-length group name does not return an error.

| Test | Error |
|---|---|
| `RFC6121Section2_3_AddIntegrationTest.testRosterSetDuplicateGroups` | No error thrown (expected `XMPPErrorException`) |
| `RFC6121Section2_3_AddIntegrationTest.testRosterSetZeroLengthGroup` | No error thrown |
| `RFC6121Section2_4_UpdateIntegrationTest.testRosterUpdateDuplicateGroups` | No error thrown |
| `RFC6121Section2_4_UpdateIntegrationTest.testRosterUpdateZeroLengthGroup` | No error thrown |

**Root cause**: Prosody silently accepts duplicate and empty group names in roster sets without returning the required error.

#### 3c. Wrong error type for roster delete (1 failure)

| Test | Error |
|---|---|
| `RFC6121Section2_5_DeleteIntegrationTest.testRosterDeleteResult` | `XMPPError: item-not-found - modify` (expected `cancel`) |

---

### 4. RFC 6121 §8.5.1 — Non-existing user handling — 3 failures

| Test | Error |
|---|---|
| `testLocalDomainNoSuchUserIQBareJid` | IQ to `nonexistingusername@dure.co` returns a non-error result instead of error |
| `testLocalDomainNoSuchUserPresenceSubscribeTypeBareJid` | `subscribe` to non-existing bare JID gets a response (should be silently ignored) |
| `testLocalDomainNoSuchUserPresenceSubscribeTypeFullJid` | `subscribe` to non-existing full JID gets a response (should be silently ignored) |

**Root cause**: Prosody responds to IQ requests addressed to non-existing users instead of returning `service-unavailable` / ignoring. For presence `subscribe` to non-existing users, Prosody generates a response instead of silently discarding.

---

### 5. XEP-0030 ServiceDiscoveryIntegrationTest — 3 failures

| Test | Error |
|---|---|
| `testQueryItemsNonExistingEntityBareJidWithoutNode` | `service-unavailable - cancel` (expected `item-not-found`) |
| `testQueryItemsNonExistingEntityBareJidWithNode` | `service-unavailable - cancel` (expected `item-not-found`) |
| `testItemsQueryWithoutPresenceSubscriptionBareJidWithoutNode` | `service-unavailable - cancel` (expected `item-not-found` or no response) |

**Root cause**: Disco `#items` query to a non-existing bare JID returns `service-unavailable`. RFC 6120 and XEP-0030 require `item-not-found` for non-existing entities.

---

### 6. XEP-0054 VCardTempIntegrationTest — 2 failures

| Test | Error |
|---|---|
| `testForErrorWhenRecipientHasNoVCard` | Server did not return error when requesting vCard from user with no vCard |
| `testForErrorWhenRecipientDoesntExist` | Server did not return error when requesting vCard from non-existing user |

**Root cause**: `mod_vcard` returns an empty result instead of `item-not-found` when: (a) the user exists but has no vCard, or (b) the user does not exist.

---

### 7. ResourceBindingIntegrationTest — 1 failure

| Test | Error |
|---|---|
| `testSendStanzaBeforeLoginToSomeoneElse (LowLevel)` | Timeout 15000 ms: Expected error returned when sending message before resource binding, but no error received |

**Root cause**: Prosody silently discards (or ignores) stanzas sent on a connection that has not completed authentication/resource binding, rather than returning a stream error.

---

## Impossible / Skipped (82)

These tests were not executed because required server features were not advertised.

### XEP-0421 OccupantIdIntegrationTest — 67 impossible

**Reason**: `Unable to find a MUC service domain`

Prosody at dure.co does not have a Multi-User Chat (MUC) service configured, or the MUC service does not advertise itself in service discovery. XEP-0421 (Unique and Stable Occupant Identifiers for MUC) requires a functioning MUC domain.

**All 67 tests cover**: join/leave presence, message reflection, nickname changes, role changes (moderator/participant/visitor), affiliation changes (member/admin/owner/outcast/none), and rejoin behavior — all with stable occupant IDs.

### XEP-0410 MucSelfPingIntegrationTest — 3 impossible

**Reason**: `Unable to find a MUC service domain`

Same root cause as XEP-0421. Requires a MUC domain.

### XEP-0199 PingServerIntegrationTest — 3 impossible

**Reason**: `Server advertises support for urn:xmpp:ping (which means the no-support use-case cannot be tested)`

These tests verify correct behavior when a server does NOT support XEP-0199. Because dure.co's Prosody does support ping (correctly), the negative-case tests cannot run. This is expected / correct behavior — not a deficiency.

### RFC 6121 §2 — 8 impossible (test framework limitation)

**Reason**: `The test implementation requires the connection used for testing to not have sent initial presence (but current configuration causes initial presence to be sent automatically)`

6 tests require a connection with no initial presence; the test framework auto-sends presence and cannot be configured otherwise. This is a test framework limitation, not a server issue.

**Reason** (2 tests): `Instead of individual roster pushes, the server sent the entire roster in response to a roster 'ver' request. That's acceptable behavior, but not useful for the purpose of this test.`

RFC 6121 permits returning the full roster on a `ver` request; Prosody does this. The test cannot evaluate the condensed-pushes path, but the server behavior is correct.

---

## Recommendations

### High priority (spec violations affecting real clients)

| Issue | RFC / XEP | Action |
|---|---|---|
| Message to offline full JID delivered to other resources | RFC 6121 §8.5.3.2.1 | Fix routing: when full JID is not online, return `service-unavailable` or store offline; do not fan out to other resources |
| Roster unauthorized access returns `service-unavailable` instead of `forbidden` | RFC 6121 §2.1.1 | Change error code in `mod_roster` from `service-unavailable` to `forbidden` for cross-user roster operations |
| IQ to non-existing user returns non-error result | RFC 6121 §8.5.1 | Return `service-unavailable` for IQ to non-existing local user |
| Presence `subscribe` to non-existing user gets response | RFC 6121 §8.5.1 | Silently discard `subscribe` addressed to non-existing local JID |

### Medium priority

| Issue | RFC / XEP | Action |
|---|---|---|
| Duplicate / empty roster groups accepted silently | RFC 6121 §2 | Reject with `bad-request` in `mod_roster` |
| Roster delete returns `modify` instead of `cancel` | RFC 6121 §2.5 | Fix error type in `mod_roster` |
| Disco `#items` to non-existing entity returns `service-unavailable` | XEP-0030 | Return `item-not-found` |
| vCard for no-vCard / non-existing user returns empty result | XEP-0054 | Return `item-not-found` in `mod_vcard` |
| Pre-auth stanza gets no error | RFC 6120 §6 | Return stream error for stanzas before resource binding |

### Low priority / architectural

| Issue | RFC / XEP | Action |
|---|---|---|
| XEP-0133 admin command set incomplete | XEP-0133 | Extend `mod_admin_adhoc` or add missing commands; 44 tests affected |
| MUC not configured | XEP-0045, XEP-0421, XEP-0410 | Add `mod_muc` with a MUC subdomain to unlock 70 impossible tests |

---

## Appendix: Raw test counts by class

| Class | Total | Passed | Failed | Impossible |
|---|---|---|---|---|
| `ServiceAdministrationIntegrationTest` | 44 | 0 | 44 | 0 |
| `OccupantIdIntegrationTest` | 67 | 0 | 0 | 67 |
| `RFC6121Section8_5_3_2_1_MessageIntegrationTest` | ~20 | ~11 | 9 | 0 |
| `RFC6121Section2_3_AddIntegrationTest` | ~7 | ~1 | 3 | 2+1 |
| `RFC6121Section2_4_UpdateIntegrationTest` | ~7 | ~1 | 3 | 2+1 |
| `RFC6121Section2_5_DeleteIntegrationTest` | ~5 | ~1 | 1 | 2 |
| `RFC6121Section8_5_1_IntegrationTest` | ~5 | ~2 | 3 | 0 |
| `ServiceDiscoveryIntegrationTest` | ~20 | ~17 | 3 | 0 |
| `VCardTempIntegrationTest` | ~6 | ~1 | 2 | 1 |
| `MucSelfPingIntegrationTest` | 3 | 0 | 0 | 3 |
| `PingServerIntegrationTest` | ~6 | ~3 | 0 | 3 |
| `RFC6121Section2_6a_VerStreamFeatureIntegrationTest` | ~4 | ~2 | 0 | 2 |
| `ResourceBindingIntegrationTest` | ~3 | ~2 | 1 | 0 |
| All others | ~390 | ~390 | 0 | 0 |

---

## Passed (440)

- ChatTest.chatManagerTest (Normal)
- ChatTest.testProperties (Normal)
- CsiIntegrationTest.detectDiscoInfoChangeTestSubscribed (Normal)
- CsiIntegrationTest.detectDiscoInfoChangeTestUnsubscribed (Normal)
- CsiIntegrationTest.detectDiscoItemsChangeTestSubscribed (Normal)
- CsiIntegrationTest.detectDiscoItemsChangeTestUnsubscribed (Normal)
- CsiIntegrationTest.markActiveTest (Normal)
- CsiIntegrationTest.markInactiveTest (Normal)
- EntityCapsTest.testCapsChanged (Normal)
- EntityCapsTest.testEntityCaps (Normal)
- EntityCapsTest.testLocalEntityCaps (Normal)
- EntityCapsTest.testPreventDiscoInfo (Normal)
- FormTest.testFilloutForm (Normal)
- IncomingMessageListenerIntegrationTest.test (Normal)
- IoTControlIntegrationTest.controlTest (Normal)
- IoTDataIntegrationTest.dataTest (Normal)
- LoginIntegrationTest.testInvalidLogin (LowLevel, tcp)
- LowLevelRosterIntegrationTest.testPresenceEventListenersOffline (LowLevel, tcp)
- LowLevelSubscriptionIntegrationTest.testSubscriptionRequestOffline (LowLevel, tcp)
- LowLevelSubscriptionIntegrationTest.testSubscriptionRequestOfflineWithExtension (LowLevel, tcp)
- MamIntegrationTest.mamPageTest (Normal)
- MamIntegrationTest.mamTest (Normal)
- ModularXmppClientToServerConnectionLowLevelIntegrationTest.testDisconnectAfterConnect (SpecificLowLevel)
- ModularXmppClientToServerConnectionLowLevelIntegrationTest.testDisconnectNeverConnected (SpecificLowLevel)
- OXInstantMessagingIntegrationTest.basicInstantMessagingTest (Normal)
- OutgoingMessageListenerIntegrationTest.outgoingMessageListenerTest (Normal)
- PingServerIntegrationTest.pingServerWithSupportNoToAddress (Normal)
- PingServerIntegrationTest.pingServerWithSupportToBareClientJid (Normal)
- PingServerIntegrationTest.pingServerWithSupportToDomainJid (Normal)
- RFC6121Section2_1_SyntaxIntegrationTest.testRosterSetWithInvalidSubscriptionAttribute (Normal)
- RFC6121Section2_1_SyntaxIntegrationTest.testRosterSetWithIrregularSubscriptionAttribute (Normal)
- RFC6121Section2_3_AddIntegrationTest.testRosterSetGeneratesPushToInterestedResourceOtherResourceWithInitialPresence (Normal)
- RFC6121Section2_3_AddIntegrationTest.testRosterSetGeneratesPushToInterestedResourceSelfWithInitialPresence (Normal)
- RFC6121Section2_3_AddIntegrationTest.testRosterSetMultipleItems (Normal)
- RFC6121Section2_3_AddIntegrationTest.testRosterSetResult (Normal)
- RFC6121Section2_4_UpdateIntegrationTest.testRosterUpdateAddGroup (Normal)
- RFC6121Section2_4_UpdateIntegrationTest.testRosterUpdateChangeHandle (Normal)
- RFC6121Section2_4_UpdateIntegrationTest.testRosterUpdateDeleteAllGroups (Normal)
- RFC6121Section2_4_UpdateIntegrationTest.testRosterUpdateDeleteGroup (Normal)
- RFC6121Section2_4_UpdateIntegrationTest.testRosterUpdateDeleteHandle (Normal)
- RFC6121Section2_4_UpdateIntegrationTest.testRosterUpdateGeneratesPushToInterestedResourceOtherResourceWithInitialPresence (Normal)
- RFC6121Section2_4_UpdateIntegrationTest.testRosterUpdateGeneratesPushToInterestedResourceSelfWithInitialPresence (Normal)
- RFC6121Section2_4_UpdateIntegrationTest.testRosterUpdateMultipleItems (Normal)
- RFC6121Section2_4_UpdateIntegrationTest.testRosterUpdateResult (Normal)
- RFC6121Section2_5_DeleteIntegrationTest.testRosterDeleteCausesUnsubscribe (Normal)
- RFC6121Section2_5_DeleteIntegrationTest.testRosterDeleteCausesUnsubscribeAndUnsubscribed (Normal)
- RFC6121Section2_5_DeleteIntegrationTest.testRosterDeleteCausesUnsubscribed (Normal)
- RFC6121Section2_5_DeleteIntegrationTest.testRosterDeleteGeneratesPushToInterestedResourceOtherResourceWithInitialPresence (Normal)
- RFC6121Section2_5_DeleteIntegrationTest.testRosterDeleteGeneratesPushToInterestedResourceSelfWithInitialPresence (Normal)
- RFC6121Section2_5_DeleteIntegrationTest.testRosterDeleteNonExistingItem (Normal)
- RFC6121Section2_6a_VerStreamFeatureIntegrationTest.testRosterVerEmpty (Normal)
- RFC6121Section2_6a_VerStreamFeatureIntegrationTest.testRosterVerEmptyGetsRosterAdd (Normal)
- RFC6121Section2_6a_VerStreamFeatureIntegrationTest.testRosterVerMissing (Normal)
- RFC6121Section2_6a_VerStreamFeatureIntegrationTest.testRosterVerStable (Normal)
- RFC6121Section2_6b_VerRequestIntegrationTest.testRosterItemAddition (Normal)
- RFC6121Section2_6b_VerRequestIntegrationTest.testRosterItemModificationGroupAddition (Normal)
- RFC6121Section2_6b_VerRequestIntegrationTest.testRosterItemModificationGroupAdditionAnother (Normal)
- RFC6121Section2_6b_VerRequestIntegrationTest.testRosterItemModificationGroupModification (Normal)
- RFC6121Section2_6b_VerRequestIntegrationTest.testRosterItemModificationGroupRemoval (Normal)
- RFC6121Section2_6b_VerRequestIntegrationTest.testRosterItemModificationGroupRemovalLast (Normal)
- RFC6121Section2_6b_VerRequestIntegrationTest.testRosterItemModificationHandleAddition (Normal)
- RFC6121Section2_6b_VerRequestIntegrationTest.testRosterItemModificationHandleModification (Normal)
- RFC6121Section2_6b_VerRequestIntegrationTest.testRosterItemModificationHandleRemoval (Normal)
- RFC6121Section2_6b_VerRequestIntegrationTest.testRosterItemRemoval (Normal)
- RFC6121Section2_6c_VerSuccessIntegrationTest.testRosterItemAddition (Normal)
- RFC6121Section2_6c_VerSuccessIntegrationTest.testRosterItemModificationGroupAddition (Normal)
- RFC6121Section2_6c_VerSuccessIntegrationTest.testRosterItemModificationGroupAdditionAnother (Normal)
- RFC6121Section2_6c_VerSuccessIntegrationTest.testRosterItemModificationGroupModification (Normal)
- RFC6121Section2_6c_VerSuccessIntegrationTest.testRosterItemModificationGroupRemoval (Normal)
- RFC6121Section2_6c_VerSuccessIntegrationTest.testRosterItemModificationGroupRemovalLast (Normal)
- RFC6121Section2_6c_VerSuccessIntegrationTest.testRosterItemModificationHandleAddition (Normal)
- RFC6121Section2_6c_VerSuccessIntegrationTest.testRosterItemModificationHandleModification (Normal)
- RFC6121Section2_6c_VerSuccessIntegrationTest.testRosterItemModificationHandleRemoval (Normal)
- RFC6121Section2_6c_VerSuccessIntegrationTest.testRosterItemRemoval (Normal)
- RFC6121Section8_5_1_IntegrationTest.testLocalDomainNoSuchUserIQFullJid (Normal)
- RFC6121Section8_5_1_IntegrationTest.testLocalDomainNoSuchUserMessageBareJid (Normal)
- RFC6121Section8_5_1_IntegrationTest.testLocalDomainNoSuchUserMessageFullJid (Normal)
- RFC6121Section8_5_1_IntegrationTest.testLocalDomainNoSuchUserPresenceNoTypeBareJid (Normal)
- RFC6121Section8_5_1_IntegrationTest.testLocalDomainNoSuchUserPresenceNoTypeFullJid (Normal)
- RFC6121Section8_5_1_IntegrationTest.testLocalDomainNoSuchUserPresenceProbeBareJid (Normal)
- RFC6121Section8_5_1_IntegrationTest.testLocalDomainNoSuchUserPresenceProbeFullJid (Normal)
- RFC6121Section8_5_1_IntegrationTest.testLocalDomainNoSuchUserPresenceSubscribedTypeBareJid (Normal)
- RFC6121Section8_5_1_IntegrationTest.testLocalDomainNoSuchUserPresenceSubscribedTypeFullJid (Normal)
- RFC6121Section8_5_1_IntegrationTest.testLocalDomainNoSuchUserPresenceUnavailableTypeBareJid (Normal)
- RFC6121Section8_5_1_IntegrationTest.testLocalDomainNoSuchUserPresenceUnavailableTypeFullJid (Normal)
- RFC6121Section8_5_1_IntegrationTest.testLocalDomainNoSuchUserPresenceUnsubscribeTypeBareJid (Normal)
- RFC6121Section8_5_1_IntegrationTest.testLocalDomainNoSuchUserPresenceUnsubscribeTypeFullJid (Normal)
- RFC6121Section8_5_1_IntegrationTest.testLocalDomainNoSuchUserPresenceUnsubscribedTypeBareJid (Normal)
- RFC6121Section8_5_1_IntegrationTest.testLocalDomainNoSuchUserPresenceUnsubscribedTypeFullJid (Normal)
- RFC6121Section8_5_2_1_1_MessageIntegrationTest.testChatMultipleResourcesPrioDifferentNonNegative (Normal)
- RFC6121Section8_5_2_1_1_MessageIntegrationTest.testChatMultipleResourcesPrioDifferentNonNegativeAndNegative (Normal)
- RFC6121Section8_5_2_1_1_MessageIntegrationTest.testChatMultipleResourcesPrioDifferentPositive (Normal)
- RFC6121Section8_5_2_1_1_MessageIntegrationTest.testChatMultipleResourcesPrioDifferentPositiveAndNegative (Normal)
- RFC6121Section8_5_2_1_1_MessageIntegrationTest.testChatMultipleResourcesPrioNegative (Normal)
- RFC6121Section8_5_2_1_1_MessageIntegrationTest.testChatMultipleResourcesPrioPositive (Normal)
- RFC6121Section8_5_2_1_1_MessageIntegrationTest.testChatMultipleResourcesPrioPositiveAndNegative (Normal)
- RFC6121Section8_5_2_1_1_MessageIntegrationTest.testChatMultipleResourcesPrioZero (Normal)
- RFC6121Section8_5_2_1_1_MessageIntegrationTest.testChatMultipleResourcesPrioZeroAndNegative (Normal)
- RFC6121Section8_5_2_1_1_MessageIntegrationTest.testChatOneResourcePrioNegative (Normal)
- RFC6121Section8_5_2_1_1_MessageIntegrationTest.testChatOneResourcePrioPositive (Normal)
- RFC6121Section8_5_2_1_1_MessageIntegrationTest.testChatOneResourcePrioZero (Normal)
- RFC6121Section8_5_2_1_1_MessageIntegrationTest.testErrorMultipleResourcesPrioDifferentNonNegative (Normal)
- RFC6121Section8_5_2_1_1_MessageIntegrationTest.testErrorMultipleResourcesPrioDifferentNonNegativeAndNegative (Normal)
- RFC6121Section8_5_2_1_1_MessageIntegrationTest.testErrorMultipleResourcesPrioDifferentPositive (Normal)
- RFC6121Section8_5_2_1_1_MessageIntegrationTest.testErrorMultipleResourcesPrioDifferentPositiveAndNegative (Normal)
- RFC6121Section8_5_2_1_1_MessageIntegrationTest.testErrorMultipleResourcesPrioNegative (Normal)
- RFC6121Section8_5_2_1_1_MessageIntegrationTest.testErrorMultipleResourcesPrioPositive (Normal)
- RFC6121Section8_5_2_1_1_MessageIntegrationTest.testErrorMultipleResourcesPrioPositiveAndNegative (Normal)
- RFC6121Section8_5_2_1_1_MessageIntegrationTest.testErrorMultipleResourcesPrioZero (Normal)
- RFC6121Section8_5_2_1_1_MessageIntegrationTest.testErrorMultipleResourcesPrioZeroAndNegative (Normal)
- RFC6121Section8_5_2_1_1_MessageIntegrationTest.testErrorOneResourcePrioNegative (Normal)
- RFC6121Section8_5_2_1_1_MessageIntegrationTest.testErrorOneResourcePrioPositive (Normal)
- RFC6121Section8_5_2_1_1_MessageIntegrationTest.testErrorOneResourcePrioZero (Normal)
- RFC6121Section8_5_2_1_1_MessageIntegrationTest.testGroupchatMultipleResourcesPrioDifferentNonNegative (Normal)
- RFC6121Section8_5_2_1_1_MessageIntegrationTest.testGroupchatMultipleResourcesPrioDifferentNonNegativeAndNegative (Normal)
- RFC6121Section8_5_2_1_1_MessageIntegrationTest.testGroupchatMultipleResourcesPrioDifferentPositive (Normal)
- RFC6121Section8_5_2_1_1_MessageIntegrationTest.testGroupchatMultipleResourcesPrioDifferentPositiveAndNegative (Normal)
- RFC6121Section8_5_2_1_1_MessageIntegrationTest.testGroupchatMultipleResourcesPrioNegative (Normal)
- RFC6121Section8_5_2_1_1_MessageIntegrationTest.testGroupchatMultipleResourcesPrioPositive (Normal)
- RFC6121Section8_5_2_1_1_MessageIntegrationTest.testGroupchatMultipleResourcesPrioPositiveAndNegative (Normal)
- RFC6121Section8_5_2_1_1_MessageIntegrationTest.testGroupchatMultipleResourcesPrioZero (Normal)
- RFC6121Section8_5_2_1_1_MessageIntegrationTest.testGroupchatMultipleResourcesPrioZeroAndNegative (Normal)
- RFC6121Section8_5_2_1_1_MessageIntegrationTest.testGroupchatOneResourcePrioNegative (Normal)
- RFC6121Section8_5_2_1_1_MessageIntegrationTest.testGroupchatOneResourcePrioPositive (Normal)
- RFC6121Section8_5_2_1_1_MessageIntegrationTest.testGroupchatOneResourcePrioZero (Normal)
- RFC6121Section8_5_2_1_1_MessageIntegrationTest.testHeadlineMultipleResourcesPrioDifferentNonNegative (Normal)
- RFC6121Section8_5_2_1_1_MessageIntegrationTest.testHeadlineMultipleResourcesPrioDifferentNonNegativeAndNegative (Normal)
- RFC6121Section8_5_2_1_1_MessageIntegrationTest.testHeadlineMultipleResourcesPrioDifferentPositive (Normal)
- RFC6121Section8_5_2_1_1_MessageIntegrationTest.testHeadlineMultipleResourcesPrioDifferentPositiveAndNegative (Normal)
- RFC6121Section8_5_2_1_1_MessageIntegrationTest.testHeadlineMultipleResourcesPrioNegative (Normal)
- RFC6121Section8_5_2_1_1_MessageIntegrationTest.testHeadlineMultipleResourcesPrioPositive (Normal)
- RFC6121Section8_5_2_1_1_MessageIntegrationTest.testHeadlineMultipleResourcesPrioPositiveAndNegative (Normal)
- RFC6121Section8_5_2_1_1_MessageIntegrationTest.testHeadlineMultipleResourcesPrioZero (Normal)
- RFC6121Section8_5_2_1_1_MessageIntegrationTest.testHeadlineMultipleResourcesPrioZeroAndNegative (Normal)
- RFC6121Section8_5_2_1_1_MessageIntegrationTest.testHeadlineOneResourcePrioNegative (Normal)
- RFC6121Section8_5_2_1_1_MessageIntegrationTest.testHeadlineOneResourcePrioPositive (Normal)
- RFC6121Section8_5_2_1_1_MessageIntegrationTest.testHeadlineOneResourcePrioZero (Normal)
- RFC6121Section8_5_2_1_1_MessageIntegrationTest.testNormalMultipleResourcesPrioDifferentNonNegative (Normal)
- RFC6121Section8_5_2_1_1_MessageIntegrationTest.testNormalMultipleResourcesPrioDifferentNonNegativeAndNegative (Normal)
- RFC6121Section8_5_2_1_1_MessageIntegrationTest.testNormalMultipleResourcesPrioDifferentPositive (Normal)
- RFC6121Section8_5_2_1_1_MessageIntegrationTest.testNormalMultipleResourcesPrioDifferentPositiveAndNegative (Normal)
- RFC6121Section8_5_2_1_1_MessageIntegrationTest.testNormalMultipleResourcesPrioNegative (Normal)
- RFC6121Section8_5_2_1_1_MessageIntegrationTest.testNormalMultipleResourcesPrioPositive (Normal)
- RFC6121Section8_5_2_1_1_MessageIntegrationTest.testNormalMultipleResourcesPrioPositiveAndNegative (Normal)
- RFC6121Section8_5_2_1_1_MessageIntegrationTest.testNormalMultipleResourcesPrioZero (Normal)
- RFC6121Section8_5_2_1_1_MessageIntegrationTest.testNormalMultipleResourcesPrioZeroAndNegative (Normal)
- RFC6121Section8_5_2_1_1_MessageIntegrationTest.testNormalOneResourcePrioNegative (Normal)
- RFC6121Section8_5_2_1_1_MessageIntegrationTest.testNormalOneResourcePrioPositive (Normal)
- RFC6121Section8_5_2_1_1_MessageIntegrationTest.testNormalOneResourcePrioZero (Normal)
- RFC6121Section8_5_2_1_2_PresenceIntegrationTest.testAvailableMultipleResourcesPrioDifferentNonNegative (Normal)
- RFC6121Section8_5_2_1_2_PresenceIntegrationTest.testAvailableMultipleResourcesPrioDifferentNonNegativeAndNegative (Normal)
- RFC6121Section8_5_2_1_2_PresenceIntegrationTest.testAvailableMultipleResourcesPrioDifferentPositive (Normal)
- RFC6121Section8_5_2_1_2_PresenceIntegrationTest.testAvailableMultipleResourcesPrioDifferentPositiveAndNegative (Normal)
- RFC6121Section8_5_2_1_2_PresenceIntegrationTest.testAvailableMultipleResourcesPrioNegative (Normal)
- RFC6121Section8_5_2_1_2_PresenceIntegrationTest.testAvailableMultipleResourcesPrioPositive (Normal)
- RFC6121Section8_5_2_1_2_PresenceIntegrationTest.testAvailableMultipleResourcesPrioPositiveAndNegative (Normal)
- RFC6121Section8_5_2_1_2_PresenceIntegrationTest.testAvailableMultipleResourcesPrioZero (Normal)
- RFC6121Section8_5_2_1_2_PresenceIntegrationTest.testAvailableMultipleResourcesPrioZeroAndNegative (Normal)
- RFC6121Section8_5_2_1_2_PresenceIntegrationTest.testAvailableOneResourcePrioNegative (Normal)
- RFC6121Section8_5_2_1_2_PresenceIntegrationTest.testAvailableOneResourcePrioPositive (Normal)
- RFC6121Section8_5_2_1_2_PresenceIntegrationTest.testAvailableOneResourcePrioZero (Normal)
- RFC6121Section8_5_2_1_2_PresenceIntegrationTest.testUnavailableMultipleResourcesPrioDifferentNonNegative (Normal)
- RFC6121Section8_5_2_1_2_PresenceIntegrationTest.testUnavailableMultipleResourcesPrioDifferentNonNegativeAndNegative (Normal)
- RFC6121Section8_5_2_1_2_PresenceIntegrationTest.testUnavailableMultipleResourcesPrioDifferentPositive (Normal)
- RFC6121Section8_5_2_1_2_PresenceIntegrationTest.testUnavailableMultipleResourcesPrioDifferentPositiveAndNegative (Normal)
- RFC6121Section8_5_2_1_2_PresenceIntegrationTest.testUnavailableMultipleResourcesPrioNegative (Normal)
- RFC6121Section8_5_2_1_2_PresenceIntegrationTest.testUnavailableMultipleResourcesPrioPositive (Normal)
- RFC6121Section8_5_2_1_2_PresenceIntegrationTest.testUnavailableMultipleResourcesPrioPositiveAndNegative (Normal)
- RFC6121Section8_5_2_1_2_PresenceIntegrationTest.testUnavailableMultipleResourcesPrioZero (Normal)
- RFC6121Section8_5_2_1_2_PresenceIntegrationTest.testUnavailableMultipleResourcesPrioZeroAndNegative (Normal)
- RFC6121Section8_5_2_1_2_PresenceIntegrationTest.testUnavailableOneResourcePrioNegative (Normal)
- RFC6121Section8_5_2_1_2_PresenceIntegrationTest.testUnavailableOneResourcePrioPositive (Normal)
- RFC6121Section8_5_2_1_2_PresenceIntegrationTest.testUnavailableOneResourcePrioZero (Normal)
- RFC6121Section8_5_2_1_3_IqIntegrationTest.testSupportedGetMultipleResourcesPrioDifferentNonNegative (Normal)
- RFC6121Section8_5_2_1_3_IqIntegrationTest.testSupportedGetMultipleResourcesPrioDifferentNonNegativeAndNegative (Normal)
- RFC6121Section8_5_2_1_3_IqIntegrationTest.testSupportedGetMultipleResourcesPrioDifferentPositive (Normal)
- RFC6121Section8_5_2_1_3_IqIntegrationTest.testSupportedGetMultipleResourcesPrioDifferentPositiveAndNegative (Normal)
- RFC6121Section8_5_2_1_3_IqIntegrationTest.testSupportedGetMultipleResourcesPrioNegative (Normal)
- RFC6121Section8_5_2_1_3_IqIntegrationTest.testSupportedGetMultipleResourcesPrioPositive (Normal)
- RFC6121Section8_5_2_1_3_IqIntegrationTest.testSupportedGetMultipleResourcesPrioPositiveAndNegative (Normal)
- RFC6121Section8_5_2_1_3_IqIntegrationTest.testSupportedGetMultipleResourcesPrioZero (Normal)
- RFC6121Section8_5_2_1_3_IqIntegrationTest.testSupportedGetMultipleResourcesPrioZeroAndNegative (Normal)
- RFC6121Section8_5_2_1_3_IqIntegrationTest.testSupportedGetOneResourcePrioNegative (Normal)
- RFC6121Section8_5_2_1_3_IqIntegrationTest.testSupportedGetOneResourcePrioPositive (Normal)
- RFC6121Section8_5_2_1_3_IqIntegrationTest.testSupportedGetOneResourcePrioZero (Normal)
- RFC6121Section8_5_2_1_3_IqIntegrationTest.testSupportedSetMultipleResourcesPrioDifferentNonNegative (Normal)
- RFC6121Section8_5_2_1_3_IqIntegrationTest.testSupportedSetMultipleResourcesPrioDifferentNonNegativeAndNegative (Normal)
- RFC6121Section8_5_2_1_3_IqIntegrationTest.testSupportedSetMultipleResourcesPrioDifferentPositive (Normal)
- RFC6121Section8_5_2_1_3_IqIntegrationTest.testSupportedSetMultipleResourcesPrioDifferentPositiveAndNegative (Normal)
- RFC6121Section8_5_2_1_3_IqIntegrationTest.testSupportedSetMultipleResourcesPrioNegative (Normal)
- RFC6121Section8_5_2_1_3_IqIntegrationTest.testSupportedSetMultipleResourcesPrioPositive (Normal)
- RFC6121Section8_5_2_1_3_IqIntegrationTest.testSupportedSetMultipleResourcesPrioPositiveAndNegative (Normal)
- RFC6121Section8_5_2_1_3_IqIntegrationTest.testSupportedSetMultipleResourcesPrioZero (Normal)
- RFC6121Section8_5_2_1_3_IqIntegrationTest.testSupportedSetMultipleResourcesPrioZeroAndNegative (Normal)
- RFC6121Section8_5_2_1_3_IqIntegrationTest.testSupportedSetOneResourcePrioNegative (Normal)
- RFC6121Section8_5_2_1_3_IqIntegrationTest.testSupportedSetOneResourcePrioPositive (Normal)
- RFC6121Section8_5_2_1_3_IqIntegrationTest.testSupportedSetOneResourcePrioZero (Normal)
- RFC6121Section8_5_2_1_3_IqIntegrationTest.testUnsupportedGetMultipleResourcesPrioDifferentNonNegative (Normal)
- RFC6121Section8_5_2_1_3_IqIntegrationTest.testUnsupportedGetMultipleResourcesPrioDifferentNonNegativeAndNegative (Normal)
- RFC6121Section8_5_2_1_3_IqIntegrationTest.testUnsupportedGetMultipleResourcesPrioDifferentPositive (Normal)
- RFC6121Section8_5_2_1_3_IqIntegrationTest.testUnsupportedGetMultipleResourcesPrioDifferentPositiveAndNegative (Normal)
- RFC6121Section8_5_2_1_3_IqIntegrationTest.testUnsupportedGetMultipleResourcesPrioNegative (Normal)
- RFC6121Section8_5_2_1_3_IqIntegrationTest.testUnsupportedGetMultipleResourcesPrioPositive (Normal)
- RFC6121Section8_5_2_1_3_IqIntegrationTest.testUnsupportedGetMultipleResourcesPrioPositiveAndNegative (Normal)
- RFC6121Section8_5_2_1_3_IqIntegrationTest.testUnsupportedGetMultipleResourcesPrioZero (Normal)
- RFC6121Section8_5_2_1_3_IqIntegrationTest.testUnsupportedGetMultipleResourcesPrioZeroAndNegative (Normal)
- RFC6121Section8_5_2_1_3_IqIntegrationTest.testUnsupportedGetOneResourcePrioNegative (Normal)
- RFC6121Section8_5_2_1_3_IqIntegrationTest.testUnsupportedGetOneResourcePrioPositive (Normal)
- RFC6121Section8_5_2_1_3_IqIntegrationTest.testUnsupportedGetOneResourcePrioZero (Normal)
- RFC6121Section8_5_2_1_3_IqIntegrationTest.testUnsupportedSetMultipleResourcesPrioDifferentNonNegative (Normal)
- RFC6121Section8_5_2_1_3_IqIntegrationTest.testUnsupportedSetMultipleResourcesPrioDifferentNonNegativeAndNegative (Normal)
- RFC6121Section8_5_2_1_3_IqIntegrationTest.testUnsupportedSetMultipleResourcesPrioDifferentPositive (Normal)
- RFC6121Section8_5_2_1_3_IqIntegrationTest.testUnsupportedSetMultipleResourcesPrioDifferentPositiveAndNegative (Normal)
- RFC6121Section8_5_2_1_3_IqIntegrationTest.testUnsupportedSetMultipleResourcesPrioNegative (Normal)
- RFC6121Section8_5_2_1_3_IqIntegrationTest.testUnsupportedSetMultipleResourcesPrioPositive (Normal)
- RFC6121Section8_5_2_1_3_IqIntegrationTest.testUnsupportedSetMultipleResourcesPrioPositiveAndNegative (Normal)
- RFC6121Section8_5_2_1_3_IqIntegrationTest.testUnsupportedSetMultipleResourcesPrioZero (Normal)
- RFC6121Section8_5_2_1_3_IqIntegrationTest.testUnsupportedSetMultipleResourcesPrioZeroAndNegative (Normal)
- RFC6121Section8_5_2_1_3_IqIntegrationTest.testUnsupportedSetOneResourcePrioNegative (Normal)
- RFC6121Section8_5_2_1_3_IqIntegrationTest.testUnsupportedSetOneResourcePrioPositive (Normal)
- RFC6121Section8_5_2_1_3_IqIntegrationTest.testUnsupportedSetOneResourcePrioZero (Normal)
- RFC6121Section8_5_2_2_1_MessageIntegrationTest.testError (Normal)
- RFC6121Section8_5_2_2_1_MessageIntegrationTest.testGroupchat (Normal)
- RFC6121Section8_5_2_2_1_MessageIntegrationTest.testHeadline (Normal)
- RFC6121Section8_5_2_2_3_IqIntegrationTest.testSupportedGet (Normal)
- RFC6121Section8_5_2_2_3_IqIntegrationTest.testSupportedSet (Normal)
- RFC6121Section8_5_2_2_3_IqIntegrationTest.testUnsupportedGet (Normal)
- RFC6121Section8_5_2_2_3_IqIntegrationTest.testUnsupportedSet (Normal)
- RFC6121Section8_5_3_1_IntegrationTest.testIqErrorSupported (Normal)
- RFC6121Section8_5_3_1_IntegrationTest.testIqErrorUnsupported (Normal)
- RFC6121Section8_5_3_1_IntegrationTest.testIqResultSupported (Normal)
- RFC6121Section8_5_3_1_IntegrationTest.testIqResultUnsupported (Normal)
- RFC6121Section8_5_3_1_IntegrationTest.testMessageChat (Normal)
- RFC6121Section8_5_3_1_IntegrationTest.testMessageError (Normal)
- RFC6121Section8_5_3_1_IntegrationTest.testMessageGroupchat (Normal)
- RFC6121Section8_5_3_1_IntegrationTest.testMessageHeadline (Normal)
- RFC6121Section8_5_3_1_IntegrationTest.testMessageNormal (Normal)
- RFC6121Section8_5_3_1_IntegrationTest.testPresenceAvailable (Normal)
- RFC6121Section8_5_3_1_IntegrationTest.testPresenceUnavailable (Normal)
- RFC6121Section8_5_3_2_1_MessageIntegrationTest.testChatMultipleResourcesPrioDifferentNonNegativeAndNegative (Normal)
- RFC6121Section8_5_3_2_1_MessageIntegrationTest.testChatMultipleResourcesPrioZeroAndNegative (Normal)
- RFC6121Section8_5_3_2_1_MessageIntegrationTest.testChatNoResource (Normal)
- RFC6121Section8_5_3_2_1_MessageIntegrationTest.testChatOneResourcePrioPositive (Normal)
- RFC6121Section8_5_3_2_1_MessageIntegrationTest.testChatOneResourcePrioZero (Normal)
- RFC6121Section8_5_3_2_1_MessageIntegrationTest.testChatlineMultipleResourcesPrioPositiveAndNegative (Normal)
- RFC6121Section8_5_3_2_1_MessageIntegrationTest.testErrorMultipleResourcesPrioDifferentNonNegative (Normal)
- RFC6121Section8_5_3_2_1_MessageIntegrationTest.testErrorMultipleResourcesPrioDifferentNonNegativeAndNegative (Normal)
- RFC6121Section8_5_3_2_1_MessageIntegrationTest.testErrorMultipleResourcesPrioDifferentPositive (Normal)
- RFC6121Section8_5_3_2_1_MessageIntegrationTest.testErrorMultipleResourcesPrioNegative (Normal)
- RFC6121Section8_5_3_2_1_MessageIntegrationTest.testErrorMultipleResourcesPrioPositive (Normal)
- RFC6121Section8_5_3_2_1_MessageIntegrationTest.testErrorMultipleResourcesPrioPositiveAndNegative (Normal)
- RFC6121Section8_5_3_2_1_MessageIntegrationTest.testErrorMultipleResourcesPrioZero (Normal)
- RFC6121Section8_5_3_2_1_MessageIntegrationTest.testErrorMultipleResourcesPrioZeroAndNegative (Normal)
- RFC6121Section8_5_3_2_1_MessageIntegrationTest.testErrorNoResource (Normal)
- RFC6121Section8_5_3_2_1_MessageIntegrationTest.testErrorOneResourcePrioNegative (Normal)
- RFC6121Section8_5_3_2_1_MessageIntegrationTest.testErrorOneResourcePrioPositive (Normal)
- RFC6121Section8_5_3_2_1_MessageIntegrationTest.testErrorOneResourcePrioZero (Normal)
- RFC6121Section8_5_3_2_1_MessageIntegrationTest.testGroupchatMultipleResourcesPrioDifferentNonNegative (Normal)
- RFC6121Section8_5_3_2_1_MessageIntegrationTest.testGroupchatMultipleResourcesPrioDifferentNonNegativeAndNegative (Normal)
- RFC6121Section8_5_3_2_1_MessageIntegrationTest.testGroupchatMultipleResourcesPrioDifferentPositive (Normal)
- RFC6121Section8_5_3_2_1_MessageIntegrationTest.testGroupchatMultipleResourcesPrioNegative (Normal)
- RFC6121Section8_5_3_2_1_MessageIntegrationTest.testGroupchatMultipleResourcesPrioPositive (Normal)
- RFC6121Section8_5_3_2_1_MessageIntegrationTest.testGroupchatMultipleResourcesPrioPositiveAndNegative (Normal)
- RFC6121Section8_5_3_2_1_MessageIntegrationTest.testGroupchatMultipleResourcesPrioZero (Normal)
- RFC6121Section8_5_3_2_1_MessageIntegrationTest.testGroupchatMultipleResourcesPrioZeroAndNegative (Normal)
- RFC6121Section8_5_3_2_1_MessageIntegrationTest.testGroupchatNoResource (Normal)
- RFC6121Section8_5_3_2_1_MessageIntegrationTest.testGroupchatOneResourcePrioNegative (Normal)
- RFC6121Section8_5_3_2_1_MessageIntegrationTest.testGroupchatOneResourcePrioPositive (Normal)
- RFC6121Section8_5_3_2_1_MessageIntegrationTest.testGroupchatOneResourcePrioZero (Normal)
- RFC6121Section8_5_3_2_1_MessageIntegrationTest.testHeadlineMultipleResourcesPrioDifferentNonNegative (Normal)
- RFC6121Section8_5_3_2_1_MessageIntegrationTest.testHeadlineMultipleResourcesPrioDifferentNonNegativeAndNegative (Normal)
- RFC6121Section8_5_3_2_1_MessageIntegrationTest.testHeadlineMultipleResourcesPrioDifferentPositive (Normal)
- RFC6121Section8_5_3_2_1_MessageIntegrationTest.testHeadlineMultipleResourcesPrioNegative (Normal)
- RFC6121Section8_5_3_2_1_MessageIntegrationTest.testHeadlineMultipleResourcesPrioPositive (Normal)
- RFC6121Section8_5_3_2_1_MessageIntegrationTest.testHeadlineMultipleResourcesPrioPositiveAndNegative (Normal)
- RFC6121Section8_5_3_2_1_MessageIntegrationTest.testHeadlineMultipleResourcesPrioZero (Normal)
- RFC6121Section8_5_3_2_1_MessageIntegrationTest.testHeadlineMultipleResourcesPrioZeroAndNegative (Normal)
- RFC6121Section8_5_3_2_1_MessageIntegrationTest.testHeadlineNoResource (Normal)
- RFC6121Section8_5_3_2_1_MessageIntegrationTest.testHeadlineOneResourcePrioNegative (Normal)
- RFC6121Section8_5_3_2_1_MessageIntegrationTest.testHeadlineOneResourcePrioPositive (Normal)
- RFC6121Section8_5_3_2_1_MessageIntegrationTest.testHeadlineOneResourcePrioZero (Normal)
- RFC6121Section8_5_3_2_1_MessageIntegrationTest.testNormalMultipleResourcesPrioNegative (Normal)
- RFC6121Section8_5_3_2_1_MessageIntegrationTest.testNormalNoResource (Normal)
- RFC6121Section8_5_3_2_1_MessageIntegrationTest.testNormalOneResourcePrioNegative (Normal)
- RFC6121Section8_5_3_2_2_PresenceIntegrationTest.testAvailableMultipleResourcesPrioDifferentNonNegative (Normal)
- RFC6121Section8_5_3_2_2_PresenceIntegrationTest.testAvailableMultipleResourcesPrioDifferentNonNegativeAndNegative (Normal)
- RFC6121Section8_5_3_2_2_PresenceIntegrationTest.testAvailableMultipleResourcesPrioDifferentPositive (Normal)
- RFC6121Section8_5_3_2_2_PresenceIntegrationTest.testAvailableMultipleResourcesPrioNegative (Normal)
- RFC6121Section8_5_3_2_2_PresenceIntegrationTest.testAvailableMultipleResourcesPrioPositive (Normal)
- RFC6121Section8_5_3_2_2_PresenceIntegrationTest.testAvailableMultipleResourcesPrioPositiveAndNegative (Normal)
- RFC6121Section8_5_3_2_2_PresenceIntegrationTest.testAvailableMultipleResourcesPrioZero (Normal)
- RFC6121Section8_5_3_2_2_PresenceIntegrationTest.testAvailableMultipleResourcesPrioZeroAndNegative (Normal)
- RFC6121Section8_5_3_2_2_PresenceIntegrationTest.testAvailableNoResource (Normal)
- RFC6121Section8_5_3_2_2_PresenceIntegrationTest.testAvailableOneResourcePrioNegative (Normal)
- RFC6121Section8_5_3_2_2_PresenceIntegrationTest.testAvailableOneResourcePrioPositive (Normal)
- RFC6121Section8_5_3_2_2_PresenceIntegrationTest.testAvailableOneResourcePrioZero (Normal)
- RFC6121Section8_5_3_2_2_PresenceIntegrationTest.testSubscribedMultipleResourcesPrioDifferentNonNegative (Normal)
- RFC6121Section8_5_3_2_2_PresenceIntegrationTest.testSubscribedMultipleResourcesPrioDifferentNonNegativeAndNegative (Normal)
- RFC6121Section8_5_3_2_2_PresenceIntegrationTest.testSubscribedMultipleResourcesPrioDifferentPositive (Normal)
- RFC6121Section8_5_3_2_2_PresenceIntegrationTest.testSubscribedMultipleResourcesPrioNegative (Normal)
- RFC6121Section8_5_3_2_2_PresenceIntegrationTest.testSubscribedMultipleResourcesPrioPositive (Normal)
- RFC6121Section8_5_3_2_2_PresenceIntegrationTest.testSubscribedMultipleResourcesPrioPositiveAndNegative (Normal)
- RFC6121Section8_5_3_2_2_PresenceIntegrationTest.testSubscribedMultipleResourcesPrioZero (Normal)
- RFC6121Section8_5_3_2_2_PresenceIntegrationTest.testSubscribedMultipleResourcesPrioZeroAndNegative (Normal)
- RFC6121Section8_5_3_2_2_PresenceIntegrationTest.testSubscribedNoResource (Normal)
- RFC6121Section8_5_3_2_2_PresenceIntegrationTest.testSubscribedOneResourcePrioNegative (Normal)
- RFC6121Section8_5_3_2_2_PresenceIntegrationTest.testSubscribedOneResourcePrioPositive (Normal)
- RFC6121Section8_5_3_2_2_PresenceIntegrationTest.testSubscribedOneResourcePrioZero (Normal)
- RFC6121Section8_5_3_2_2_PresenceIntegrationTest.testUnavailableMultipleResourcesPrioDifferentNonNegative (Normal)
- RFC6121Section8_5_3_2_2_PresenceIntegrationTest.testUnavailableMultipleResourcesPrioDifferentNonNegativeAndNegative (Normal)
- RFC6121Section8_5_3_2_2_PresenceIntegrationTest.testUnavailableMultipleResourcesPrioDifferentPositive (Normal)
- RFC6121Section8_5_3_2_2_PresenceIntegrationTest.testUnavailableMultipleResourcesPrioNegative (Normal)
- RFC6121Section8_5_3_2_2_PresenceIntegrationTest.testUnavailableMultipleResourcesPrioPositive (Normal)
- RFC6121Section8_5_3_2_2_PresenceIntegrationTest.testUnavailableMultipleResourcesPrioPositiveAndNegative (Normal)
- RFC6121Section8_5_3_2_2_PresenceIntegrationTest.testUnavailableMultipleResourcesPrioZero (Normal)
- RFC6121Section8_5_3_2_2_PresenceIntegrationTest.testUnavailableMultipleResourcesPrioZeroAndNegative (Normal)
- RFC6121Section8_5_3_2_2_PresenceIntegrationTest.testUnavailableNoResource (Normal)
- RFC6121Section8_5_3_2_2_PresenceIntegrationTest.testUnavailableOneResourcePrioNegative (Normal)
- RFC6121Section8_5_3_2_2_PresenceIntegrationTest.testUnavailableOneResourcePrioPositive (Normal)
- RFC6121Section8_5_3_2_2_PresenceIntegrationTest.testUnavailableOneResourcePrioZero (Normal)
- RFC6121Section8_5_3_2_2_PresenceIntegrationTest.testUnsubscribeMultipleResourcesPrioDifferentNonNegative (Normal)
- RFC6121Section8_5_3_2_2_PresenceIntegrationTest.testUnsubscribeMultipleResourcesPrioDifferentNonNegativeAndNegative (Normal)
- RFC6121Section8_5_3_2_2_PresenceIntegrationTest.testUnsubscribeMultipleResourcesPrioDifferentPositive (Normal)
- RFC6121Section8_5_3_2_2_PresenceIntegrationTest.testUnsubscribeMultipleResourcesPrioNegative (Normal)
- RFC6121Section8_5_3_2_2_PresenceIntegrationTest.testUnsubscribeMultipleResourcesPrioPositive (Normal)
- RFC6121Section8_5_3_2_2_PresenceIntegrationTest.testUnsubscribeMultipleResourcesPrioPositiveAndNegative (Normal)
- RFC6121Section8_5_3_2_2_PresenceIntegrationTest.testUnsubscribeMultipleResourcesPrioZero (Normal)
- RFC6121Section8_5_3_2_2_PresenceIntegrationTest.testUnsubscribeMultipleResourcesPrioZeroAndNegative (Normal)
- RFC6121Section8_5_3_2_2_PresenceIntegrationTest.testUnsubscribeNoResource (Normal)
- RFC6121Section8_5_3_2_2_PresenceIntegrationTest.testUnsubscribeOneResourcePrioNegative (Normal)
- RFC6121Section8_5_3_2_2_PresenceIntegrationTest.testUnsubscribeOneResourcePrioPositive (Normal)
- RFC6121Section8_5_3_2_2_PresenceIntegrationTest.testUnsubscribeOneResourcePrioZero (Normal)
- RFC6121Section8_5_3_2_2_PresenceIntegrationTest.testUnsubscribedMultipleResourcesPrioDifferentNonNegative (Normal)
- RFC6121Section8_5_3_2_2_PresenceIntegrationTest.testUnsubscribedMultipleResourcesPrioDifferentNonNegativeAndNegative (Normal)
- RFC6121Section8_5_3_2_2_PresenceIntegrationTest.testUnsubscribedMultipleResourcesPrioDifferentPositive (Normal)
- RFC6121Section8_5_3_2_2_PresenceIntegrationTest.testUnsubscribedMultipleResourcesPrioNegative (Normal)
- RFC6121Section8_5_3_2_2_PresenceIntegrationTest.testUnsubscribedMultipleResourcesPrioPositive (Normal)
- RFC6121Section8_5_3_2_2_PresenceIntegrationTest.testUnsubscribedMultipleResourcesPrioPositiveAndNegative (Normal)
- RFC6121Section8_5_3_2_2_PresenceIntegrationTest.testUnsubscribedMultipleResourcesPrioZero (Normal)
- RFC6121Section8_5_3_2_2_PresenceIntegrationTest.testUnsubscribedMultipleResourcesPrioZeroAndNegative (Normal)
- RFC6121Section8_5_3_2_2_PresenceIntegrationTest.testUnsubscribedNoResource (Normal)
- RFC6121Section8_5_3_2_2_PresenceIntegrationTest.testUnsubscribedOneResourcePrioNegative (Normal)
- RFC6121Section8_5_3_2_2_PresenceIntegrationTest.testUnsubscribedOneResourcePrioPositive (Normal)
- RFC6121Section8_5_3_2_2_PresenceIntegrationTest.testUnsubscribedOneResourcePrioZero (Normal)
- RFC6121Section8_5_3_2_3_IqIntegrationTest.testSupportedGetMultipleResourcesPrioDifferentNonNegative (Normal)
- RFC6121Section8_5_3_2_3_IqIntegrationTest.testSupportedGetMultipleResourcesPrioDifferentNonNegativeAndNegative (Normal)
- RFC6121Section8_5_3_2_3_IqIntegrationTest.testSupportedGetMultipleResourcesPrioDifferentPositive (Normal)
- RFC6121Section8_5_3_2_3_IqIntegrationTest.testSupportedGetMultipleResourcesPrioDifferentPositiveAndNegative (Normal)
- RFC6121Section8_5_3_2_3_IqIntegrationTest.testSupportedGetMultipleResourcesPrioNegative (Normal)
- RFC6121Section8_5_3_2_3_IqIntegrationTest.testSupportedGetMultipleResourcesPrioPositive (Normal)
- RFC6121Section8_5_3_2_3_IqIntegrationTest.testSupportedGetMultipleResourcesPrioPositiveAndNegative (Normal)
- RFC6121Section8_5_3_2_3_IqIntegrationTest.testSupportedGetMultipleResourcesPrioZero (Normal)
- RFC6121Section8_5_3_2_3_IqIntegrationTest.testSupportedGetMultipleResourcesPrioZeroAndNegative (Normal)
- RFC6121Section8_5_3_2_3_IqIntegrationTest.testSupportedGetOneResourcePrioNegative (Normal)
- RFC6121Section8_5_3_2_3_IqIntegrationTest.testSupportedGetOneResourcePrioPositive (Normal)
- RFC6121Section8_5_3_2_3_IqIntegrationTest.testSupportedGetOneResourcePrioZero (Normal)
- RFC6121Section8_5_3_2_3_IqIntegrationTest.testSupportedSetMultipleResourcesPrioDifferentNonNegative (Normal)
- RFC6121Section8_5_3_2_3_IqIntegrationTest.testSupportedSetMultipleResourcesPrioDifferentNonNegativeAndNegative (Normal)
- RFC6121Section8_5_3_2_3_IqIntegrationTest.testSupportedSetMultipleResourcesPrioDifferentPositive (Normal)
- RFC6121Section8_5_3_2_3_IqIntegrationTest.testSupportedSetMultipleResourcesPrioDifferentPositiveAndNegative (Normal)
- RFC6121Section8_5_3_2_3_IqIntegrationTest.testSupportedSetMultipleResourcesPrioNegative (Normal)
- RFC6121Section8_5_3_2_3_IqIntegrationTest.testSupportedSetMultipleResourcesPrioPositive (Normal)
- RFC6121Section8_5_3_2_3_IqIntegrationTest.testSupportedSetMultipleResourcesPrioPositiveAndNegative (Normal)
- RFC6121Section8_5_3_2_3_IqIntegrationTest.testSupportedSetMultipleResourcesPrioZero (Normal)
- RFC6121Section8_5_3_2_3_IqIntegrationTest.testSupportedSetMultipleResourcesPrioZeroAndNegative (Normal)
- RFC6121Section8_5_3_2_3_IqIntegrationTest.testSupportedSetOneResourcePrioNegative (Normal)
- RFC6121Section8_5_3_2_3_IqIntegrationTest.testSupportedSetOneResourcePrioPositive (Normal)
- RFC6121Section8_5_3_2_3_IqIntegrationTest.testSupportedSetOneResourcePrioZero (Normal)
- RFC6121Section8_5_3_2_3_IqIntegrationTest.testUnsupportedGetMultipleResourcesPrioDifferentNonNegative (Normal)
- RFC6121Section8_5_3_2_3_IqIntegrationTest.testUnsupportedGetMultipleResourcesPrioDifferentNonNegativeAndNegative (Normal)
- RFC6121Section8_5_3_2_3_IqIntegrationTest.testUnsupportedGetMultipleResourcesPrioDifferentPositive (Normal)
- RFC6121Section8_5_3_2_3_IqIntegrationTest.testUnsupportedGetMultipleResourcesPrioDifferentPositiveAndNegative (Normal)
- RFC6121Section8_5_3_2_3_IqIntegrationTest.testUnsupportedGetMultipleResourcesPrioNegative (Normal)
- RFC6121Section8_5_3_2_3_IqIntegrationTest.testUnsupportedGetMultipleResourcesPrioPositive (Normal)
- RFC6121Section8_5_3_2_3_IqIntegrationTest.testUnsupportedGetMultipleResourcesPrioPositiveAndNegative (Normal)
- RFC6121Section8_5_3_2_3_IqIntegrationTest.testUnsupportedGetMultipleResourcesPrioZero (Normal)
- RFC6121Section8_5_3_2_3_IqIntegrationTest.testUnsupportedGetMultipleResourcesPrioZeroAndNegative (Normal)
- RFC6121Section8_5_3_2_3_IqIntegrationTest.testUnsupportedGetOneResourcePrioNegative (Normal)
- RFC6121Section8_5_3_2_3_IqIntegrationTest.testUnsupportedGetOneResourcePrioPositive (Normal)
- RFC6121Section8_5_3_2_3_IqIntegrationTest.testUnsupportedGetOneResourcePrioZero (Normal)
- RFC6121Section8_5_3_2_3_IqIntegrationTest.testUnsupportedSetMultipleResourcesPrioDifferentNonNegative (Normal)
- RFC6121Section8_5_3_2_3_IqIntegrationTest.testUnsupportedSetMultipleResourcesPrioDifferentNonNegativeAndNegative (Normal)
- RFC6121Section8_5_3_2_3_IqIntegrationTest.testUnsupportedSetMultipleResourcesPrioDifferentPositive (Normal)
- RFC6121Section8_5_3_2_3_IqIntegrationTest.testUnsupportedSetMultipleResourcesPrioDifferentPositiveAndNegative (Normal)
- RFC6121Section8_5_3_2_3_IqIntegrationTest.testUnsupportedSetMultipleResourcesPrioNegative (Normal)
- RFC6121Section8_5_3_2_3_IqIntegrationTest.testUnsupportedSetMultipleResourcesPrioPositive (Normal)
- RFC6121Section8_5_3_2_3_IqIntegrationTest.testUnsupportedSetMultipleResourcesPrioPositiveAndNegative (Normal)
- RFC6121Section8_5_3_2_3_IqIntegrationTest.testUnsupportedSetMultipleResourcesPrioZero (Normal)
- RFC6121Section8_5_3_2_3_IqIntegrationTest.testUnsupportedSetMultipleResourcesPrioZeroAndNegative (Normal)
- RFC6121Section8_5_3_2_3_IqIntegrationTest.testUnsupportedSetOneResourcePrioNegative (Normal)
- RFC6121Section8_5_3_2_3_IqIntegrationTest.testUnsupportedSetOneResourcePrioPositive (Normal)
- RFC6121Section8_5_3_2_3_IqIntegrationTest.testUnsupportedSetOneResourcePrioZero (Normal)
- RosterIntegrationTest.subscribeRequestListenerTest (Normal)
- RosterIntegrationTest.testCurrentPresenceSentAfterSubscriptionApproval (Normal)
- RosterIntegrationTest.testPresenceApprovalStampedAndDelivered (Normal)
- RosterIntegrationTest.testPresenceApprovalYieldsRosterPush (Normal)
- RosterIntegrationTest.testPresenceApprovalYieldsRosterPush2 (Normal)
- RosterIntegrationTest.testPresenceDeliveredToRecipient (Normal)
- RosterIntegrationTest.testRosterPushAfterSubscriptionRequest (Normal)
- ServiceDiscoveryIntegrationTest.testDiscoInfoResponseContainsDiscoInfoFeature (Normal)
- ServiceDiscoveryIntegrationTest.testDiscoInfoResponseContainsFeature (Normal)
- ServiceDiscoveryIntegrationTest.testDiscoInfoResponseContainsIdentity (Normal)
- ServiceDiscoveryIntegrationTest.testDiscoInfoResponseNoDifferentNameForCatTypeAndLang (Normal)
- ServiceDiscoveryIntegrationTest.testDiscoItemsHaveConsistentHierarchy (Normal)
- ServiceDiscoveryIntegrationTest.testDiscoItemsHaveJidNodeHierarchy (Normal)
- ServiceDiscoveryIntegrationTest.testDiscoItemsResponse (Normal)
- ServiceDiscoveryIntegrationTest.testFeaturesPossessVar (Normal)
- ServiceDiscoveryIntegrationTest.testIdentitiesPossessCategory (Normal)
- ServiceDiscoveryIntegrationTest.testIdentitiesPossessType (Normal)
- ServiceDiscoveryIntegrationTest.testQueryInfoNonExistingBareJidClientEntityWithNode (Normal)
- ServiceDiscoveryIntegrationTest.testQueryInfoNonExistingBareJidClientEntityWithoutNode (Normal)
- ServiceDiscoveryIntegrationTest.testQueryInfoWithoutPresenceSubscriptionBareJidWithNode (Normal)
- ServiceDiscoveryIntegrationTest.testQueryInfoWithoutPresenceSubscriptionBareJidWithoutNode (Normal)
- ServiceDiscoveryLowLevelIntegrationTest.testServerInfoResponseForRequestToBareJid (LowLevel, tcp)
- ServiceDiscoveryLowLevelIntegrationTest.testServerItemsResponseForRequestToBareJid (LowLevel, tcp)
- SimpleXmppConnectionIntegrationTest.createConnectionTest (LowLevel, tcp)
- StreamManagementLowLevelIntegrationTest.testEnable (SpecificLowLevel)
- StreamManagementLowLevelIntegrationTest.testEnableBeforeLogin (SpecificLowLevel)
- StreamManagementLowLevelIntegrationTest.testEnableWithResumption (SpecificLowLevel)
- StreamManagementLowLevelIntegrationTest.testEnableWithResumptionAndMaxResumptionTime (SpecificLowLevel)
- StreamManagementLowLevelIntegrationTest.testEnabledWithResumptionHasId (SpecificLowLevel)
- StreamManagementLowLevelIntegrationTest.testRejectInvalidResume (SpecificLowLevel)
- StreamManagementLowLevelIntegrationTest.testRequestsAreAcknowledged (SpecificLowLevel)
- StreamManagementLowLevelIntegrationTest.testResumeResponse (SpecificLowLevel)
- StreamManagementLowLevelIntegrationTest.testStreamManagementIdUniqueInSimultaneousSessions (SpecificLowLevel)
- StreamManagementLowLevelIntegrationTest.testStreamManagementIdUniqueInSubsequentSessions (SpecificLowLevel)
- StreamManagementTest.testStreamManagement (SpecificLowLevel)
- SubscriptionIntegrationTest.testSubscriptionRequest (Normal)
- SubscriptionIntegrationTest.testSubscriptionRequestWithExtension (Normal)
- VCardTempIntegrationTest.testAllFieldsVCardUpdate (Normal)
- VCardTempIntegrationTest.testPublishVCard (Normal)
- VCardTempIntegrationTest.testRequestAnsweredByServerWhenRecipientHasNoVCard (Normal)
- VCardTempIntegrationTest.testRequestAnsweredByServerWhenRecipientHasVCard (Normal)
- VCardTempIntegrationTest.testRequestOwnExistingVCard (Normal)
- VCardTempIntegrationTest.testUpdateOtherUsersVCard (Normal)
- VCardTempIntegrationTest.testUpdateVCard (Normal)
- VersionServerIntegrationTest.testResultContainsName (Normal)
- VersionServerIntegrationTest.testResultContainsVersion (Normal)
- WaitForClosingStreamElementTest.waitForClosingStreamElementTest (LowLevel, tcp)
- XmppConnectionIntegrationTest.allToAllMessageSendTest (LowLevel, tcp)
