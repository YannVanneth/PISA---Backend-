# PISA Backend & Admin Dashboard (Laravel for Go)

Official **Laravel for Go** (`go.laravel.com`) backend API and **Inertia v3 + React 19 + TypeScript + Tailwind CSS v4** Admin Dashboard for the [PISA Flutter Recipe App](https://github.com/YannVanneth/PISA---Flutter-).

## Stack

- **Backend**: [Laravel for Go](https://github.com/laravel/go) (`go.laravel.com v0.5.0`, Go `1.27+`)
- **Admin UI**: Inertia v3 (`@inertiajs/react`), React 19, TypeScript, Tailwind CSS v4, Vite Plus
- **Database**: PostgreSQL (production) & SQLite (zero-config local/testing)
- **Authentication**:
  - Mobile API: Stateless SHA-256 Bearer token request guard (`auth.Via(apitokens.User)`) + bcrypt password hashing (`go.laravel.com/hash`)
  - Admin Dashboard: Session-based authentication (`auth.Session[models.User]`)

---

## Admin Dashboard Screenshots

Default seeded admin credentials after `go run . db:seed`:
- **URL**: `http://localhost:8000/login` (redirects to `/admin`)
- **Email**: `chef@pisa.app`
- **Password**: `password`

### 1. Admin Sign In (`/login`)
![Admin Login](docs/screenshots/01-login.png)

### 2. Overview Dashboard (`/admin`)
![Admin Dashboard Overview](docs/screenshots/02-dashboard.png)

### 3. Recipes Catalog (`/admin/recipes`)
![Recipes Catalog](docs/screenshots/03-recipes-index.png)

### 4. Bilingual Recipe Studio (`/admin/recipes/create` & `/admin/recipes/{recipe}/edit`)
![Recipe Editor](docs/screenshots/04-recipe-editor.png)

### 5. Categories Management (`/admin/categories`)
![Categories Management](docs/screenshots/05-categories.png)

### 6. Users Management (`/admin/users`)
![Users Management](docs/screenshots/06-users.png)

### 7. Comments Moderation (`/admin/comments`)
![Comments Moderation](docs/screenshots/07-comments.png)

### 8. Notifications & Broadcasts (`/admin/notifications`)
![Notifications & Broadcasts](docs/screenshots/08-notifications.png)

---

## RESTful API (`/api/v1`)

All v1 responses use consistent JSON envelopes (`{ "data": ..., "meta"?: ..., "message"?: ... }`) and clean snake_case field names.

### Authentication & Profile
| Method | Endpoint | Auth | Description |
| --- | --- | --- | --- |
| `POST` | `/api/v1/auth/register` | Public | Register a new user (JSON or multipart `avatar`), generate OTP, return `{ token, user }` |
| `POST` | `/api/v1/auth/login` | Public | Sign in with email & password, return `{ token, user }` |
| `DELETE` | `/api/v1/auth/logout` | Bearer | Revoke current user's API token (`204 No Content`) |
| `DELETE` | `/api/v1/auth/registration` | Public | Cancel an unverified registration |
| `POST` | `/api/v1/auth/otp/send` | Public | Send or resend OTP (`purpose`: `register` \| `password_reset`) |
| `POST` | `/api/v1/auth/otp/verify` | Public | Verify non-expired OTP, mark user verified, return fresh `{ token, user }` |
| `POST` | `/api/v1/auth/oauth/{provider}` | Public | Social sign-in callback (`google` \| `facebook`) |
| `GET` | `/api/v1/profile` | Bearer | Fetch current authenticated user's profile |
| `PUT\|PATCH` | `/api/v1/profile` | Bearer | Update current user's profile, password, or `avatar` upload |

### Recipes, Categories, Ingredients, Comments, Ratings, Favorites & Notifications
| Method | Endpoint | Auth | Description |
| --- | --- | --- | --- |
| `GET` | `/api/v1/recipes` | Public | Unified paginated list & search (`page`, `per_page`, `category_id`, `category`, `q`, `name`, `ingredients`, `sort=latest\|popular\|rating`) |
| `GET` | `/api/v1/recipes/{recipe}` | Public | Single recipe detail with category, ingredients, steps, and rating summary |
| `GET` | `/api/v1/categories` | Public | List all recipe categories |
| `GET` | `/api/v1/ingredients` | Public | List all ingredients |
| `GET` | `/api/v1/recipes/{recipe}/comments` | Optional | List comments for a recipe (includes `is_liked` when authenticated) |
| `POST` | `/api/v1/recipes/{recipe}/comments` | Bearer | Post a comment or reply on a recipe |
| `PUT` | `/api/v1/comments/{comment}/reaction` | Bearer | Toggle like reaction on a comment (`{ is_liked: bool }`) |
| `GET` | `/api/v1/recipes/{recipe}/rating` | Optional | Get recipe `average_rating`, `rating_count`, and authenticated `user_rating` |
| `PUT` | `/api/v1/recipes/{recipe}/rating` | Bearer | Create or update user's rating (`1`–`5`) for a recipe |
| `GET` | `/api/v1/favorites` | Bearer | List current user's favorite recipes |
| `POST` | `/api/v1/favorites` | Bearer | Add a recipe to favorites (`{ recipe_id }`) |
| `DELETE` | `/api/v1/favorites/{recipe}` | Bearer | Remove a recipe from favorites (`204 No Content`) |
| `GET` | `/api/v1/notifications` | Bearer | List current user's notifications |
| `POST` | `/api/v1/notifications/reads` | Bearer | Mark all current user's notifications as read (`204 No Content`) |
| `PATCH` | `/api/v1/notifications/{notification}` | Bearer | Mark a single notification as read |

---

## Getting Started

```bash
# 1. Start PostgreSQL (or set DATABASE_URL=sqlite:storage/database.sqlite in .env)
docker compose up -d

# 2. Configure environment & generate APP_KEY
cp .env.example .env
go run . key:generate

# 3. Run migrations & seed sample Khmer recipes + admin account
go run . migrate
go run . db:seed

# 4. Install & build Inertia frontend assets
npm ci
npm run build

# 5. Run the server (or `npm run dev` for hot reload)
go run . serve

# 6. Run backend feature tests (uses in-memory SQLite automatically)
go test ./...
```
