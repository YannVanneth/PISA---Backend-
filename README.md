# PISA Backend API (Laravel for Go)

Official **Laravel for Go** (`go.laravel.com`) backend API for the [PISA Flutter Recipe App](https://github.com/YannVanneth/PISA---Flutter-).

## Stack

- **Framework**: [Laravel for Go](https://github.com/laravel/go) (`go.laravel.com v0.5.0`, Go `1.27+`)
- **Database**: PostgreSQL (production) & SQLite (zero-config local/testing)
- **Authentication**: Stateless SHA-256 Bearer token request guard (`auth.Via(apitokens.User)`) + bcrypt password hashing (`go.laravel.com/hash`)

## API Endpoints

### Authentication & Profile
| Method | Endpoint | Auth | Description |
| --- | --- | --- | --- |
| `POST` | `/api/auth/register` | Public | Register a new user and issue an OTP + bearer token |
| `POST` | `/api/auth/login` | Public | Sign in with email & password |
| `GET` | `/api/auth/RegisterVerifyOTP` | Public | Send/resend registration OTP |
| `GET` | `/api/auth/forgotPassword` | Public | Send password-reset OTP |
| `GET/POST` | `/api/auth/verifyOTP` | Public | Verify OTP code |
| `POST` | `/api/auth/cancelRegistration` | Public | Cancel unverified registration |
| `POST` | `/api/auth/google/callback` | Public | Google OAuth sign-in callback |
| `POST` | `/api/auth/facebook/callback` | Public | Facebook OAuth sign-in callback |
| `GET` | `/api/v1/user-profile/show/{id}` | Bearer | Get user profile |
| `POST` | `/api/v1/user-profile/update/{id}` | Bearer | Update profile & password |

### Recipes, Search, Comments, Ratings, Favorites & Notifications
| Method | Endpoint | Auth | Description |
| --- | --- | --- | --- |
| `GET` | `/api/v1/recipes` | Public | Paginated recipes (`page`, `per_page`, `category_id`, `sort_rating`) |
| `GET` | `/api/v1/recipeCategories` | Public | List recipe categories |
| `GET` | `/api/v1/ingredients` | Public | List ingredients |
| `GET` | `/api/v1/search` | Public | Search recipes by keyword/ingredients |
| `GET` | `/api/v1/search/recipes` | Public | Search by recipe title (`recipeName`) |
| `GET` | `/api/v1/search/categories` | Public | Search by category (`category`) |
| `GET` | `/api/v1/search/ingredients` | Public | Search by multiple ingredients |
| `GET` | `/api/v1/comment/index` | Optional | List comments for `recipe_id` |
| `POST` | `/api/v1/comment/handleComment` | Bearer | Post a comment or reply |
| `POST` | `/api/v1/comment/reaction` | Bearer | Toggle comment like |
| `POST` | `/api/v1/set-rating/ratings` | Bearer | Submit recipe rating (1–5) |
| `GET` | `/api/v1/set-rating/show-rating` | Bearer | List user ratings for recipe |
| `GET` | `/api/v1/set-rating/show-by-recipe/` | Public | Average recipe rating |
| `GET` | `/api/v1/favorite/profile` | Bearer | User's saved favorite recipes |
| `POST` | `/api/v1/favorite/add` | Bearer | Add recipe to favorites |
| `DELETE` | `/api/v1/favorite/remove` | Bearer | Remove recipe from favorites |
| `GET` | `/api/v1/notifications` | Bearer | List user notifications |

## Getting Started

```bash
# 1. Start PostgreSQL (or use sqlite:storage/database.sqlite in .env)
docker compose up -d

# 2. Configure environment
cp .env.example .env

# 3. Run migrations & seed sample Khmer recipes
go run . migrate
go run . db:seed

# 4. Run the development server
go run . serve

# 5. Run feature tests (uses in-memory SQLite automatically)
go test ./...
```
