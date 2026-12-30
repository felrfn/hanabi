# Moderation and replacements

Moderation in Hanabi is recorded manually. The core application does not detect takedowns or platform restrictions automatically.

## Moderation cases

A moderation case records a problem on a published Distribution, a Comment, a LinkUsage, or an account. Each case has:

- A type: `post_takedown`, `comment_deleted`, `account_banned`, or `account_restricted`.
- A status: `open`, `resolved`, or `dismissed`.
- One reason category and optional notes.
- Detection time and optional evidence URL or note.
- One or more targets with immutable snapshots.

Case status is separate from Distribution, Comment, and LinkUsage status. Recording a takedown keeps the Distribution `published` and leaves the existing PublicationRecord unchanged.

Reason categories start with common defaults and can be added, renamed, archived, or deleted in Settings. Deleting a category that is still used by a moderation case archives it instead.

## Target snapshots

Supported target types are `caption`, `media`, `comment`, `link_usage`, `account`, and `unknown`.

Each target stores a snapshot taken when the case is recorded. Later edits to Content, ContentVariant, Distribution, Comment, or Link do not change the snapshot.

## Account status

Changing a SocialAccount platform status to `restricted` or `banned` requires a reason category and notes. The server creates an account-level moderation case in the same transaction.

- `banned` marks every published Distribution on that account as affected while the case is open.
- `restricted` creates the account case without marking Distributions automatically. Open the case and link one or more published Distributions from the same account when needed.

## Replacement distributions

Open a moderation case and choose **Create replacement**, or use the moderation banner on a published Distribution.

The replacement form reads clean content from the old PublicationRecord snapshot:

- The caption and media items that are not targeted are copied automatically.
- Targeted media items are excluded.
- Comments that are not targeted are copied with status `pending`.
- Targeted LinkUsages are excluded from copied comments.

You can edit the replacement caption and media, choose an active target account, choose an existing variant for that platform, or create a new variant from the clean content. Save the result as a draft or add it to the account queue.

Replacement Distributions point to the original through `replaces_distribution_id`. The original Distribution and PublicationRecord remain available. Publishing a replacement resolves open distribution-level moderation cases for the original.

## Replacement comments

If only a comment or link usage was removed, add a replacement comment on the same Distribution. The new comment points to the old comment through `replaces_comment_id`, starts as `pending`, and can copy clean text, media, and links.

Marking the replacement comment `done` resolves the related moderation case. The original comment remains in history.

## Activity log

Creating cases, changing case status, creating replacements, and changing account platform status all add ActivityLog entries without storing credential secrets.
