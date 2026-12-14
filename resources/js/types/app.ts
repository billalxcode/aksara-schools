export interface AuthUser {
    id: number;
    name: string;
    email: string;
}

export interface SchoolSummary {
    id: number;
    name: string;
    short_name: string;
    slug: string;
    type: string;
    timezone: string;
    locale: string;
}

export interface Branding {
    school_name: string;
    display_name: string;
    tagline: string | null;
    motto: string | null;
    theme: string;
}

export interface AccessRole {
    id: number;
    key: string;
    name: string;
    type: string;
}

export interface Access {
    role: AccessRole | null;
    permissions: string[];
}

export interface SharedProps {
    name: string;
    status?: string | null;
    auth?: {
        user?: AuthUser | null;
    };
    school?: SchoolSummary | null;
    branding?: Branding | null;
    access?: Access | null;
    errors: Record<string, string>;
    [key: string]: unknown;
}
