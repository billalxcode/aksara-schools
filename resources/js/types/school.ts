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

export interface AcademicYearOption {
    id: number;
    label: string;
    status: string;
}

export interface GradeOption {
    id: number;
    code: string;
    name: string;
}

export interface TrackOption {
    id: number;
    code: string;
    name: string;
}

export interface ClassRow {
    id: number;
    displayName: string;
    code: string;
    section: string;
    capacity: number;
    students: number;
    status: string;
    grade: string;
    track: string;
    year: string;
}

export interface ClassDetail {
    id: number;
    displayName: string;
    code: string;
    section: string;
    capacity: number;
    status: string;
    grade: string;
    track: string;
    year: string;
    studentCount: number;
    homeroom: { name: string } | null;
}

export interface SubjectSummary {
    id: number;
    name: string;
    teacher: string;
    periods: number;
}

export interface ScheduleRow {
    id: number;
    dayOfWeek: number;
    subject?: string;
    teacher?: string;
    period?: string;
    startsAtMinute?: number;
    endsAtMinute?: number;
}

export interface SubjectRow {
    id: number;
    code: string;
    name: string;
    shortName?: string | null;
    type: string;
    weeklyPeriods: number;
    requiresDoublePeriod: boolean;
    requiresLab: boolean;
    roomType?: string | null;
    department: string;
    grades: { id: number; name: string }[];
}

export interface DepartmentOption {
    id: number;
    name: string;
}

export interface TimetablePeriodOption {
    id: number;
    name: string;
    sequence: number;
    startsAtMinute: number;
    endsAtMinute: number;
    isBreak: boolean;
}

export interface ScheduleEntry {
    id: number;
    dayOfWeek: number;
    periodId: number;
    subjectId: number;
    teacherId: number;
    classId: number;
    teacher: string;
    subject?: string;
    subjectCode?: string;
    period?: string;
}

export interface PersonOption {
    id: number;
    name: string;
}

export interface SubjectOption {
    id: number;
    name: string;
    code: string;
}

export interface AssessmentRow {
    id: number;
    title: string;
    type: string;
    maxScore: string;
    status: string;
    subject?: string;
    category?: string;
}

export interface AssessmentRosterRow {
    id: number;
    name: string;
    nis: string;
    score?: string;
}

export interface TermOption {
    id: number;
    name: string;
    sequence: number;
}

export interface CategoryOption {
    id: number;
    code: string;
    name: string;
}

export interface ReportCardRow {
    studentId: number;
    name: string;
    nis: string;
    reportCardId?: number;
    status: string;
    lines: number;
    average: string;
    publishedAt?: string;
}

export interface ReportCardLineRow {
    id: number;
    subject: string;
    numericScore?: string;
    letterGrade?: string;
    competency?: string;
    narrative?: string;
}

export interface TranscriptLineRow {
    id: number;
    subject: string;
    numericScore?: string;
    letterGrade?: string;
    narrative?: string;
}

export interface TranscriptView {
    id: number;
    status: string;
    lines: TranscriptLineRow[];
    average: string;
    generatedAt: string;
    publishedAt: string;
}

export interface TranscriptHistoryRow {
    id: number;
    year: string;
    status: string;
    issuedAt: string;
}

export interface FeeTypeOption {
    id: number;
    code: string;
    name: string;
    default_amount: string;
}

export interface StudentOption {
    id: number;
    name: string;
    nis: string;
}

export interface InvoiceRow {
    id: number;
    number?: string;
    student?: string;
    total: string;
    paid: string;
    balance: string;
    status: string;
    issuedOn: string;
    dueOn: string;
}

export interface InvoiceLineRow {
    id: number;
    description: string;
    amount: string;
}

export interface InvoicePaymentRow {
    id: number;
    amount: string;
    method: string;
    reference?: string;
    receipt?: string;
    paidOn: string;
}

export interface PaymentRow {
    id: number;
    receipt?: string;
    invoiceId: number;
    invoiceNumber?: string;
    amount: string;
    method: string;
    reference?: string;
    paidOn: string;
}

export interface ScholarshipProgramRow {
    id: number;
    code: string;
    name: string;
    type: string;
    percentage?: string;
    amount?: string;
    activeAwards: number;
    totalAwards: number;
}

export interface ScholarshipAwardRow {
    id: number;
    program?: string;
    student?: string;
    year?: string;
    awardedOn: string;
    endedOn?: string;
    status: string;
    note?: string;
}

export interface PayrollRunRow {
    id: number;
    period: string;
    status: string;
    items: number;
    net: string;
}

export interface PayrollItemRow {
    id: number;
    employee: string;
    type: string;
    base: string;
    allowances: string;
    deductions: string;
    net: string;
}

export interface PayrollRunDetail {
    id: number;
    period: string;
    status: string;
    items: PayrollItemRow[];
    totals: { base: string; allowances: string; deductions: string; net: string };
}

export interface VendorRow {
    id: number;
    code: string;
    name: string;
    phone?: string;
    email?: string;
}

export interface ExpenseRow {
    id: number;
    description: string;
    vendor?: string;
    category?: string;
    amount: string;
    expenseDate: string;
    status: string;
}

export interface AccountRow {
    id: number;
    code: string;
    name: string;
    type: string;
}

export interface JournalRow {
    id: number;
    number?: string;
    description: string;
    status: string;
    entryDate: string;
    total: string;
}

export interface JournalLineRow {
    id: number;
    account: string;
    debit: string;
    credit: string;
    description?: string;
}

export interface JournalDetail {
    id: number;
    number?: string;
    description: string;
    status: string;
    entryDate: string;
    lines: JournalLineRow[];
    totals: { debit: string; credit: string };
    postedAt?: string;
}

export interface AnnouncementRow {
    id: number;
    title: string;
    status: string;
    pinned: boolean;
    urgent: boolean;
    publishedAt?: string;
}

export interface AnnouncementRecipientRow {
    id: number;
    name?: string;
    read: boolean;
    readAt?: string;
}

export interface AnnouncementDetail {
    id: number;
    title: string;
    body: string;
    status: string;
    pinned: boolean;
    urgent: boolean;
    recipients: AnnouncementRecipientRow[];
    readCount: number;
    totalRecipients: number;
    publishedAt?: string;
}

export interface MemberOption {
    id: number;
    name: string;
    email: string;
}

export interface ConversationRow {
    id: number;
    type: string;
    title?: string;
    lastMessageAt?: string;
}

export interface ConversationDetail {
    id: number;
    type: string;
    title?: string;
    members: { id: number; name?: string }[];
    memberCount: number;
}

export interface MessageRow {
    id: number;
    body: string;
    sender?: string;
    createdAt: string;
    mine: boolean;
}

export interface EventRow {
    id: number;
    title: string;
    status: string;
    startsAt: string;
    endsAt: string;
    location?: string;
    capacity?: number;
    tickets: number;
}

export interface EventDetail {
    id: number;
    title: string;
    description?: string;
    status: string;
    startsAt: string;
    endsAt: string;
    location?: string;
    capacity?: number;
    tickets: number;
}

export interface EventRegistrationRow {
    id: number;
    attendee: string;
    tickets: number;
    status: string;
    registeredAt: string;
}

export interface MeetingRow {
    id: number;
    teacher?: string;
    student?: string;
    startsAt: string;
    endsAt: string;
    location?: string;
    agenda?: string;
    notes?: string;
    status: string;
}

export interface SchoolSettings {
    id: number;
    name: string;
    shortName: string;
    slug: string;
    type: string;
    legalName: string;
    npsn: string;
    accreditation: string;
    phone: string;
    email: string;
    timezone: string;
    locale: string;
    status: string;
}

export interface DomainRow {
    id: number;
    domain: string;
    type: string;
    is_primary: boolean;
    verified_at?: string | null;
    dns_status?: string | null;
    verification_token?: string | null;
}

export interface ModuleRow {
    key: string;
    name: string;
    description: string;
    tier: string;
    required: boolean;
    enabled: boolean;
}

export interface ReportSummary {
    key: string;
    name: string;
    description: string;
    columns: { key: string; label: string }[];
}

export interface ReportResult {
    key: string;
    columns: { key: string; label: string }[];
    rows: string[][];
}

export interface TeacherAssignmentRow {
    id: number;
    title: string;
    status: string;
    dueAt: string;
    maxScore: string;
    class?: string;
    subject?: string;
    instructions?: string;
}

export interface SubmissionRow {
    id: number;
    student?: string;
    status: string;
    submittedAt: string;
    score?: string;
    feedback?: string;
}

export interface TeacherAssessmentRow {
    id: number;
    title: string;
    type: string;
    maxScore: string;
    status: string;
    subject?: string;
    category?: string;
}
