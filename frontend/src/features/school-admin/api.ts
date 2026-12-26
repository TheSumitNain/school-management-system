import { api } from "../../lib/api";

export type StaffRecord = {
  id: number;
  principal_id: number;
  school_id: number;
  username: string;
  employee_code?: string;
  full_name?: string;
  designation?: string;
  staff_type?: "teaching" | "non_teaching" | "";
  mobile_number?: string;
  email?: string;
  joining_date?: string | null;
  employment_end_date?: string | null;
  employment_end_reason?: "relieved" | "terminated" | "";
  employment_status: "active" | "inactive" | string;
  profile_complete?: boolean;
  protected_school_admin: boolean;
  status: string;
  must_change_password: boolean;
  created_at?: string;
  updated_at?: string;
};
export type StaffListResponse = { staff: StaffRecord[] };

export function getSchoolStaff(signal?: AbortSignal) {
  return api<StaffListResponse>("/school/staff", { signal });
}

export function getSchoolStaffProfile(principalID: number, signal?: AbortSignal) {
  return api<{ staff: StaffRecord }>(`/school/staff/${principalID}`, { signal });
}

export type StaffDirectoryResponse = StaffListResponse & { total: number; limit: number; offset: number };
export type StaffDirectorySummary = {
  total: number;
  active_employment: number;
  login_enabled: number;
  profile_incomplete: number;
  active_employment_disabled_login: number;
  must_change_password: number;
  inactive_employment: number;
};
export function getSchoolStaffDirectorySummary(signal?: AbortSignal) {
  return api<{ summary: StaffDirectorySummary }>("/school/staff/summary", { signal });
}
export type StaffDirectoryFilters = {
  search: string;
  staffType: string;
  employmentStatus: string;
  accountStatus: string;
  profileStatus: string;
  limit: number;
  offset: number;
};
export function getSchoolStaffDirectory(filters: StaffDirectoryFilters, signal?: AbortSignal) {
  const params = new URLSearchParams();
  params.set("limit", String(filters.limit));
  params.set("offset", String(filters.offset));
  if (filters.search.trim()) params.set("search", filters.search.trim());
  if (filters.staffType) params.set("staff_type", filters.staffType);
  if (filters.employmentStatus) params.set("employment_status", filters.employmentStatus);
  if (filters.accountStatus) params.set("account_status", filters.accountStatus);
  if (filters.profileStatus) params.set("profile_status", filters.profileStatus);
  return api<StaffDirectoryResponse>("/school/staff?" + params.toString(), { signal });
}

export function createSchoolStaff(input: { username: string; initial_password: string } & { employee_code: string; full_name: string; designation: string; staff_type: "teaching" | "non_teaching"; mobile_number: string; email?: string; joining_date?: string; employment_status?: "active" | "inactive"; employment_end_date?: string; employment_end_reason?: "relieved" | "terminated" | "" }) {
  return api<{ staff: StaffRecord }>("/school/staff", { method: "POST", body: JSON.stringify(input) });
}
export function updateSchoolStaff(principalID: number, input: { username: string } & { employee_code: string; full_name: string; designation: string; staff_type: "teaching" | "non_teaching"; mobile_number: string; email?: string; joining_date?: string; employment_status: "active" | "inactive"; employment_end_date?: string; employment_end_reason?: "relieved" | "terminated" | "" }) {
  return api<{ staff: StaffRecord; message: string }>(`/school/staff/${principalID}`, { method: "PATCH", body: JSON.stringify(input) });
}
export function disableSchoolStaff(principalID: number) {
  return api<{ message: string }>(`/school/staff/${principalID}`, { method: "DELETE" });
}
export function enableSchoolStaff(principalID: number, temporary_password: string) {
  return api<{ message: string }>(`/school/staff/${principalID}/enable`, { method: "POST", body: JSON.stringify({ temporary_password }) });
}
export function resetSchoolStaffPassword(principalID: number, new_password: string) {
  return api<{ message: string }>(`/school/staff/${principalID}/password/reset`, { method: "POST", body: JSON.stringify({ new_password }) });
}

export type SchoolRole = {
  id: number;
  role_key: string;
  name: string;
  is_system: boolean;
  created_at: string;
};
export type StaffRoleAssignment = {
  role_id: number;
  role_key: string;
  name: string;
  is_system: boolean;
  assigned_at: string;
};
export type SchoolRolesResponse = { roles: SchoolRole[] };
export type StaffRoleAssignmentsResponse = { roles: StaffRoleAssignment[] };

export function getSchoolRoles(signal?: AbortSignal) {
  return api<SchoolRolesResponse>("/school/roles", { signal });
}
export function getStaffRoleAssignments(principalID: number, signal?: AbortSignal) {
  return api<StaffRoleAssignmentsResponse>(`/school/staff/${principalID}/roles`, { signal });
}
export function assignStaffRole(principalID: number, roleID: number) {
  return api<{ message: string }>(`/school/staff/${principalID}/roles/${roleID}`, { method: "POST" });
}
export function revokeStaffRole(principalID: number, roleID: number) {
  return api<{ message: string }>(`/school/staff/${principalID}/roles/${roleID}`, { method: "DELETE" });
}

export type SchoolPermission = {
  permission_key: string;
  description: string;
  is_delegable: boolean;
};
export type SchoolPermissionDelegation = {
  id: number;
  school_id: number;
  permission_key: string;
  can_assign_to_roles: boolean;
  can_override_users: boolean;
  granted_by: number;
  created_at: string;
  revoked_at?: string;
};
export type StaffPermissionOverride = {
  id: number;
  principal_id: number;
  permission_key: string;
  effect: "allow" | "deny";
  reason: string;
  granted_by: number;
  delegation_id: number;
  created_at: string;
};
export type CustomRolePermission = {
  permission_key: string;
  description: string;
  delegation_id: number;
  delegation_active: boolean;
  permission_active: boolean;
  created_at: string;
};
export type CustomRolePermissionsResponse = { permissions: CustomRolePermission[] };

export type SchoolPermissionsResponse = { permissions: SchoolPermission[] };
export type SchoolPermissionDelegationsResponse = { delegations: SchoolPermissionDelegation[] };
export type StaffPermissionOverridesResponse = { overrides: StaffPermissionOverride[] };

export function createSchoolRole(name: string) {
  return api<{ role: SchoolRole }>("/school/roles", { method: "POST", body: JSON.stringify({ name }) });
}
export function getCustomRolePermissions(roleID: number, signal?: AbortSignal) {
  return api<CustomRolePermissionsResponse>(`/school/roles/${roleID}/permissions`, { signal });
}
export function grantCustomRolePermission(roleID: number, input: { permission_key: string; delegation_id: number }) {
  return api<{ message: string }>(`/school/roles/${roleID}/permissions`, { method: "POST", body: JSON.stringify(input) });
}
export function revokeCustomRolePermission(roleID: number, permissionKey: string) {
  return api<{ message: string }>(`/school/roles/${roleID}/permissions/${encodeURIComponent(permissionKey)}`, { method: "DELETE" });
}

export function getSchoolPermissions(signal?: AbortSignal) {
  return api<SchoolPermissionsResponse>("/school/permissions", { signal });
}
export function getSchoolPermissionDelegations(signal?: AbortSignal) {
  return api<SchoolPermissionDelegationsResponse>("/school/permission-delegations", { signal });
}
export function getStaffPermissionOverrides(principalID: number, signal?: AbortSignal) {
  return api<StaffPermissionOverridesResponse>(`/school/staff/${principalID}/permission-overrides`, { signal });
}
export function setStaffPermissionOverride(
  principalID: number,
  input: { permission_key: string; effect: "allow" | "deny"; reason: string; delegation_id: number },
) {
  return api<{ message: string }>(`/school/staff/${principalID}/permission-overrides`, { method: "POST", body: JSON.stringify(input) });
}
export function deleteStaffPermissionOverride(principalID: number, permissionKey: string) {
  return api<{ message: string }>(`/school/staff/${principalID}/permission-overrides/${encodeURIComponent(permissionKey)}`, { method: "DELETE" });
}


export type StudentBasicDetails = {
  id: number;
  school_id: number;
  student_id: number;
  date_of_birth?: string | null;
  place_of_birth?: string | null;
  gender?: "female" | "male" | "other" | "not_specified" | null;
  nationality?: string | null;
  religion?: string | null;
  social_category?: "general" | "obc" | "sc" | "st" | "other" | "not_specified" | null;
  ews_status?: boolean | null;
  school_registration_number?: string | null;
  created_at?: string;
  updated_at?: string;
};
export type StudentBasicDetailsResponse = { basic_details: StudentBasicDetails };

export type StudentProfile = {
  id: number;
  school_id: number;
  admission_number: string;
  full_name: string;
  status: "active" | "inactive" | "archived" | string;
  created_at: string;
  updated_at: string;
};
export type StudentListResponse = {
  students: StudentProfile[];
  pagination: { limit: number; offset: number; total: number };
};
export type StudentEnrollment = {
  id: number;
  school_id?: number;
  student_id?: number;
  student_status?: string;
  student_name?: string;
  academic_year_id?: number;
  class_id?: number;
  section_id?: number;
  roll_number?: string | null;
  class_name_snapshot: string;
  section_name_snapshot: string;
  admission_number?: string | null;
  admission_date?: string | null;
  status: string;
  enrolled_at: string;
  ended_at?: string | null;
};
export type StudentEnrollmentListResponse = { enrollments: StudentEnrollment[]; pagination?: { limit: number; offset: number; total: number } };
export type CurriculumOptionalGroup = { id: number; name: string; min_selections: number; max_selections: number };
export type CurriculumSubject = {
  id: number; subject_id: number; name: string; code?: string | null;
  optional_group_id?: number | null; optional_group_name?: string | null; master_active?: boolean; is_compulsory: boolean; is_optional: boolean;
};
export type ClassCurriculum = {
  id: number; school_id: number; academic_year_id: number; class_id: number; section_id?: number | null;
  version_number: number; status: "active" | "retired" | string; created_at: string;
  optional_groups: CurriculumOptionalGroup[]; subjects: CurriculumSubject[];
};
export type StudentEnrollmentCurriculum = {
  enrollment_id: number; student_id: number; student_status: string; enrollment_status: string;
  academic_year_id: number; class_id: number; section_id: number; curriculum?: ClassCurriculum | null; available_curriculum?: ClassCurriculum | null; assigned: boolean;
  selected_optional_subject_ids: number[];
};
export type StudentAcademicYear = { id: number; name: string; starts_on: string; ends_on: string; status: string; is_current: boolean };
export type StudentSection = { id: number; academic_year_id: number; class_id: number; class_name: string; name: string; is_active: boolean };
export type StudentClass = { id: number; name: string; is_active: boolean };

export function getSchoolStudents(filters: { q?: string; status?: string; academicYearID?: number; limit?: number; offset?: number }, signal?: AbortSignal) {
  const params = new URLSearchParams();
  if (filters.q) params.set("q", filters.q);
  if (filters.status) params.set("status", filters.status);
  if (filters.academicYearID) params.set("academic_year_id", String(filters.academicYearID));
  params.set("limit", String(filters.limit ?? 20));
  params.set("offset", String(filters.offset ?? 0));
  return api<StudentListResponse>("/school/students?" + params.toString(), { signal });
}
export function createSchoolStudentAdmission(input: {
  full_name: string; admission_number: string; academic_year_id: number; section_id: number;
  roll_number?: string | null; admission_date: string;
}) {
  return api<{ student: StudentProfile; enrollment: StudentEnrollment }>("/school/students", {
    method: "POST", body: JSON.stringify(input),
  });
}
export function updateSchoolStudent(studentID: number, input: { full_name: string }) {
  return api<{ student: StudentProfile }>(`/school/students/${studentID}`, { method: "PATCH", body: JSON.stringify(input) });
}
export function archiveSchoolStudent(studentID: number) {
  return api<{ student: StudentProfile }>(`/school/students/${studentID}/archive`, { method: "POST" });
}
export function getSchoolStudentEnrollments(academicYearID = 0, signal?: AbortSignal) {
  const query = academicYearID > 0 ? `?academic_year_id=${academicYearID}` : "";
  return api<StudentEnrollmentListResponse>("/school/enrollments" + query, { signal });
}
export function getSchoolStudentEnrollmentDirectory(academicYearID = 0, limit = 20, offset = 0, signal?: AbortSignal) {
  const params = new URLSearchParams({ limit: String(limit), offset: String(offset) });
  if (academicYearID > 0) params.set("academic_year_id", String(academicYearID));
  return api<StudentEnrollmentListResponse>(`/school/enrollment-directory?${params.toString()}`, { signal });
}
export function getSchoolStudentEnrollmentHistory(studentID: number, signal?: AbortSignal) {
  return api<StudentEnrollmentListResponse>(`/school/students/${studentID}/enrollments`, { signal });
}
export function getSchoolClassCurricula(academicYearID: number, classID: number, sectionID: number, signal?: AbortSignal) {
  const params = new URLSearchParams({ academic_year_id: String(academicYearID), class_id: String(classID), section_id: String(sectionID) });
  return api<{ curricula: ClassCurriculum[] }>(`/school/class-curricula?${params.toString()}`, { signal });
}
export type CurriculumRemovalImpact = { subject_id: number; subject_name: string; affected_students: number; students: Array<{ student_id: number; admission_number: string; full_name: string }> };
export type CurriculumSaveInput = {
  academic_year_id: number; class_id: number; section_id: number;
  optional_groups: Array<{ name: string; min_selections: number; max_selections: number }>;
  subjects: Array<{ subject_id: number; is_optional?: boolean; optional_group?: string }>;
  removal_confirmations?: Array<{ subject_id: number; affected_students: number; student_ids: number[] }>;
};
export function previewSchoolClassCurriculumRemoval(input: {
  academic_year_id: number; class_id: number; section_id: number; subject_ids: number[];
}) {
  return api<{ impacts: CurriculumRemovalImpact[] }>("/school/class-curricula/removal-impact", { method: "POST", body: JSON.stringify(input) });
}
export function saveSchoolClassCurriculum(input: CurriculumSaveInput) {
  return api<{ curriculum: ClassCurriculum }>("/school/class-curricula", { method: "POST", body: JSON.stringify(input) });
}
export function getSchoolStudentEnrollmentCurriculum(enrollmentID: number, signal?: AbortSignal) {
  return api<{ enrollment_curriculum: StudentEnrollmentCurriculum }>(`/school/enrollments/${enrollmentID}/curriculum`, { signal });
}
export function saveSchoolStudentEnrollmentSubjects(enrollmentID: number, input: {
  curriculum_id: number; selected_optional_subject_ids: number[];
}) {
  return api<{ enrollment_curriculum: StudentEnrollmentCurriculum }>(`/school/enrollments/${enrollmentID}/subjects`, { method: "PUT", body: JSON.stringify(input) });
}
export function getSchoolAcademicYears(signal?: AbortSignal) {
  return api<{ academic_years: StudentAcademicYear[] }>("/school/academic-years", { signal });
}
export function getSchoolSections(academicYearID: number, signal?: AbortSignal) {
  const query = academicYearID > 0 ? `?academic_year_id=${academicYearID}` : "";
  return api<{ sections: StudentSection[] }>("/school/sections" + query, { signal });
}
export function createSchoolStudentEnrollment(input: {
  student_id: number; academic_year_id: number; section_id: number; roll_number?: string | null;
  admission_number: string; admission_date: string; enrolled_at: string;
}) {
  return api<{ enrollment: StudentEnrollment }>("/school/enrollments", { method: "POST", body: JSON.stringify(input) });
}
export function promoteSchoolStudentEnrollment(sourceEnrollmentID: number, input: {
  academic_year_id: number; section_id: number; roll_number?: string | null;
  admission_number: string; admission_date: string; enrolled_at: string;
}) {
  return api<{ enrollment: StudentEnrollment }>(`/school/enrollments/${sourceEnrollmentID}/promote`, {
    method: "POST", body: JSON.stringify(input),
  });
}

export type StudentLocation = {
  id: number; school_id?: number | null; parent_id?: number | null; country_code: string;
  level: "state" | "district" | "subdistrict" | "locality" | string; name: string;
  locality_type?: "village" | "city" | "town" | "other" | null; is_active: boolean;
};
export type StudentAddress = {
  id: number; school_id: number; student_id: number; address_type: "current" | "permanent";
  address_line_1?: string | null; address_line_2?: string | null; area_mohalla?: string | null;
  landmark?: string | null; postal_code?: string | null; location_id?: number | null;
  location_name?: string | null; location_level?: string | null; locality_type?: string | null;
  state_location_id?: number | null; district_location_id?: number | null; subdistrict_location_id?: number | null;
  state_location_name?: string | null; district_location_name?: string | null; subdistrict_location_name?: string | null;
  same_as_current: boolean;
};
export function getSchoolStudentLocations(filters: { parentID?: number; level?: string; q?: string } = {}, signal?: AbortSignal) {
  const params = new URLSearchParams();
  if (filters.parentID) params.set("parent_id", String(filters.parentID));
  if (filters.level) params.set("level", filters.level);
  if (filters.q) params.set("q", filters.q);
  const query = params.toString();
  return api<{ locations: StudentLocation[] }>("/school/locations" + (query ? "?" + query : ""), { signal });
}
export function createSchoolStudentLocation(input: {
  parent_id?: number | null; country_code?: string; level: string; name: string; locality_type?: string | null;
}) {
  return api<{ location: StudentLocation }>("/school/locations", { method: "POST", body: JSON.stringify(input) });
}
export function deactivateSchoolStudentLocation(locationID: number) {
  return api<{ location: StudentLocation }>(`/school/locations/${locationID}/deactivate`, { method: "POST" });
}
export function getSchoolStudentAddresses(studentID: number, signal?: AbortSignal) {
  return api<{ addresses: StudentAddress[] }>(`/school/students/${studentID}/addresses`, { signal });
}
export function saveSchoolStudentAddress(studentID: number, addressType: "current" | "permanent", input: {
  address_line_1?: string | null; address_line_2?: string | null; area_mohalla?: string | null;
  landmark?: string | null; postal_code?: string | null; location_id?: number | null; same_as_current?: boolean;
}) {
  return api<{ address: StudentAddress }>(`/school/students/${studentID}/addresses/${addressType}`, {
    method: "PUT", body: JSON.stringify(input),
  });
}

export type StudentContactDetails = {
  id: number; school_id: number; student_id: number; primary_phone?: string | null;
  alternate_phone?: string | null; email_address?: string | null;
};
export function getSchoolStudentBasicDetails(studentID: number, signal?: AbortSignal) {
  return api<StudentBasicDetailsResponse>(`/school/students/${studentID}/basic-details`, { signal });
}
export function saveSchoolStudentBasicDetails(studentID: number, input: {
  date_of_birth?: string | null; place_of_birth?: string | null; gender?: string | null;
  nationality?: string | null; religion?: string | null; social_category?: string | null;
  ews_status?: boolean | null; school_registration_number?: string | null;
}) {
  return api<StudentBasicDetailsResponse>(`/school/students/${studentID}/basic-details`, { method: "PUT", body: JSON.stringify(input) });
}
export function getSchoolStudentContactDetails(studentID: number, signal?: AbortSignal) {
  return api<{ contact_details: StudentContactDetails }>(`/school/students/${studentID}/contact-details`, { signal });
}
export function saveSchoolStudentContactDetails(studentID: number, input: {
  primary_phone?: string | null; alternate_phone?: string | null; email_address?: string | null;
}) {
  return api<{ contact_details: StudentContactDetails }>(`/school/students/${studentID}/contact-details`, {
    method: "PUT", body: JSON.stringify(input),
  });
}

export type StudentMedicalDetailsVersion = {
  id: number; version_number: number; blood_group?: string | null; allergies?: string | null;
  known_conditions?: string | null; ongoing_medications?: string | null;
  emergency_medical_notes?: string | null; changed_by_principal_id: number; changed_at: string;
};
export type StudentMedicalDetails = {
  id: number; school_id: number; student_id: number; version_number: number;
  blood_group?: string | null; allergies?: string | null; known_conditions?: string | null;
  ongoing_medications?: string | null; emergency_medical_notes?: string | null;
  history: StudentMedicalDetailsVersion[];
};
export type StudentPhysicalMeasurement = {
  id: number; height_cm?: number | null; weight_kg?: number | null; measured_on: string;
  vision_notes?: string | null; physical_notes?: string | null;
  recorded_by_principal_id: number; created_at: string;
};
export type StudentPhysicalDetails = {
  school_id: number; student_id: number; id: number; height_cm?: number | null;
  weight_kg?: number | null; measured_on?: string | null; vision_notes?: string | null;
  physical_notes?: string | null; recorded_by_principal_id?: number; created_at?: string;
  history: StudentPhysicalMeasurement[];
};
export function getSchoolStudentMedicalDetails(studentID: number, signal?: AbortSignal) {
  return api<{ medical_details: StudentMedicalDetails }>(`/school/students/${studentID}/medical-details`, { signal });
}
export function saveSchoolStudentMedicalDetails(studentID: number, input: {
  blood_group?: string | null; allergies?: string | null; known_conditions?: string | null;
  ongoing_medications?: string | null; emergency_medical_notes?: string | null;
}) {
  return api<{ medical_details: StudentMedicalDetails }>(`/school/students/${studentID}/medical-details`, {
    method: "PUT", body: JSON.stringify(input),
  });
}
export function getSchoolStudentPhysicalDetails(studentID: number, signal?: AbortSignal) {
  return api<{ physical_details: StudentPhysicalDetails }>(`/school/students/${studentID}/physical-details`, { signal });
}
export function saveSchoolStudentPhysicalDetails(studentID: number, input: {
  height_cm?: number | null; weight_kg?: number | null; measured_on: string;
  vision_notes?: string | null; physical_notes?: string | null;
}) {
  return api<{ physical_details: StudentPhysicalDetails }>(`/school/students/${studentID}/physical-details`, {
    method: "PUT", body: JSON.stringify(input),
  });
}

export type SchoolGuardian = {
  id: number; school_id: number; full_name: string; mobile_number?: string | null;
  email_address?: string | null; alternate_mobile_number?: string | null; occupation?: string | null;
  education?: string | null; workplace_name?: string | null; status: "active" | "inactive" | "archived";
};
export type StudentGuardian = {
  id: number; student_id: number; guardian_id: number; guardian_name: string; guardian_status: "active" | "inactive" | "archived";
  mobile_number?: string | null; email_address?: string | null; alternate_mobile_number?: string | null;
  occupation?: string | null; education?: string | null; workplace_name?: string | null; relationship_type: string;
  is_primary_contact: boolean; is_emergency_contact: boolean; created_at: string; revoked_at?: string | null; revocation_reason?: string | null;
};
export type StudentRelatedStudent = {
  student_id: number; full_name: string; admission_number?: string | null;
  class_name?: string | null; section_name?: string | null; academic_year_name?: string | null;
  shared_guardian_names: string[];
};
export function getSchoolGuardians(filters: { q?: string; status?: string } = {}, signal?: AbortSignal) {
  const params = new URLSearchParams({ limit: "50", offset: "0" });
  if (filters.q) params.set("q", filters.q);
  if (filters.status) params.set("status", filters.status);
  return api<{ guardians: SchoolGuardian[]; total: number }>("/school/guardians?" + params.toString(), { signal });
}
export function getSchoolStudentGuardians(studentID: number, includeHistory = false, signal?: AbortSignal) {
  const params = includeHistory ? "?include_history=true" : "";
  return api<{ student_guardians: StudentGuardian[] }>(`/school/students/${studentID}/guardians${params}`, { signal });
}
export function getSchoolStudentRelatedStudents(studentID: number, signal?: AbortSignal) {
  return api<{ related_students: StudentRelatedStudent[] }>(`/school/students/${studentID}/related-students`, { signal });
}
export function createSchoolGuardian(input: {
  full_name: string; mobile_number?: string | null; email_address?: string | null; alternate_mobile_number?: string | null;
  occupation?: string | null; education?: string | null; workplace_name?: string | null; status?: string;
}) {
  return api<{ guardian: SchoolGuardian }>("/school/guardians", { method: "POST", body: JSON.stringify(input) });
}
export function updateSchoolGuardian(guardianID: number, input: {
  full_name: string; mobile_number?: string | null; email_address?: string | null; alternate_mobile_number?: string | null;
  occupation?: string | null; education?: string | null; workplace_name?: string | null; status: string;
}) {
  return api<{ guardian: SchoolGuardian }>(`/school/guardians/${guardianID}`, { method: "PATCH", body: JSON.stringify(input) });
}
export function linkSchoolStudentGuardian(studentID: number, input: {
  guardian_id: number; relationship_type: string; is_primary_contact: boolean; is_emergency_contact: boolean;
}) {
  return api<{ student_guardian: StudentGuardian }>(`/school/students/${studentID}/guardians`, {
    method: "POST", body: JSON.stringify(input),
  });
}
export function updateSchoolStudentGuardianLink(linkID: number, input: {
  relationship_type: string; is_primary_contact: boolean; is_emergency_contact: boolean;
}) {
  return api<{ student_guardian: StudentGuardian }>(`/school/student-guardian-links/${linkID}`, {
    method: "PATCH", body: JSON.stringify(input),
  });
}
export function revokeSchoolStudentGuardianLink(linkID: number, reason: string) {
  return api<{ message: string }>(`/school/student-guardian-links/${linkID}/revoke`, {
    method: "POST", body: JSON.stringify({ reason }),
  });
}


export type AttendanceRecord = {
  id: number;
  school_id: number;
  enrollment_id: number;
  student_id: number;
  admission_number: string;
  student_name: string;
  academic_year_id: number;
  class_name: string;
  section_name: string;
  roll_number?: string | null;
  attendance_date: string;
  status: "present" | "absent" | "late" | "excused" | string;
  remarks?: string | null;
  marked_by_principal_id: number;
  updated_by_principal_id: number;
  created_at: string;
  updated_at: string;
};
export type AttendanceListResponse = { status: string; data: AttendanceRecord[] };

export function getSchoolAttendance(filters: { academicYearID: number; sectionID: number; date: string }, signal?: AbortSignal) {
  const params = new URLSearchParams({
    academic_year_id: String(filters.academicYearID),
    section_id: String(filters.sectionID),
    date: filters.date,
  });
  return api<AttendanceListResponse>("/school/attendance?" + params.toString(), { signal });
}
export type AttendanceMutationResponse = { status: string; data: AttendanceRecord };
export function markSchoolAttendance(input: { enrollment_id: number; attendance_date: string; status: string; remarks?: string | null }) {
  return api<AttendanceMutationResponse>("/school/attendance", { method: "POST", body: JSON.stringify(input) });
}
export function updateSchoolAttendance(attendanceID: number, input: { status: string; remarks?: string | null }) {
  return api<AttendanceMutationResponse>(`/school/attendance/${attendanceID}`, { method: "PATCH", body: JSON.stringify(input) });
}


export type EligibleSchoolTeacher = { principal_id: number; username: string };
export type TeacherSubjectAssignment = { id: number; academic_year_id: number; section_id: number; section_name: string; class_name: string; subject_id: number; subject_name: string; teacher_principal_id: number; teacher_username: string; assigned_at?: string; effective_from: string; effective_to?: string | null; revoked_at?: string | null };
export type ClassInchargeAssignment = { id: number; academic_year_id: number; section_id: number; section_name: string; class_name: string; teacher_principal_id: number; teacher_username: string; assigned_at?: string; revoked_at?: string | null; effective_from: string; effective_to?: string | null };
export function getEligibleSchoolTeachers(signal?: AbortSignal) { return api<{ teachers: EligibleSchoolTeacher[] }>("/school/eligible-teachers", { signal }); }
export type TeacherSubjectQualificationReview = { has_specialization_data: boolean; has_exact_subject_match: boolean };
export function getTeacherSubjectQualificationReview(teacherPrincipalID: number, subjectID: number, signal?: AbortSignal) {
  const params = new URLSearchParams({ teacher_principal_id: String(teacherPrincipalID), subject_id: String(subjectID) });
  return api<{ review: TeacherSubjectQualificationReview }>(`/school/teacher-assignments/qualification-review?${params.toString()}`, { signal });
}
export type AssignmentPagination = { limit: number; offset: number; total: number };
export function getTeacherSubjectAssignments(filters: { academicYearID?: number; sectionID?: number; subjectID?: number; teacherPrincipalID?: number; limit?: number; offset?: number } = {}, signal?: AbortSignal) { const params = new URLSearchParams(); if (filters.academicYearID) params.set("academic_year_id", String(filters.academicYearID)); if (filters.sectionID) params.set("section_id", String(filters.sectionID)); if (filters.subjectID) params.set("subject_id", String(filters.subjectID)); if (filters.teacherPrincipalID) params.set("teacher_principal_id", String(filters.teacherPrincipalID)); if (filters.limit !== undefined) params.set("limit", String(filters.limit)); if (filters.offset !== undefined) params.set("offset", String(filters.offset)); const query = params.toString(); return api<{ assignments: TeacherSubjectAssignment[]; pagination?: AssignmentPagination }>("/school/teacher-assignments" + (query ? "?" + query : ""), { signal }); }
export function createTeacherSubjectAssignment(input: { academic_year_id: number; section_id: number; subject_id: number; teacher_principal_id: number; effective_from: string; effective_to?: string | null }) { return api<{ assignment: TeacherSubjectAssignment }>("/school/teacher-assignments", { method: "POST", body: JSON.stringify(input) }); }
export function revokeTeacherSubjectAssignment(assignmentID: number) { return api<{ message: string }>("/school/teacher-assignments/" + assignmentID, { method: "DELETE" }); }
export type TeacherAssignmentTimetableResolution = { timetable_entry_id:number; replacement_assignment_id?:number; remove?:boolean };
export type EndTeacherSubjectAssignmentResult = { assignment_id:number; effective_to:string; replaced_entries:number; removed_entries:number };
export function endTeacherSubjectAssignment(assignmentID: number, effectiveTo: string, resolutions:TeacherAssignmentTimetableResolution[] = []) { return api<{ message: string; result:EndTeacherSubjectAssignmentResult }>("/school/teacher-assignments/" + assignmentID + "/end", { method: "POST", body: JSON.stringify({ effective_to: effectiveTo, resolutions }) }); }
export type TeacherAssignmentTimetableDependency = { id:number; section_id:number; section_name:string; class_name:string; subject_id:number; subject_name:string; day_of_week:number; period_id:number; period_number:number; period_name:string; starts_at:string; ends_at:string; room?:string|null; has_substitution_history:boolean; blocking_substitution_count:number; timetable_version_id?:number|null; dependency_kind:"legacy"|"published_active"|"published_superseded"|"draft"|"out_of_year"; requires_resolution:boolean; blocks_assignment_end:boolean };
export type TeacherSubjectAssignmentDependencyPreview = { assignment_id:number; effective_to:string; academic_year_id:number; section_id:number; subject_id:number; teacher_principal_id:number; dependencies:TeacherAssignmentTimetableDependency[] };
export function previewTeacherSubjectAssignmentDependencies(assignmentID:number,effectiveTo:string,signal?:AbortSignal) { const params = new URLSearchParams({effective_to:effectiveTo}); return api<{preview:TeacherSubjectAssignmentDependencyPreview}>(`/school/teacher-assignments/${assignmentID}/dependencies?${params.toString()}`,{signal}); }
export function getClassInchargeAssignments(academicYearID?: number, signal?: AbortSignal, teacherPrincipalID?: number, pagination?: { limit?: number; offset?: number }) { const params = new URLSearchParams(); if (academicYearID) params.set("academic_year_id", String(academicYearID)); if (teacherPrincipalID) params.set("teacher_principal_id", String(teacherPrincipalID)); if (pagination?.limit !== undefined) params.set("limit", String(pagination.limit)); if (pagination?.offset !== undefined) params.set("offset", String(pagination.offset)); const query = params.toString(); return api<{ assignments: ClassInchargeAssignment[]; pagination?: AssignmentPagination }>("/school/class-incharge-assignments" + (query ? "?" + query : ""), { signal }); }
export function createClassInchargeAssignment(input: { academic_year_id: number; section_id: number; teacher_principal_id: number; effective_from: string; effective_to?: string | null }) { return api<{ assignment: ClassInchargeAssignment }>("/school/class-incharge-assignments", { method: "POST", body: JSON.stringify(input) }); }
export function revokeClassInchargeAssignment(assignmentID: number) { return api<{ message: string }>("/school/class-incharge-assignments/" + assignmentID, { method: "DELETE" }); }
export function endClassInchargeAssignment(assignmentID: number, effectiveTo: string) { return api<{ message: string; effective_to: string }>("/school/class-incharge-assignments/" + assignmentID + "/end", { method: "POST", body: JSON.stringify({ effective_to: effectiveTo }) }); }
export function replaceClassInchargeAssignment(assignmentID: number, teacherPrincipalID: number, effectiveFrom: string) {
  return api<{ assignment: ClassInchargeAssignment; message: string }>(`/school/class-incharge-assignments/${assignmentID}/replace`, {
    method: "POST", body: JSON.stringify({ teacher_principal_id: teacherPrincipalID, effective_from: effectiveFrom }),
  });
}


export type TimetablePeriod = {
  id: number; school_id: number; academic_year_id: number; period_number: number;
  name: string; starts_at: string; ends_at: string; is_break: boolean; timing_set_id?: number | null;
};

export type TimetableVersion = {
  id: number; school_id: number; academic_year_id: number; scope_type: "school_default" | "section_override";
  section_id?: number | null; day_scope_type: "all_week" | "selected_weekdays"; weekday_mask: number;
  priority: number; name: string; revision_number: number; status: "draft" | "published";
  legacy_compatibility: boolean; source_version_id?: number | null; created_at: string; updated_at: string;
  start_date?: string | null; end_date?: string | null; auto_publish: boolean; school_start_at?: string | null; school_end_at?: string | null; school_local_today?: string; is_currently_published?: boolean; published_effective_from?: string | null;
};
export type TimetablePublicationBlocker = {
  code: string; kind: string; date: string; timetable_entry_id: number; related_timetable_entry_id?: number;
  section_id?: number; operational_record_type?: string; operational_record_id?: number; message: string;
};
export type TimetablePublicationPreview = {
  version: TimetableVersion; effective_from: string; effective_until_exclusive: string;
  current_publication?: {
    publication_id: number; timetable_version_id: number; name: string;
    effective_from: string; end_date?: string;
  };
  affected_dates: string[]; affected_sections: number[]; affected_teachers: number[]; affected_rooms: string[];
  conflicts: Array<{ date: string; conflict: Record<string, unknown> }>;
  blockers: TimetablePublicationBlocker[]; warnings: string[]; can_publish: boolean;
};
export type TimetablePublication = {
  id: number; school_id: number; academic_year_id: number; scope_type: "school_default" | "section_override";
  section_id?: number | null; day_scope_type: "all_week" | "selected_weekdays"; weekday_mask: number; priority: number;
  timetable_version_id: number; effective_from: string; effective_until_exclusive: string;
  supersedes_publication_id?: number | null; published_at: string;
};

export type TimetablePublicationSchedule = {
  id: number; school_id: number; academic_year_id: number; timetable_version_id: number;
  actor_principal_id: number; effective_from: string; school_timezone: string; reason: string;
  status: "scheduled" | "processing" | "published" | "failed" | "cancelled";
  attempts: number; publication_id?: number | null; last_error?: string | null;
  created_at: string; updated_at: string; completed_at?: string | null;
};
export type TimetablePublicationAlert = {
  id: number; school_id: number;
  alert_type: "auto_publish_upcoming" | "timetable_expiring" | "auto_publish_failed" | "timetable_applied";
  title: string; message: string; timetable_version_id?: number | null;
  schedule_id?: number | null; publication_id?: number | null;
  alert_date: string; created_at: string;
};
export function getTimetablePublicationAlerts() {
  return api<{ alerts: TimetablePublicationAlert[] }>("/school/timetable/publication-alerts");
}
export function acknowledgeTimetablePublicationAlert(alertID: number) {
  return api<{ message: string }>(`/school/timetable/publication-alerts/${alertID}/acknowledge`, { method: "POST" });
}

export function getTimetableVersionPublicationSchedules(versionID: number) {
  return api<{ schedules: TimetablePublicationSchedule[] }>(`/school/timetable/versions/${versionID}/publication-schedules`);
}
export function scheduleTimetableVersionPublication(versionID: number, input: { effective_from: string; reason: string }) {
  return api<{ schedule: TimetablePublicationSchedule; impact: TimetablePublicationPreview; message: string }>(`/school/timetable/versions/${versionID}/publication-schedules`, {
    method: "POST", body: JSON.stringify(input),
  });
}
export function cancelTimetablePublicationSchedule(scheduleID: number) {
  return api<{ message: string }>(`/school/timetable/publication-schedules/${scheduleID}/cancel`, {
    method: "POST",
  });
}
export function previewTimetableVersionPublication(versionID: number, effectiveFrom: string) {
  return api<{ preview: TimetablePublicationPreview }>(`/school/timetable/versions/${versionID}/publication-preview`, {
    method: "POST", body: JSON.stringify({ effective_from: effectiveFrom }),
  });
}
export function publishTimetableVersion(versionID: number, input: { effective_from: string; reason: string }) {
  return api<{ publication: TimetablePublication; message: string }>(`/school/timetable/versions/${versionID}/publish`, {
    method: "POST", body: JSON.stringify(input),
  });
}

export type CreateTimetableVersionInput = {
  academic_year_id: number; scope_type: "school_default" | "section_override"; section_id?: number | null;
  day_scope_type: "all_week" | "selected_weekdays"; weekday_mask: number; priority: number; name: string;
  start_date: string; end_date: string; auto_publish: boolean;
  school_start_at?: string | null; school_end_at?: string | null;
  effective_from?: string | null;
  weekdays?: Array<{ iso_weekday: number; day_state: "working" | "non_working"; timing_set_id?: number | null }>;
};
export function getTimetableVersions(academicYearID: number, signal?: AbortSignal) {
  return api<{ versions: TimetableVersion[] }>(`/school/timetable/versions?academic_year_id=${academicYearID}`, { signal });
}
export function createTimetableVersion(input: CreateTimetableVersionInput) {
  return api<{ version: TimetableVersion }>("/school/timetable/versions", { method: "POST", body: JSON.stringify(input) });
}
export function updateTimetableVersion(versionID: number, input: CreateTimetableVersionInput) {
  return api<{ version: TimetableVersion }>("/school/timetable/versions/" + versionID, { method: "PATCH", body: JSON.stringify(input) });
}
export function moveTimetableVersionToDraft(versionID: number) {
  return api<{ lifecycle_event_id: number; message: string }>(`/school/timetable/versions/${versionID}/move-to-draft`, { method: "POST" });
}
export function deleteTimetableVersion(versionID: number) {
  return api<{ message: string }>(`/school/timetable/versions/${versionID}`, { method: "DELETE" });
}

export type TimetableTimingSet = {
  id: number; school_id: number; academic_year_id: number; timetable_version_id: number;
  name: string; sort_order: number; created_at: string;
};
export type TimetableVersionWeekday = {
  school_id: number; academic_year_id: number; timetable_version_id: number;
  iso_weekday: number; day_state: "out_of_scope" | "needs_review" | "working" | "non_working";
  timing_set_id?: number | null; updated_at: string;
};
export function getTimetableTimingSets(academicYearID: number, versionID: number, signal?: AbortSignal) {
  return api<{ timing_sets: TimetableTimingSet[] }>(`/school/timetable/timing-sets?academic_year_id=${academicYearID}&version_id=${versionID}`, { signal });
}
export function createTimetableTimingSet(versionID: number, input: { academic_year_id: number; name: string; sort_order: number }) {
  return api<{ timing_set: TimetableTimingSet }>(`/school/timetable/versions/${versionID}/timing-sets`, { method: "POST", body: JSON.stringify(input) });
}
export function updateTimetableTimingSet(versionID: number, timingSetID: number, input: { academic_year_id: number; name: string; sort_order: number }) {
  return api<{ timing_set: TimetableTimingSet }>(`/school/timetable/versions/${versionID}/timing-sets/${timingSetID}`, { method: "PATCH", body: JSON.stringify(input) });
}
export function getTimetableVersionWeekdays(academicYearID: number, versionID: number, signal?: AbortSignal) {
  return api<{ weekdays: TimetableVersionWeekday[] }>(`/school/timetable/version-weekdays?academic_year_id=${academicYearID}&version_id=${versionID}`, { signal });
}
export function setTimetableVersionWeekday(versionID: number, weekday: number, input: { academic_year_id: number; day_state: TimetableVersionWeekday["day_state"]; timing_set_id?: number | null }) {
  return api<{ weekday: TimetableVersionWeekday }>(`/school/timetable/versions/${versionID}/weekdays/${weekday}`, { method: "PATCH", body: JSON.stringify(input) });
}
export function setTimetableVersionWeekdays(versionID: number, input: { academic_year_id: number; weekdays: Array<{ iso_weekday: number; day_state: "working" | "non_working"; timing_set_id?: number | null }> }) {
  return api<{ weekdays: TimetableVersionWeekday[] }>(`/school/timetable/versions/${versionID}/weekdays`, { method: "PUT", body: JSON.stringify(input) });
}
export type TimetableVersionReadiness = {
  is_ready: boolean; weekday_count: number; unresolved_weekday_count: number; scope_mismatch_count: number;
  working_weekday_count: number; invalid_timing_set_count: number; missing_period_count: number; blockers: string[];
};
export function getTimetableVersionReadiness(academicYearID: number, versionID: number, signal?: AbortSignal) {
  return api<{ readiness: TimetableVersionReadiness }>(`/school/timetable/version-readiness?academic_year_id=${academicYearID}&version_id=${versionID}`, { signal });
}
export function getTimetableVersionPeriods(academicYearID: number, versionID: number, signal?: AbortSignal) {
  return api<{ periods: TimetablePeriod[] }>(`/school/timetable/version-periods?academic_year_id=${academicYearID}&version_id=${versionID}`, { signal });
}
export type SaveVersionPeriodInput = {
  academic_year_id: number; period_number: number; name: string; starts_at: string; ends_at: string; is_break: boolean;
};
export function saveTimetableTimingSetPeriod(versionID: number, timingSetID: number, input: SaveVersionPeriodInput) {
  return api<{ period: TimetablePeriod }>(`/school/timetable/versions/${versionID}/timing-sets/${timingSetID}/periods`, { method: "POST", body: JSON.stringify(input) });
}
export function updateTimetableTimingSetPeriod(versionID: number, timingSetID: number, periodID: number, input: SaveVersionPeriodInput) {
  return api<{ period: TimetablePeriod }>(`/school/timetable/versions/${versionID}/timing-sets/${timingSetID}/periods/${periodID}`, { method: "PATCH", body: JSON.stringify(input) });
}
export function deleteTimetableTimingSetPeriod(versionID: number, timingSetID: number, periodID: number, academicYearID: number) {
  return api<{ message: string }>(`/school/timetable/versions/${versionID}/timing-sets/${timingSetID}/periods/${periodID}?academic_year_id=${academicYearID}`, { method: "DELETE" });
}

export type TimetableEntry = {
  id: number; school_id: number; academic_year_id: number; section_id: number;
  section_name: string; class_name: string; subject_id: number; subject_name: string;
  teacher_principal_id: number; teacher_username: string; teacher_subject_assignment_id: number;
  period_id: number; period_number: number; period_name: string; starts_at: string; ends_at: string;
  day_of_week: number; room?: string | null; has_substitution_history: boolean; timetable_version_id?: number | null;
};
export function getTimetablePeriods(academicYearID: number, signal?: AbortSignal) {
  return api<{ periods: TimetablePeriod[] }>(`/school/timetable/periods?academic_year_id=${academicYearID}`, { signal });
}
export function saveTimetablePeriod(input: {
  academic_year_id: number; period_number: number; name: string; starts_at: string; ends_at: string; is_break: boolean;
}) {
  return api<{ period: TimetablePeriod }>("/school/timetable/periods", { method: "POST", body: JSON.stringify(input) });
}
export function updateTimetablePeriod(periodID: number, input: {
  academic_year_id: number; period_number: number; name: string; starts_at: string; ends_at: string; is_break: boolean;
}) {
  return api<{ period: TimetablePeriod }>(`/school/timetable/periods/${periodID}`, { method: "PATCH", body: JSON.stringify(input) });
}
export function reorderTimetablePeriod(periodID:number,input:{academic_year_id:number;direction:"up"|"down"}) {
  return api<{periods:TimetablePeriod[]}>(`/school/timetable/periods/${periodID}/reorder`,{method:"POST",body:JSON.stringify(input)});
}

export function reorderTimetableTimingSetPeriod(versionID: number, timingSetID: number, periodID: number, input: { academic_year_id: number; direction: "up" | "down" }) {
  return api<{ periods: TimetablePeriod[] }>(`/school/timetable/versions/${versionID}/timing-sets/${timingSetID}/periods/${periodID}/reorder`, {
    method: "POST", body: JSON.stringify(input),
  });
}
export type TimetableEntryOptionsPage = { entries: TimetableEntry[]; pagination: { page: number; page_size: number; total: number } };
export function getTimetableSubstitutionLessonOptions(academicYearID:number,search:string,page=1,pageSize=50,entryID=0,signal?:AbortSignal){
  const params=new URLSearchParams({academic_year_id:String(academicYearID),search,page:String(page),page_size:String(pageSize)});
  if(entryID>0)params.set("entry_id",String(entryID));
  return api<TimetableEntryOptionsPage>(`/school/timetable/substitution-lesson-options?${params.toString()}`,{signal});
}
export type OperationalTimetableSummary = {
  publication_id: number; timetable_version_id: number; name: string; effective_from: string;
  start_date: string; end_date: string; school_start_at?: string | null; school_end_at?: string | null;
};
export type OperationalTimetableWeek = {
  periods: Array<TimetablePeriod & { timetable_version_id?: number | null; day_of_week: number }>;
  entries: TimetableEntry[];
  has_published_timetable: boolean;
  timetable?: OperationalTimetableSummary | null;
};
export function getOperationalTimetableWeek(academicYearID: number, sectionID = 0, signal?: AbortSignal, teacherPrincipalID?: number) {
  const params = new URLSearchParams({ academic_year_id: String(academicYearID) });
  if (sectionID > 0) params.set("section_id", String(sectionID));
  if (teacherPrincipalID && teacherPrincipalID > 0) params.set("teacher_principal_id", String(teacherPrincipalID));
  return api<{ timetable: OperationalTimetableWeek }>(`/school/timetable/operational-week?${params.toString()}`, { signal });
}
export function getTimetableEntries(academicYearID: number, sectionID = 0, signal?: AbortSignal, teacherPrincipalID?: number) {
  const params = new URLSearchParams({ academic_year_id: String(academicYearID) });
  if (sectionID > 0) params.set("section_id", String(sectionID));
  if (teacherPrincipalID && teacherPrincipalID > 0) params.set("teacher_principal_id", String(teacherPrincipalID));
  return api<{ entries: TimetableEntry[] }>(`/school/timetable/entries?${params.toString()}`, { signal });
}
export function createTimetableEntry(input: {
  academic_year_id: number; section_id: number; subject_id: number; teacher_principal_id: number;
  teacher_subject_assignment_id: number; period_id: number; day_of_week: number; room?: string | null;
}) {
  return api<{ entry: TimetableEntry }>("/school/timetable/entries", { method: "POST", body: JSON.stringify(input) });
}
export function updateTimetableEntry(entryID: number, input: {
  academic_year_id: number; section_id: number; subject_id: number; teacher_principal_id: number;
  teacher_subject_assignment_id: number; period_id: number; day_of_week: number; room?: string | null;
}) {
  return api<{ entry: TimetableEntry }>(`/school/timetable/entries/${entryID}`, { method: "PATCH", body: JSON.stringify(input) });
}
export function deleteTimetableEntry(entryID: number, academicYearID: number) {
  return api<{ message: string }>(`/school/timetable/entries/${entryID}?academic_year_id=${academicYearID}`, { method: "DELETE" });
}
export function getTimetableVersionEntries(academicYearID: number, versionID: number, signal?: AbortSignal) {
  return api<{ entries: TimetableEntry[] }>(`/school/timetable/version-entries?academic_year_id=${academicYearID}&version_id=${versionID}`, { signal });
}
export type SaveTimetableVersionEntryInput = {
  academic_year_id: number; section_id: number; teacher_subject_assignment_id: number;
  period_id: number; day_of_week: number; room?: string | null;
};
export function saveTimetableVersionEntry(versionID: number, input: SaveTimetableVersionEntryInput) {
  return api<{ entry: TimetableEntry }>(`/school/timetable/versions/${versionID}/entries`, { method: "POST", body: JSON.stringify(input) });
}
export function updateTimetableVersionEntry(versionID: number, entryID: number, input: SaveTimetableVersionEntryInput) {
  return api<{ entry: TimetableEntry }>(`/school/timetable/versions/${versionID}/entries/${entryID}`, { method: "PATCH", body: JSON.stringify(input) });
}
export function deleteTimetableVersionEntry(versionID: number, entryID: number, academicYearID: number) {
  return api<{ message: string }>(`/school/timetable/versions/${versionID}/entries/${entryID}?academic_year_id=${academicYearID}`, { method: "DELETE" });
}

export function getCurrentTimetableYear(signal?: AbortSignal) {
  return api<{ academic_year: StudentAcademicYear }>("/school/timetable/current-year", { signal });
}

export type StaffQualification = {
  id: number; staff_principal_id: number; qualification_type: "school" | "diploma" | "undergraduate" | "postgraduate" | "doctorate" | "other";
  qualification_name: string; specialization?: string; institution: string; board_university?: string;
  completion_year?: number | null; score?: number | null; score_scale?: "percentage" | "cgpa" | "gpa" | "marks" | "grade";
  credential_reference?: string; verification_status: "pending" | "verified" | "rejected"; verification_notes?: string; verified_by_principal_id?: number | null; verified_at?: string | null; created_at: string; updated_at: string;
};
export type StaffCertification = {
  id: number; staff_principal_id: number; certificate_name: string; issuing_organization: string;
  issue_date?: string; expiry_date?: string; credential_id?: string; verification_status: "pending" | "verified" | "rejected"; verification_notes?: string; verified_by_principal_id?: number | null; verified_at?: string | null;
  created_at: string; updated_at: string;
};
export type StaffExperience = {
  id: number; staff_principal_id: number; employer_name: string; designation: string;
  employment_type: "permanent" | "contract" | "part_time" | "temporary" | "internship" | "other";
  start_date: string; end_date?: string; is_current: boolean; description?: string; created_at: string; updated_at: string;
};
export function getStaffQualifications(principalID: number, signal?: AbortSignal) {
  return api<{ qualifications: StaffQualification[] }>(`/school/staff/${principalID}/qualifications`, { signal });
}
export function createStaffQualification(principalID: number, input: Omit<StaffQualification,"id"|"staff_principal_id"|"verification_status"|"created_at"|"updated_at">) {
  return api<{ qualification: StaffQualification }>(`/school/staff/${principalID}/qualifications`, { method:"POST", body:JSON.stringify(input) });
}
export function getStaffCertifications(principalID: number, signal?: AbortSignal) {
  return api<{ certifications: StaffCertification[] }>(`/school/staff/${principalID}/certifications`, { signal });
}
export function createStaffCertification(principalID: number, input: Omit<StaffCertification,"id"|"staff_principal_id"|"verification_status"|"created_at"|"updated_at">) {
  return api<{ certification: StaffCertification }>(`/school/staff/${principalID}/certifications`, { method:"POST", body:JSON.stringify(input) });
}
export function getStaffExperience(principalID: number, signal?: AbortSignal) {
  return api<{ experience: StaffExperience[] }>(`/school/staff/${principalID}/experience`, { signal });
}
export function createStaffExperience(principalID: number, input: Omit<StaffExperience,"id"|"staff_principal_id"|"created_at"|"updated_at">) {
  return api<{ experience: StaffExperience }>(`/school/staff/${principalID}/experience`, { method:"POST", body:JSON.stringify(input) });
}

export function updateStaffQualification(principalID: number, recordID: number, input: Omit<StaffQualification,"id"|"staff_principal_id"|"verification_status"|"created_at"|"updated_at">) {
  return api<{ qualification: StaffQualification }>(`/school/staff/${principalID}/qualifications/${recordID}`, { method:"PATCH", body:JSON.stringify(input) });
}
export function updateStaffCertification(principalID: number, recordID: number, input: Omit<StaffCertification,"id"|"staff_principal_id"|"verification_status"|"created_at"|"updated_at">) {
  return api<{ certification: StaffCertification }>(`/school/staff/${principalID}/certifications/${recordID}`, { method:"PATCH", body:JSON.stringify(input) });
}

export function verifyStaffQualification(principalID:number,recordID:number,input:{status:"verified"|"rejected";note?:string}) {
  return api<{qualification:StaffQualification}>(`/school/staff/${principalID}/qualifications/${recordID}/verification`,{method:"POST",body:JSON.stringify(input)});
}
export function verifyStaffCertification(principalID:number,recordID:number,input:{status:"verified"|"rejected";note?:string}) {
  return api<{certification:StaffCertification}>(`/school/staff/${principalID}/certifications/${recordID}/verification`,{method:"POST",body:JSON.stringify(input)});
}

export function updateStaffExperience(principalID: number, recordID: number, input: Omit<StaffExperience,"id"|"staff_principal_id"|"created_at"|"updated_at">) {
  return api<{ experience: StaffExperience }>(`/school/staff/${principalID}/experience/${recordID}`, { method:"PATCH", body:JSON.stringify(input) });
}

export type StaffAuditEvent = { id: number; action: string; resource_type: string; outcome: "success" | "failure"; actor_username: string; created_at: string };
export type StaffAuditEventPage = { events: StaffAuditEvent[]; limit: number; offset: number; has_more: boolean };
export function getStaffAuditEvents(principalID: number, pagination: { limit: number; offset: number } = { limit: 50, offset: 0 }, signal?: AbortSignal) {
  const params = new URLSearchParams({ limit: String(pagination.limit), offset: String(pagination.offset) });
  return api<StaffAuditEventPage>(`/school/staff/${principalID}/audit-events?${params.toString()}`, { signal });
}

export type StaffAttendanceRecord = {
  id: number | null;
  school_id: number;
  staff_principal_id: number;
  employee_code: string;
  full_name: string;
  designation: string;
  attendance_date: string;
  status: "present" | "absent" | "late" | "half_day" | "leave" | null;
  leave_type_code?: string | null;
  leave_duration_type?: "full_day" | "half_day" | null;
  half_day_session?: "first_half" | "second_half" | null;
  leave_request_id?: number | null;
  remarks?: string | null;
  marked_by_username?: string | null;
  updated_at?: string | null;
};
export type StaffAttendanceMonthlySummary = {
  staff_principal_id: number;
  employee_code: string;
  full_name: string;
  designation: string;
  present_days: number;
  absent_days: number;
  late_days: number;
  half_days: number;
  leave_days: number;
  records: Array<{ id: number; date: string; status: "present" | "absent" | "late" | "half_day" | "leave"; leave_type_code?: string | null; leave_duration_type?: "full_day" | "half_day" | null; half_day_session?: "first_half" | "second_half" | null; leave_request_id?: number | null; remarks?: string | null }>;
};
export type StaffAttendancePagination = { limit: number; offset: number; total: number };
export type StaffAttendanceDailyPage = { date: string; data: StaffAttendanceRecord[]; pagination?: StaffAttendancePagination };
export type StaffAttendanceMonthlyPage = { month: string; data: StaffAttendanceMonthlySummary[]; pagination?: StaffAttendancePagination };
export function getDailyStaffAttendance(date: string, limit = 50, offset = 0, filters: { search?: string; status?: "all" | "unmarked" | "present" | "absent" | "late" | "half_day" | "leave" } = {}, signal?: AbortSignal) {
  const params = new URLSearchParams({ date, limit: String(limit), offset: String(offset) });
  if (filters.search?.trim()) params.set("search", filters.search.trim());
  if (filters.status && filters.status !== "all") params.set("status", filters.status);
  return api<StaffAttendanceDailyPage>(`/school/staff-attendance?${params.toString()}`, { signal });
}
export function getMonthlyStaffAttendance(month: string, limit = 50, offset = 0, signal?: AbortSignal) {
  const params = new URLSearchParams({ month, limit: String(limit), offset: String(offset) });
  return api<StaffAttendanceMonthlyPage>(`/school/staff-attendance/month?${params.toString()}`, { signal });
}
export async function getAllMonthlyStaffAttendance(month: string, signal?: AbortSignal): Promise<StaffAttendanceMonthlySummary[]> {
  const pageSize = 50;
  const first = await getMonthlyStaffAttendance(month, pageSize, 0, signal);
  const firstPagination = first.pagination;
  if (!Array.isArray(first.data) || !firstPagination ||
      !Number.isSafeInteger(firstPagination.limit) || firstPagination.limit !== pageSize ||
      !Number.isSafeInteger(firstPagination.offset) || firstPagination.offset !== 0 ||
      !Number.isSafeInteger(firstPagination.total) || firstPagination.total < 0 ||
      first.data.length !== Math.min(pageSize, firstPagination.total)) {
    throw new Error("Monthly attendance export is missing valid first-page pagination metadata.");
  }

  const total = firstPagination.total;
  const rows = [...first.data];
  for (let offset = pageSize; offset < total; offset += pageSize) {
    const page = await getMonthlyStaffAttendance(month, pageSize, offset, signal);
    const pagination = page.pagination;
    if (!Array.isArray(page.data) || !pagination ||
        !Number.isSafeInteger(pagination.limit) || pagination.limit !== pageSize ||
        !Number.isSafeInteger(pagination.offset) || pagination.offset !== offset ||
        !Number.isSafeInteger(pagination.total) || pagination.total !== total ||
        page.data.length !== Math.min(pageSize, total - offset)) {
      throw new Error("Monthly attendance changed or returned an incomplete page. Retry the report.");
    }
    rows.push(...page.data);
  }

  const unique = new Set<number>();
  for (const row of rows) {
    if (!Number.isSafeInteger(row.staff_principal_id) || row.staff_principal_id <= 0 || unique.has(row.staff_principal_id)) {
      throw new Error("Monthly attendance export contains duplicate or invalid staff identities.");
    }
    unique.add(row.staff_principal_id);
  }
  if (rows.length !== total || unique.size !== total) {
    throw new Error("Monthly attendance export is incomplete or contains duplicate staff.");
  }
  return rows;
}

export function markStaffAttendance(input: { staff_principal_id: number; attendance_date: string; status: "present" | "absent" | "late" | "half_day" | "leave"; leave_type_code?: string; leave_duration_type?: "full_day" | "half_day"; half_day_session?: "first_half" | "second_half"; remarks?: string }) {
  return api<{ data: StaffAttendanceRecord }>("/school/staff-attendance", { method: "POST", body: JSON.stringify(input) });
}
export function updateStaffAttendance(recordID: number, input: { status: "present" | "absent" | "late" | "half_day" | "leave"; leave_type_code?: string; leave_duration_type?: "full_day" | "half_day"; half_day_session?: "first_half" | "second_half"; remarks?: string }) {
  return api<{ data: StaffAttendanceRecord }>(`/school/staff-attendance/${recordID}`, { method: "PATCH", body: JSON.stringify(input) });
}

export function markStaffAttendanceBulk(input: { staff_principal_ids: number[]; attendance_date: string; status: "present" | "absent" | "late" | "half_day"; remarks?: string }) {
  return api<{ created: number }>("/school/staff-attendance/bulk", { method: "POST", body: JSON.stringify(input) });
}
export function markStaffAttendanceBulkMixed(input: { attendance_date: string; entries: Array<{ staff_principal_id: number; status: "present" | "absent" | "late" | "half_day"; remarks?: string }> }) {
  return api<{ created: number }>("/school/staff-attendance/bulk", { method: "POST", body: JSON.stringify(input) });
}

export type StaffPageInfo = { page:number; page_size:number; total:number };
export type StaffLeaveType = { id:number; code?:string; name:string; is_paid:boolean; requires_approval:boolean; is_active:boolean };
export type StaffLeaveRequest = {
  id:number; staff_principal_id:number; employee_code?:string; staff_name?:string; leave_type_id:number; leave_type_name?:string;
  start_date:string; end_date:string; duration_type:"full_day"|"half_day"; half_day_session?:"first_half"|"second_half";
  reason:string; status:"pending"|"approved"|"partially_cancelled"|"rejected"|"cancelled"; decision_comment?:string|null;
  decided_by_username?:string|null; decided_at?:string|null; created_at:string; effective_end_date?:string;
  cancelled_start_date?:string|null; cancelled_end_date?:string|null; cancellation_reason?:string|null;
  cancelled_by_username?:string|null; cancelled_at?:string|null;
};
export type HolidayAcademicYear = {id:number;name:string;starts_on:string;ends_on:string;status:string;is_current:boolean};
export const SCHOOL_HOLIDAY_CATEGORIES = [
 {value:"national_public",label:"National / Public Holiday"},
 {value:"state_regional",label:"State / Regional Holiday"},
 {value:"religious_festival",label:"Religious / Festival Holiday"},
 {value:"vacation_break",label:"Vacation / Break"},
 {value:"school_closure_special",label:"School Closure / Special Holiday"},
 {value:"other",label:"Other"},
] as const;
export type SchoolHolidayCategory = typeof SCHOOL_HOLIDAY_CATEGORIES[number]["value"];
export type SchoolHoliday = { id:number; academic_year_id:number; holiday_date:string; start_date:string; end_date:string; name:string; category:SchoolHolidayCategory; description?:string|null; is_active:boolean };
export function getStaffLeaveTypes(signal?:AbortSignal){return api<{data:StaffLeaveType[]}>("/school/staff-leave/types",{signal});}
export function saveStaffLeaveType(input:Omit<StaffLeaveType,"id"> & {id?:number}) {
 const {id,...body}=input;return api<{data:StaffLeaveType}>(id?("/school/staff-leave/types/"+id):"/school/staff-leave/types",{method:id?"PATCH":"POST",body:JSON.stringify(body)});
}
export function getStaffLeaveRequests(filters:{status?:string;staffPrincipalID?:number;leaveTypeID?:number;search?:string;onDate?:string;fromDate?:string;toDate?:string;page?:number;pageSize?:number},signal?:AbortSignal){
 const params=new URLSearchParams();if(filters.status)params.set("status",filters.status);if(filters.staffPrincipalID)params.set("staff_principal_id",String(filters.staffPrincipalID));if(filters.leaveTypeID)params.set("leave_type_id",String(filters.leaveTypeID));if(filters.search?.trim())params.set("search",filters.search.trim());if(filters.onDate)params.set("on_date",filters.onDate);if(filters.fromDate)params.set("from_date",filters.fromDate);if(filters.toDate)params.set("to_date",filters.toDate);params.set("page",String(filters.page??1));params.set("page_size",String(filters.pageSize??50));
 return api<{data:StaffLeaveRequest[];pagination:StaffPageInfo}>("/school/staff-leave/requests?"+params.toString(),{signal});
}
export async function getAllStaffLeaveRequests(filters:{status?:string;staffPrincipalID?:number;onDate?:string;fromDate?:string;toDate?:string},signal?:AbortSignal){
 const pageSize=100;const rows:StaffLeaveRequest[]=[];const seenIDs=new Set<number>();let page=1;let total:number|null=null;
 while(total===null||rows.length<total){
  const result=await getStaffLeaveRequests({...filters,page,pageSize},signal);
  const pagination=result.pagination;
  if(!Array.isArray(result.data)||!pagination||!Number.isSafeInteger(pagination.page)||pagination.page!==page||
   !Number.isSafeInteger(pagination.page_size)||pagination.page_size!==pageSize||
   !Number.isSafeInteger(pagination.total)||pagination.total<0){
   throw new Error("Leave report response is missing valid pagination metadata.");
  }
  if(total!==null&&pagination.total!==total)throw new Error("Leave report total changed while records were loading.");
  total=pagination.total;
  const expectedCount=Math.min(pageSize,total-rows.length);
  if(result.data.length!==expectedCount)throw new Error("Leave report page was incomplete. No partial report was loaded.");
  for(const row of result.data){
   if(!Number.isSafeInteger(row.id)||row.id<=0||seenIDs.has(row.id))throw new Error("Leave report contains duplicate or invalid record IDs.");
   seenIDs.add(row.id);rows.push(row);
  }
  page+=1;
 }
 if(rows.length!==total)throw new Error("Leave report ended before all matching records were loaded.");
 return rows;
}
export function createStaffLeaveRequest(input:{staff_principal_id:number;leave_type_id:number;start_date:string;end_date:string;duration_type:"full_day"|"half_day";half_day_session?:"first_half"|"second_half";reason:string}){
 return api<{data:StaffLeaveRequest}>("/school/staff-leave/requests",{method:"POST",body:JSON.stringify(input)});
}
export function decideStaffLeaveRequest(requestID:number,decision:"approve"|"reject",comment?:string){
 return api<{message:string}>("/school/staff-leave/requests/"+requestID+"/"+decision,{method:"POST",body:JSON.stringify(comment?{comment}:{})});
}
export function cancelStaffLeaveRequest(requestID:number,reason?:string){return api<{message:string}>("/school/staff-leave/requests/"+requestID+"/cancel",{method:"POST",body:JSON.stringify(reason?{reason}:{})});}
export function getHolidayAcademicYears(signal?:AbortSignal){return api<{data:HolidayAcademicYear[]}>("/school/holidays/academic-years",{signal});}
export function getSchoolHolidays(academicYearID:number,from:string,to:string,signal?:AbortSignal,includeInactive=false){const params=new URLSearchParams({academic_year_id:String(academicYearID),from,to});if(includeInactive)params.set("include_inactive","true");return api<{data:SchoolHoliday[]}>("/school/holidays?"+params.toString(),{signal});}
export function saveSchoolHoliday(input:Omit<SchoolHoliday,"id"> & {id?:number}){
 const {id,...body}=input;return api<{data:SchoolHoliday}>(id?("/school/holidays/"+id):"/school/holidays",{method:id?"PATCH":"POST",body:JSON.stringify(body)});
}

export type StaffSubstitution = {
  id:number; timetable_entry_id:number; cover_date:string;
  original_teacher_principal_id:number; original_teacher_name:string;
  substitute_teacher_principal_id:number; substitute_teacher_name:string;
  approved_leave_request_id?:number|null; reason:string; status:"active"|"cancelled";
  section_name:string; class_name:string; subject_name:string; period_number:number; period_name:string;
  starts_at:string; ends_at:string; room?:string|null; created_by_principal_id:number; created_at:string;
  cancelled_by_principal_id?:number|null; cancelled_at?:string|null;
};
export function getStaffSubstitutions(filters:{fromDate:string;toDate:string;staffPrincipalID?:number;page?:number;pageSize?:number},signal?:AbortSignal){
  const params=new URLSearchParams({from_date:filters.fromDate,to_date:filters.toDate,page:String(filters.page??1),page_size:String(filters.pageSize??50)});
  if(filters.staffPrincipalID)params.set("staff_principal_id",String(filters.staffPrincipalID));
  return api<{substitutions:StaffSubstitution[];pagination:StaffPageInfo}>(`/school/staff-substitutions?${params.toString()}`,{signal});
}
export function getMyTimetableSubstitutionCovers(academicYearID:number,page=1,pageSize=50,signal?:AbortSignal){
  const params=new URLSearchParams({academic_year_id:String(academicYearID),page:String(page),page_size:String(pageSize)});
  return api<{substitutions:StaffSubstitution[];pagination:StaffPageInfo}>(`/school/timetable/my-substitution-covers?${params.toString()}`,{signal});
}
export type StaffSubstitutionUncoveredPeriod = {
  id:number; timetable_entry_id:number; cover_date:string; class_name:string; section_name:string;
  subject_name:string; original_teacher_principal_id:number; original_teacher_name:string;
  period_number:number; period_name:string; starts_at:string; ends_at:string; room?:string|null;
  reason:string; status:"open"|"resolved"; recorded_by_principal_id:number; recorded_at:string;
  resolved_by_principal_id?:number|null; resolved_at?:string|null; resolved_substitution_id?:number|null;
};
export function getStaffSubstitutionUncoveredPeriods(filters:{fromDate:string;toDate:string;page?:number;pageSize?:number},signal?:AbortSignal){
  const params=new URLSearchParams({from_date:filters.fromDate,to_date:filters.toDate,page:String(filters.page??1),page_size:String(filters.pageSize??50)});
  return api<{uncovered_periods:StaffSubstitutionUncoveredPeriod[];pagination:StaffPageInfo}>(`/school/staff-substitutions/uncovered?${params.toString()}`,{signal});
}
export function markStaffSubstitutionUncovered(input:{timetable_entry_id:number;cover_date:string;reason:string}){
  return api<{uncovered_period:StaffSubstitutionUncoveredPeriod}>("/school/staff-substitutions/uncovered",{method:"POST",body:JSON.stringify(input)});
}

export type StaffSubstitutionCandidate = {
  principal_id: number;
  full_name: string;
  designation: string;
  daily_cover_count: number;
  weekly_cover_count: number;
};
export function getStaffSubstitutionCandidates(timetableEntryID:number,coverDate:string,signal?:AbortSignal,excludeSubstitutionID=0){
  const params=new URLSearchParams({timetable_entry_id:String(timetableEntryID),cover_date:coverDate});
  if(excludeSubstitutionID>0)params.set("exclude_substitution_id",String(excludeSubstitutionID));
  return api<{candidates:StaffSubstitutionCandidate[]}>(`/school/staff-substitutions/eligible-candidates?${params.toString()}`,{signal});
}

export function createStaffSubstitution(input:{
  timetable_entry_id:number; original_teacher_principal_id:number; substitute_teacher_principal_id:number;
  cover_date:string; approved_leave_request_id?:number|null; reason:string;
}){
  return api<{substitution:StaffSubstitution}>("/school/staff-substitutions",{method:"POST",body:JSON.stringify(input)});
}
export function cancelStaffSubstitution(substitutionID:number){
  return api<{message:string}>(`/school/staff-substitutions/${substitutionID}/cancel`,{method:"POST"});
}
export function replaceStaffSubstitution(substitutionID:number,input:{substitute_teacher_principal_id:number;reason:string}){
  return api<{substitution:StaffSubstitution}>(`/school/staff-substitutions/${substitutionID}/replace`,{method:"POST",body:JSON.stringify(input)});
}

export type TeacherWorkloadReportRow = {
  teacher_principal_id:number; teacher_name:string; employee_code:string; designation:string;
  employment_status:"active"|"inactive"; login_status:"active"|"disabled"; day_of_week:number;
  scheduled_periods:number; distinct_sections:number; distinct_subjects:number;
  first_period?:number|null; last_period?:number|null;
};
export function getTeacherWorkloadReport(academicYearID:number,signal?:AbortSignal){
  return api<{workloads:TeacherWorkloadReportRow[]}>(`/school/timetable/operational-workload-report?academic_year_id=${academicYearID}`,{signal});
}


export type StaffQualificationReportRow = {
  record_type: "qualification" | "certification";
  record_id: number;
  staff_principal_id: number;
  employee_code: string;
  staff_name: string;
  record_name: string;
  organization: string;
  record_date?: string;
  expiry_date?: string;
  verification_status: "pending" | "verified" | "rejected";
};
export type StaffQualificationReportPage = {
  rows: StaffQualificationReportRow[];
  counts: Array<{ record_type: "qualification" | "certification"; verification_status: "pending" | "verified" | "rejected"; count: number }>;
  limit: number;
  offset: number;
  total: number;
};
export function getStaffQualificationsReport(params: { recordType?: "all" | "qualification" | "certification"; verificationStatus?: "pending" | "verified" | "rejected"; limit?: number; offset?: number } = {}, signal?: AbortSignal) {
  const query = new URLSearchParams();
  if (params.recordType) query.set("record_type", params.recordType);
  if (params.verificationStatus) query.set("verification_status", params.verificationStatus);
  if (params.limit !== undefined) query.set("limit", String(params.limit));
  if (params.offset !== undefined) query.set("offset", String(params.offset));
  const suffix = query.toString();
  return api<{ report: StaffQualificationReportPage }>(`/school/staff/qualifications-report${suffix ? `?${suffix}` : ""}`, { signal });
}


export type StaffExperienceReportRow = {
  record_id:number;
  staff_principal_id:number;
  employee_code:string;
  staff_name:string;
  designation:string;
  employment_status:"active"|"inactive"|string;
  employer_name:string;
  previous_designation:string;
  employment_type:"permanent"|"contract"|"part_time"|"temporary"|"internship"|"other";
  start_date:string;
  end_date?:string;
  is_current:boolean;
};
export type StaffExperienceReportPage = {
  rows:StaffExperienceReportRow[];
  counts:Array<{employment_type:string;is_current:boolean;count:number}>;
  limit:number;
  offset:number;
  total:number;
};
export function getStaffExperienceReport(params:{employmentType?:StaffExperienceReportRow["employment_type"];currentOnly?:boolean;limit?:number;offset?:number}={},signal?:AbortSignal){
  const query=new URLSearchParams();
  if(params.employmentType)query.set("employment_type",params.employmentType);
  if(params.currentOnly)query.set("current_only","true");
  if(params.limit!==undefined)query.set("limit",String(params.limit));
  if(params.offset!==undefined)query.set("offset",String(params.offset));
  const suffix=query.toString();
  return api<{report:StaffExperienceReportPage}>(`/school/staff/experience-report${suffix?"?"+suffix:""}`,{signal});
}

export type MutatePublishedEditWorkspaceMetadataInput = {
  expected_content_revision: number;
  name: string;
  start_date: string;
  end_date: string;
};
export function mutatePublishedEditWorkspaceMetadata(workspaceID: string, input: MutatePublishedEditWorkspaceMetadataInput) {
  return api<{ status: "success"; item: { name: string; start_date: string; end_date: string; auto_publish: boolean }; content_revision: number }>(
    `/school/timetable/edit-workspaces/${encodeURIComponent(workspaceID)}/metadata`,
    { method: "PATCH", body: JSON.stringify(input) },
  );
}

export type PublishedEditWorkspaceOpenResponse = {
  status: "success";
  workspace: { id: string; school_id: number; academic_year_id: number; source_version_id: number; source_publication_id: number; source_lifecycle_head_event_id: number; content_revision: number; state: string; expires_at: string };
};
export function openPublishedEditWorkspace(versionID: number, academicYearID: number) {
  return api<PublishedEditWorkspaceOpenResponse>(`/school/timetable/versions/${versionID}/edit-workspace`, {
    method: "POST", body: JSON.stringify({ academic_year_id: academicYearID }),
  });
}
export type PublishedEditWorkspaceSnapshot = {
  id: string; school_id: number; academic_year_id: number; source_version_id: number;
  source_publication_id: number; source_lifecycle_head_event_id: number; content_revision: number;
  state: string; expires_at: string;
  version: { name: string; scope_type: string; section_id: number | null; day_scope_type: string; weekday_mask: number; priority: number; revision_number: number; start_date: string; end_date: string; auto_publish: boolean };
  weekdays: Array<{ iso_weekday: number; day_state: string; timing_set_id: number | null }>;
  timing_sets: Array<{ id: number; name: string; sort_order: number }>;
  periods: Array<{ id: number; period_number: number; name: string; starts_at: string; ends_at: string; is_break: boolean; timing_set_id: number }>;
  entries: Array<{ id: number; section_id: number; section_name: string; class_name: string; subject_id: number; subject_name: string; teacher_principal_id: number; teacher_username: string; teacher_subject_assignment_id: number; period_id: number; period_number: number; period_name: string; starts_at: string; ends_at: string; day_of_week: number; room: string | null; has_substitution_history: boolean }>;
};
export function getPublishedEditWorkspace(workspaceID: string, signal?: AbortSignal) {
  return api<{ status: "success"; workspace: PublishedEditWorkspaceSnapshot }>(
    `/school/timetable/edit-workspaces/${encodeURIComponent(workspaceID)}`, { signal },
  );
}
export type PublishedEditWorkspaceApplyInput = { expected_content_revision: number; effective_from: string; reason?: string };
export type PublishedEditWorkspaceImpact = {
  version_name: string; start_date: string; end_date: string; effective_from: string; effective_until_exclusive: string;
  affected_dates: string[]; affected_sections: number[]; affected_teachers: number[]; affected_rooms: string[];
  conflicts: Array<{ date: string; conflict: { first_entry_id: number; second_entry_id: number; starts_at: string; ends_at: string; resource_types: string[] } }>;
  blockers: Array<{ date: string; timetable_entry_id: number; kind: string; code: string; message: string }>;
  warnings: string[]; can_apply: boolean; readiness: unknown;
};
export function previewPublishedEditWorkspaceApply(workspaceID: string, input: Omit<PublishedEditWorkspaceApplyInput, "reason">) {
  return api<{ status: "success"; preview: PublishedEditWorkspaceImpact }>(
    `/school/timetable/edit-workspaces/${encodeURIComponent(workspaceID)}/preview-apply`,
    { method: "POST", body: JSON.stringify(input) },
  );
}
export function applyPublishedEditWorkspace(workspaceID: string, input: PublishedEditWorkspaceApplyInput) {
  return api<{ status: "success"; result: { state: string; successor_publication_id: number; effective_date: string }; message: string }>(
    `/school/timetable/edit-workspaces/${encodeURIComponent(workspaceID)}/apply`,
    { method: "POST", body: JSON.stringify(input) },
  );
}

export type PublishedEditWorkspaceMutationInput = { expected_content_revision: number };
export function discardPublishedEditWorkspace(workspaceID: string) {
  return api<{ status: "success"; state: string; closed_at: string; message: string }>(
    `/school/timetable/edit-workspaces/${encodeURIComponent(workspaceID)}`, { method: "DELETE" },
  );
}
export type PublishedEditWorkspaceConfigurationMutation = PublishedEditWorkspaceMutationInput & {
  operation: "timing_set_create" | "timing_set_update" | "timing_set_delete" | "weekday_set";
  timing_set_id?: number; name?: string; sort_order?: number; iso_weekday?: number;
  day_state?: "working" | "non_working"; weekday_timing_set_id?: number | null;
};
export function mutatePublishedEditWorkspaceConfiguration(workspaceID: string, input: PublishedEditWorkspaceConfigurationMutation) {
  return api<{ status: "success"; item: unknown; content_revision: number }>(
    `/school/timetable/edit-workspaces/${encodeURIComponent(workspaceID)}/configuration/mutate`,
    { method: "POST", body: JSON.stringify(input) },
  );
}
export type PublishedEditWorkspacePeriodMutation = PublishedEditWorkspaceMutationInput & {
  operation: "create" | "update" | "delete"; period_id?: number; timing_set_id?: number;
  period_number?: number; name?: string; starts_at?: string; ends_at?: string; is_break?: boolean;
};
export function mutatePublishedEditWorkspacePeriod(workspaceID: string, input: PublishedEditWorkspacePeriodMutation) {
  return api<{ status: "success"; period: unknown; content_revision: number }>(
    `/school/timetable/edit-workspaces/${encodeURIComponent(workspaceID)}/periods/mutate`,
    { method: "POST", body: JSON.stringify(input) },
  );
}
export type PublishedEditWorkspaceAllocationMutation = PublishedEditWorkspaceMutationInput & {
  operation: "create" | "update" | "delete"; entry_id?: number; section_id?: number; subject_id?: number;
  teacher_principal_id?: number; teacher_subject_assignment_id?: number; period_id?: number;
  day_of_week?: number; room?: string | null;
};
export function mutatePublishedEditWorkspaceAllocation(workspaceID: string, input: PublishedEditWorkspaceAllocationMutation) {
  return api<{ status: "success"; allocation: unknown; content_revision: number }>(
    `/school/timetable/edit-workspaces/${encodeURIComponent(workspaceID)}/allocations/mutate`,
    { method: "POST", body: JSON.stringify(input) },
  );
}
