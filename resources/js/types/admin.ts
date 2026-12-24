export type UserResource = {
    id: number;
    first_name: string;
    last_name: string;
    email: string;
    phone_number: string | null;
    image_url: string | null;
    is_verified: boolean;
    created_at: string;
    updated_at: string;
};

export type Category = {
    id: number;
    name_en: string;
    name_km: string;
    image_url: string | null;
    recipe_count?: number;
};

export type Ingredient = {
    id?: number;
    recipe_id?: number;
    name_en: string;
    name_km: string;
    quantity: string;
    unit_en: string;
    unit_km: string;
    image_url: string;
};

export type CookingStep = {
    id?: number;
    recipe_id?: number;
    step_number: number;
    instruction_en: string;
    instruction_km: string;
};

export type Recipe = {
    id: number;
    title_en: string;
    title_km: string;
    description_en: string;
    description_km: string;
    image_urls: string[];
    video_url: string;
    view_count: number;
    duration: string;
    average_rating: number;
    rating_count: number;
    category?: Category | null;
    ingredients: Ingredient[];
    cooking_steps: CookingStep[];
    created_at: string;
    updated_at: string;
};

export type CommentItem = {
    id: number;
    recipe_id: number;
    recipe_title?: string;
    parent_comment_id: number | null;
    author?: UserResource | null;
    content: string;
    react_count: number;
    is_liked: boolean;
    created_at: string;
};

export type NotificationItem = {
    id: number;
    title: string;
    message: string;
    date: string;
    time: string;
    is_read: boolean;
    type: string;
    user_email?: string;
    created_at: string;
};

export type PaginationMeta = {
    current_page: number;
    per_page: number;
    total: number;
    last_page: number;
};

export type SharedPageProps = {
    name?: string;
    status?: string | null;
    auth?: {
        user?: UserResource | null;
    };
};
