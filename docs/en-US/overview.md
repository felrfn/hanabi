# Overview

Hanabi is a self-hosted tool for planning and tracking manual social media publishing across many accounts and platforms. It is designed for operators who publish manually, not for automated platform integrations (at least for now :) ).

The project is in early development. This page describes the planned MVP.

## Goals

- Manage content once and distribute it to several accounts and platforms.
- Track per-account plans, queues, optional dates, comments, links, moderation cases, and publication history.
- Keep credentials encrypted and keep user data on local storage.
- Run from a single Docker container, with a single native binary planned for later.

## Core concepts

| Concept | Purpose |
| --- | --- |
| Content | Source material: caption, notes, and ordered media. |
| ContentVariant | Reusable version of Content for one platform. |
| Distribution | Publishing plan for one ContentVariant on one SocialAccount. Holds queue position, optional planned date, overrides, comments, and publication state. |
| SocialAccount | One account on one platform. Queues and account status belong here. |
| AccountGroup | A reusable selection of accounts across platforms. Groups help pick target accounts and do not remain linked to Distribution rows. |
| Comment | Required comments for a Distribution, ordered manually. |
| Link | Workspace asset used in comments. Usage status belongs to the comment, not the link. |
| ModerationCase | Record of takedown, restricted reach, or another moderation problem. |
| PublicationRecord | Snapshot of a confirmed manual publication. |

## Main workflow

1. Create Content with a caption and ordered media.
2. Add target accounts directly or through AccountGroup. Hanabi creates missing platform variants and one queued Distribution per account.
3. Adjust account queue order and optional planned dates. Each account may have its own upload interval.
4. Publish manually, then record the result and publication URL.
5. Complete required comments and link usage.
6. Record moderation cases and create replacement publications when needed.

Queues are intentionally neutral. A planned date that has passed does not mark work as late or failed.

## Interface

- The interface follows the system light or dark theme by default. A manual toggle and a system option are available.
- Dates and numbers follow the active language. Timestamps are stored in UTC and displayed in the browser time zone or a custom time zone selected in Settings.
- Regular lists show active records only. Archived records are kept on a dedicated Archive page and can be restored from there.
- Content targets move through Plan, Cart, and Posted stages. Content can also define universal comments that are copied to each target account and overridden locally when needed.
- Desktop is the primary layout, with mobile navigation and task views kept usable.

## MVP boundaries

- The first core release covers the publishing loop: setup, login, accounts and groups, content and media, target accounts, queues, manual publishing, comments and links, and history.
- Moderation cases, account status handling, and replacement distributions or comments are available after the core loop.
- UI database import, media root moves, and remaining operations follow.
- Extensions are planned after the core workflow is stable.
- Publishing is manual. Platform API adapters and a local agent are not part of the MVP.
- The workspace is single-tenant with one admin account.
- Multi-user roles, analytics, unified inbox, AI content generation, and cloud sync are out of scope.
