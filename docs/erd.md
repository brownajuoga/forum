# Entity Relationship Diagram

## Tables

### users
| Column | Type | Constraints |
|--------|------|-------------|
| id | TEXT (UUID) | PRIMARY KEY |
| email | TEXT | NOT NULL, UNIQUE |
| username | TEXT | NOT NULL, UNIQUE |
| role | TEXT | NOT NULL DEFAULT 'user' |
| password_hash | TEXT | NOT NULL |
| created_at | DATETIME | NOT NULL DEFAULT CURRENT_TIMESTAMP |

### sessions
| Column | Type | Constraints |
|--------|------|-------------|
| id | TEXT (UUID) | PRIMARY KEY |
| user_id | TEXT (UUID) | NOT NULL, FK → users.id |
| expires_at | DATETIME | NOT NULL |
| created_at | DATETIME | NOT NULL DEFAULT CURRENT_TIMESTAMP |

### categories
| Column | Type | Constraints |
|--------|------|-------------|
| id | TEXT (UUID) | PRIMARY KEY |
| name | TEXT | NOT NULL, UNIQUE |

### posts
| Column | Type | Constraints |
|--------|------|-------------|
| id | TEXT (UUID) | PRIMARY KEY |
| user_id | TEXT (UUID) | NOT NULL, FK → users.id |
| title | TEXT | NOT NULL |
| content | TEXT | NOT NULL |
| created_at | DATETIME | NOT NULL DEFAULT CURRENT_TIMESTAMP |

> `author_name` is not a stored column — populated at query time via `JOIN users ON users.id = posts.user_id`

### post_categories
| Column | Type | Constraints |
|--------|------|-------------|
| post_id | TEXT (UUID) | NOT NULL, FK → posts.id |
| category_id | TEXT (UUID) | NOT NULL, FK → categories.id |
| | | PRIMARY KEY (post_id, category_id) |

### comments
| Column | Type | Constraints |
|--------|------|-------------|
| id | TEXT (UUID) | PRIMARY KEY |
| post_id | TEXT (UUID) | NOT NULL, FK → posts.id |
| user_id | TEXT (UUID) | NOT NULL, FK → users.id |
| parent_id | TEXT (UUID) | NULLABLE, FK → comments.id |
| depth | INTEGER | NOT NULL DEFAULT 0 |
| content | TEXT | NOT NULL |
| created_at | DATETIME | NOT NULL DEFAULT CURRENT_TIMESTAMP |

> `author_name` is not a stored column — populated at query time via `JOIN users ON users.id = comments.user_id`

### post_reactions
| Column | Type | Constraints |
|--------|------|-------------|
| user_id | TEXT (UUID) | NOT NULL, FK → users.id |
| post_id | TEXT (UUID) | NOT NULL, FK → posts.id |
| reaction_type | TEXT | NOT NULL CHECK ('like', 'dislike') |
| | | PRIMARY KEY (user_id, post_id) |

### comment_reactions
| Column | Type | Constraints |
|--------|------|-------------|
| user_id | TEXT (UUID) | NOT NULL, FK → users.id |
| comment_id | TEXT (UUID) | NOT NULL, FK → comments.id |
| reaction_type | TEXT | NOT NULL CHECK ('like', 'dislike') |
| | | PRIMARY KEY (user_id, comment_id) |

---

## Relationships

```
users ──────────────< sessions         (one user → many sessions)
users ──────────────< posts            (one user → many posts)
users ──────────────< comments         (one user → many comments)
users ──────────────< post_reactions   (one user → many post reactions)
users ──────────────< comment_reactions(one user → many comment reactions)

posts ──────────────< post_categories  (one post → many categories via junction)
categories ─────────< post_categories  (one category → many posts via junction)

posts ──────────────< comments         (one post → many comments)
posts ──────────────< post_reactions   (one post → many reactions)

comments ───────────< comments         (one comment → many replies, self-referencing)
comments ───────────< comment_reactions(one comment → many reactions)
```

---

## Notes

- All primary keys are UUIDs stored as TEXT in SQLite.
- `PRAGMA foreign_keys = ON` must be set on every connection to enforce FK constraints.
- `parent_id` on `comments` is NULL for top-level comments and points to another comment for replies.
- `depth` on `comments` starts at 0 for top-level and increments per nesting level. Max depth should be enforced at the service layer.
- `post_reactions` and `comment_reactions` use composite primary keys to enforce one reaction per user per item. An upsert handles toggling between like and dislike.