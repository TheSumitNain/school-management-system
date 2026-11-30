export const STAFF_LEAVE_TYPES = [
  { code: "CL", name: "Casual Leave" },
  { code: "SL", name: "Sick / Medical Leave" },
  { code: "EL", name: "Earned Leave" },
  { code: "SCL", name: "Special Casual Leave" },
  { code: "CO", name: "Compensatory Off" },
  { code: "ML", name: "Maternity Leave" },
  { code: "PL", name: "Paternity Leave" },
  { code: "CCL", name: "Child Care Leave" },
  { code: "DL", name: "Duty Leave" },
  { code: "OL", name: "Other Leave" },
] as const;

export type StaffLeaveTypeCode = typeof STAFF_LEAVE_TYPES[number]["code"];
