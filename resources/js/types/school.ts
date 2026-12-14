export interface ClassOption {
    id: number;
    name: string;
}

export interface StudentRow {
    id: number;
    school_id: number;
    class_id: number | null;
    nis: string;
    nisn: string | null;
    name: string;
    gender: 'male' | 'female';
    date_of_birth: string;
    status: string;
    archived_at?: string | null;
    class?: { id: number; display_name: string } | null;
}

export interface StudentGuardianRow {
    id: number;
    student_id: number;
    guardian_id: number;
    is_primary: boolean;
    is_emergency: boolean;
    receives_billing: boolean;
    can_pickup: boolean;
    guardian?: { id: number; name: string; relationship: string; email?: string | null; phone?: string | null } | null;
}

export interface EnrollmentRow {
    id: number;
    class_id: number;
    status: string;
    started_on: string;
    ended_on: string | null;
    class?: { id: number; display_name: string } | null;
}

export interface TeacherRow {
    id: number;
    employee_number: string;
    nuptk: string | null;
    name: string;
    gender: 'male' | 'female';
    email: string | null;
    phone: string | null;
    employment_type: string;
    employment_status: string;
    archived_at?: string | null;
}

export interface StaffRow {
    id: number;
    employee_number: string;
    name: string;
    gender: 'male' | 'female';
    email: string | null;
    phone: string | null;
    position: string;
    department_id: number | null;
    employment_type: string;
    employment_status: string;
    archived_at?: string | null;
}
