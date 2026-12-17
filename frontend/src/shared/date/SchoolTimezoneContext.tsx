import { createContext, useContext, type PropsWithChildren } from "react";

export type SchoolTimezoneContextValue = {
  schoolId: number | null;
  timeZone: string | null;
  configured: boolean;
};

const SchoolTimezoneContext = createContext<SchoolTimezoneContextValue>({
  schoolId: null,
  timeZone: null,
  configured: false,
});

type SchoolTimezoneProviderProps = PropsWithChildren<SchoolTimezoneContextValue>;

export function SchoolTimezoneProvider({
  schoolId,
  timeZone,
  configured,
  children,
}: SchoolTimezoneProviderProps) {
  // Never fall back to browser, machine, or fixed IST time when tenant
  // configuration is unresolved. Consumers must explicitly handle false.
  const value: SchoolTimezoneContextValue = {
    schoolId,
    timeZone: configured ? timeZone : null,
    configured: configured && Boolean(timeZone),
  };
  return <SchoolTimezoneContext.Provider value={value}>{children}</SchoolTimezoneContext.Provider>;
}

export function useSchoolTimezone() {
  return useContext(SchoolTimezoneContext);
}
