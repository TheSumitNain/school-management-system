import { useEffect, useState, type FormEvent } from "react";
import { Modal } from "../../../shared/components/Modal";
import { Select } from "../../../shared/components/Select";
import { FieldLabel } from "../../../shared/components/FieldLabel";
import { notifyToast } from "../../../shared/notifications";
import { useDebouncedValue } from "../../../shared/hooks/useDebouncedValue";
import type { StudentLocation, StudentProfile } from "../api";
import {
  useCreateSchoolStudentLocationMutation,
  useDeactivateSchoolStudentLocationMutation,
  useSaveSchoolStudentAddressMutation,
  useSaveSchoolStudentContactDetailsMutation,
  useSchoolStudentAddressesQuery,
  useSchoolStudentContactDetailsQuery,
  useSchoolStudentLocationsQuery,
} from "../queries";

type AddressType = "current" | "permanent";

type Props = {
  student: StudentProfile;
  canUpdate: boolean;
  onClose: () => void;
};

function studentContactEmailFieldError(error: unknown): string | undefined {
  if (!error || typeof error !== "object" || !("fieldErrors" in error)) return undefined;
  const fieldErrors = (error as { fieldErrors?: unknown }).fieldErrors;
  if (!fieldErrors || typeof fieldErrors !== "object") return undefined;
  const message = (fieldErrors as Record<string, unknown>).email_address;
  return typeof message === "string" ? message : undefined;
}

function textValue(value?: string | null) {
  return value ?? "";
}

export function StudentAddressSection({ student, canUpdate, onClose }: Props) {
  const [addressType, setAddressType] = useState<AddressType>("current");
  const [showContactDetails, setShowContactDetails] = useState(false);
  const [primaryPhone, setPrimaryPhone] = useState("");
  const [alternatePhone, setAlternatePhone] = useState("");
  const [emailAddress, setEmailAddress] = useState("");
  const [contactErrors, setContactErrors] = useState<{ primaryPhone?: string; alternatePhone?: string; emailAddress?: string }>({});
  const [line1, setLine1] = useState("");
  const [line2, setLine2] = useState("");
  const [areaMohalla, setAreaMohalla] = useState("");
  const [landmark, setLandmark] = useState("");
  const [postalCode, setPostalCode] = useState("");
  const [sameAsCurrent, setSameAsCurrent] = useState(false);
  const [stateID, setStateID] = useState(0);
  const [districtID, setDistrictID] = useState(0);
  const [subdistrictID, setSubdistrictID] = useState(0);
  const [localityID, setLocalityID] = useState(0);
  const [stateSearch, setStateSearch] = useState("");
  const [districtSearch, setDistrictSearch] = useState("");
  const [subdistrictSearch, setSubdistrictSearch] = useState("");
  const [localitySearch, setLocalitySearch] = useState("");
  const debouncedStateSearch = useDebouncedValue(stateSearch.trim());
  const debouncedDistrictSearch = useDebouncedValue(districtSearch.trim());
  const debouncedSubdistrictSearch = useDebouncedValue(subdistrictSearch.trim());
  const debouncedLocalitySearch = useDebouncedValue(localitySearch.trim());
  const [showLocationCreator, setShowLocationCreator] = useState(false);
  const [pendingDeactivate, setPendingDeactivate] = useState<StudentLocation | null>(null);
  const [newLocationName, setNewLocationName] = useState("");
  const [newLocalityType, setNewLocalityType] = useState("village");
  const [countryCode, setCountryCode] = useState("IN");
  const [countryCodeError, setCountryCodeError] = useState("");
  const [fieldError, setFieldError] = useState("");
  const [addressErrors, setAddressErrors] = useState<{ line1?: string; line2?: string; areaMohalla?: string; landmark?: string; postalCode?: string }>({});
  const [newLocationNameError, setNewLocationNameError] = useState("");
  const [feedback, setFeedbackState] = useState<{ kind: "success" | "error"; message: string } | null>(null);
  const setFeedback = (next: typeof feedback) => {
    setFeedbackState(next?.kind === "error" ? next : null);
    if (next) notifyToast(next.kind === "success" && next.message.startsWith("No change to save") ? "info" : next.kind, next.message);
  };

  const addressesQuery = useSchoolStudentAddressesQuery(student.id, !showContactDetails);
  const contactQuery = useSchoolStudentContactDetailsQuery(student.id, showContactDetails);
  const addresses = addressesQuery.data?.addresses ?? [];
  const currentAddress = addresses.find(address => address.address_type === "current");
  const selectedAddress = addresses.find(address => address.address_type === addressType);
  // React Query may replace response objects during a background refetch.
  // Depend on persisted field values, not array/object identity, so an unchanged
  // server snapshot cannot erase an in-progress address draft.
  const selectedAddressSnapshot = JSON.stringify(selectedAddress ? {
    id: selectedAddress.id,
    address_line_1: selectedAddress.address_line_1,
    address_line_2: selectedAddress.address_line_2,
    area_mohalla: selectedAddress.area_mohalla,
    landmark: selectedAddress.landmark,
    postal_code: selectedAddress.postal_code,
    same_as_current: selectedAddress.same_as_current,
    state_location_id: selectedAddress.state_location_id,
    district_location_id: selectedAddress.district_location_id,
    subdistrict_location_id: selectedAddress.subdistrict_location_id,
    location_id: selectedAddress.location_id,
  } : null);
  const contactSnapshot = JSON.stringify(contactQuery.data?.contact_details ? {
    primary_phone: contactQuery.data.contact_details.primary_phone,
    alternate_phone: contactQuery.data.contact_details.alternate_phone,
    email_address: contactQuery.data.contact_details.email_address,
  } : null);
  const statesQuery = useSchoolStudentLocationsQuery({ level: "state", q: debouncedStateSearch }, !showContactDetails);
  const districtsQuery = useSchoolStudentLocationsQuery({ parentID: stateID || undefined, level: "district", q: debouncedDistrictSearch }, !showContactDetails && stateID > 0);
  const subdistrictsQuery = useSchoolStudentLocationsQuery({ parentID: districtID || undefined, level: "subdistrict", q: debouncedSubdistrictSearch }, !showContactDetails && districtID > 0);
  const localitiesQuery = useSchoolStudentLocationsQuery({ parentID: subdistrictID || undefined, level: "locality", q: debouncedLocalitySearch }, !showContactDetails && subdistrictID > 0);
  const saveAddress = useSaveSchoolStudentAddressMutation();
  const saveContact = useSaveSchoolStudentContactDetailsMutation();
  const createLocation = useCreateSchoolStudentLocationMutation();
  const deactivateLocation = useDeactivateSchoolStudentLocationMutation();

  useEffect(() => {
    if (showContactDetails) return;
    setLine1(textValue(selectedAddress?.address_line_1));
    setLine2(textValue(selectedAddress?.address_line_2));
    setAreaMohalla(textValue(selectedAddress?.area_mohalla));
    setLandmark(textValue(selectedAddress?.landmark));
    setPostalCode(textValue(selectedAddress?.postal_code));
    setSameAsCurrent(Boolean(selectedAddress?.same_as_current));
    setStateID(selectedAddress?.state_location_id ?? 0);
    setDistrictID(selectedAddress?.district_location_id ?? 0);
    setSubdistrictID(selectedAddress?.subdistrict_location_id ?? 0);
    setLocalityID(selectedAddress?.location_id ?? 0);
    setFieldError("");
    setAddressErrors({});
  }, [student.id, showContactDetails, addressType, selectedAddressSnapshot]);

  useEffect(() => {
    if (!showContactDetails) return;
    const details = contactQuery.data?.contact_details;
    setPrimaryPhone(textValue(details?.primary_phone));
    setAlternatePhone(textValue(details?.alternate_phone));
    setEmailAddress(textValue(details?.email_address));
  }, [student.id, showContactDetails, contactSnapshot]);

  useEffect(() => {
    setContactErrors({});
    setCountryCodeError("");
    setFieldError("");
    setAddressErrors({});
    setNewLocationNameError("");
    setFeedback(null);
    setShowLocationCreator(false);
    setPendingDeactivate(null);
    setNewLocationName("");
    setNewLocalityType("village");
    setStateSearch("");
    setDistrictSearch("");
    setSubdistrictSearch("");
    setLocalitySearch("");
  }, [student.id]);

  const states = statesQuery.data?.locations ?? [];
  const districts = districtsQuery.data?.locations ?? [];
  const subdistricts = subdistrictsQuery.data?.locations ?? [];
  const localities = localitiesQuery.data?.locations ?? [];
  // Keep an existing address path visible when a previously selected school
  // location has since been deactivated and is therefore absent from active options.
  const stateOptions = states.map(item => ({ value: String(item.id), label: item.name }));
  if (stateID > 0 && !states.some(item => item.id === stateID)) stateOptions.unshift({
    value: String(stateID), label: (selectedAddress?.state_location_name || "Previously saved state") + " · inactive",
  });
  const districtOptions = districts.map(item => ({ value: String(item.id), label: item.name }));
  if (districtID > 0 && !districts.some(item => item.id === districtID)) districtOptions.unshift({
    value: String(districtID), label: (selectedAddress?.district_location_name || "Previously saved district") + " · inactive",
  });
  const subdistrictOptions = subdistricts.map(item => ({ value: String(item.id), label: item.name }));
  if (subdistrictID > 0 && !subdistricts.some(item => item.id === subdistrictID)) subdistrictOptions.unshift({
    value: String(subdistrictID), label: (selectedAddress?.subdistrict_location_name || "Previously saved sub-district / tehsil") + " · inactive",
  });
  const localityOptions = localities.map(item => ({ value: String(item.id), label: item.name + (item.locality_type ? " · " + item.locality_type : "") }));
  if (localityID > 0 && !localities.some(item => item.id === localityID)) localityOptions.unshift({
    value: String(localityID), label: (selectedAddress?.location_name || "Previously saved village / city") + " · inactive",
  });
  const hasAnyLocation = stateID > 0 || districtID > 0 || subdistrictID > 0 || localityID > 0;
  const incompleteLocation = hasAnyLocation && !(stateID > 0 && districtID > 0 && subdistrictID > 0 && localityID > 0);
  const locationPathErrorMessage = "Complete State → District → Sub-District / Tehsil → Village / City, or clear the location selection.";
  const locationPathError = fieldError === locationPathErrorMessage ? fieldError : "";
  const canAddLocation = localityID === 0;
  const nextLocationLevel = !stateID ? "state" : !districtID ? "district" : !subdistrictID ? "subdistrict" : "locality";
  const nextLocationLabel = nextLocationLevel === "state" ? "State / UT" :
    nextLocationLevel === "district" ? "District" :
    nextLocationLevel === "subdistrict" ? "Sub-District / Tehsil" : "Village / City";
  const nextParentID = !stateID ? undefined : !districtID ? stateID : !subdistrictID ? districtID : subdistrictID;
  const selectedLocation = localityID ? localities.find(item => item.id === localityID) :
    subdistrictID ? subdistricts.find(item => item.id === subdistrictID) :
    districtID ? districts.find(item => item.id === districtID) :
    stateID ? states.find(item => item.id === stateID) : undefined;
  const busy = saveAddress.isPending || saveContact.isPending || createLocation.isPending || deactivateLocation.isPending;
  const savedContactDetails = contactQuery.data?.contact_details;
  const contactUnchanged = (savedContactDetails?.primary_phone ?? null) === (primaryPhone.trim() || null) &&
    (savedContactDetails?.alternate_phone ?? null) === (alternatePhone.trim() || null) &&
    (savedContactDetails?.email_address ?? null) === (emailAddress.trim() || null);
  const addressUnchanged = addressType === "permanent" && sameAsCurrent
    ? Boolean(selectedAddress?.same_as_current)
    : (selectedAddress?.address_line_1 ?? null) === (line1.trim() || null) &&
      (selectedAddress?.address_line_2 ?? null) === (line2.trim() || null) &&
      (selectedAddress?.area_mohalla ?? null) === (areaMohalla.trim() || null) &&
      (selectedAddress?.landmark ?? null) === (landmark.trim() || null) &&
      (selectedAddress?.postal_code ?? null) === (postalCode.trim() || null) &&
      (selectedAddress?.location_id ?? null) === (localityID || null) &&
      !selectedAddress?.same_as_current;

  function resetChildren(level: "state" | "district" | "subdistrict") {
    if (level === "state") {
      setDistrictID(0);
      setSubdistrictID(0);
      setLocalityID(0);
      setDistrictSearch("");
      setSubdistrictSearch("");
      setLocalitySearch("");
    } else if (level === "district") {
      setSubdistrictID(0);
      setLocalityID(0);
      setSubdistrictSearch("");
      setLocalitySearch("");
    } else {
      setLocalityID(0);
      setLocalitySearch("");
    }
    setFieldError("");
  }

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!canUpdate || addressesQuery.isLoading || addressesQuery.isError) return;
    setFieldError("");
    const errors: typeof addressErrors = {};
    if (!(addressType === "permanent" && sameAsCurrent)) {
      if (Array.from(line1.trim()).length > 200) errors.line1 = "House / street must be 200 characters or fewer.";
      if (Array.from(line2.trim()).length > 200) errors.line2 = "Address line 2 must be 200 characters or fewer.";
      if (Array.from(areaMohalla.trim()).length > 120) errors.areaMohalla = "Area / mohalla must be 120 characters or fewer.";
      if (Array.from(landmark.trim()).length > 120) errors.landmark = "Landmark must be 120 characters or fewer.";
      if (Array.from(postalCode.trim()).length > 20) errors.postalCode = "PIN / postal code must be 20 characters or fewer.";
    }
    setAddressErrors(errors);
    if (Object.keys(errors).length > 0) return;
    if (addressType === "permanent" && sameAsCurrent && !currentAddress) {
      setFieldError("Save the current address before using it as the permanent address.");
      return;
    }
    if (!(addressType === "permanent" && sameAsCurrent) && incompleteLocation) {
      setFieldError(locationPathErrorMessage);
      return;
    }
    const addressInput = sameAsCurrent && addressType === "permanent"
      ? { same_as_current: true as const }
      : {
          address_line_1: line1.trim() || null,
          address_line_2: line2.trim() || null,
          area_mohalla: areaMohalla.trim() || null,
          landmark: landmark.trim() || null,
          postal_code: postalCode.trim() || null,
          location_id: localityID || null,
          same_as_current: false as const,
        };
    const unchanged = addressInput.same_as_current
      ? Boolean(selectedAddress?.same_as_current)
      : (selectedAddress?.address_line_1 ?? null) === addressInput.address_line_1 &&
        (selectedAddress?.address_line_2 ?? null) === addressInput.address_line_2 &&
        (selectedAddress?.area_mohalla ?? null) === addressInput.area_mohalla &&
        (selectedAddress?.landmark ?? null) === addressInput.landmark &&
        (selectedAddress?.postal_code ?? null) === addressInput.postal_code &&
        (selectedAddress?.location_id ?? null) === addressInput.location_id &&
        !selectedAddress?.same_as_current;
    if (unchanged) {
      setFeedback({ kind: "success", message: "No change to save." });
      return;
    }
    try {
      await saveAddress.mutateAsync({
        studentID: student.id,
        addressType,
        input: addressInput,
      });
      setFeedback({ kind: "success", message: addressType === "current" ? "Current address saved." : "Permanent address saved." });
    } catch (error) {
      setFeedback({ kind: "error", message: error instanceof Error ? error.message : "Address could not be saved." });
    }
  }

  async function submitContact(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!canUpdate || contactQuery.isLoading || contactQuery.isError) return;
    const errors: { primaryPhone?: string; alternatePhone?: string; emailAddress?: string } = {};
    const normalizePhone = (value: string) => value.replace(/[\s()-]/g, "");
    const primaryPhoneValue = primaryPhone.trim();
    const alternatePhoneValue = alternatePhone.trim();
    if (primaryPhoneValue.length > 30) errors.primaryPhone = "Phone number must be 30 characters or fewer.";
    else if (primaryPhoneValue && !/^\+?[0-9]{10,15}$/.test(normalizePhone(primaryPhoneValue))) errors.primaryPhone = "Enter a valid phone number with 10–15 digits; an optional + country prefix is allowed.";
    if (alternatePhoneValue.length > 30) errors.alternatePhone = "Alternate phone number must be 30 characters or fewer.";
    else if (alternatePhoneValue && !/^\+?[0-9]{10,15}$/.test(normalizePhone(alternatePhoneValue))) errors.alternatePhone = "Enter a valid alternate phone number with 10–15 digits; an optional + country prefix is allowed.";
    const emailInput = event.currentTarget.elements.namedItem("student_email_address") as HTMLInputElement | null;
    if (Array.from(emailAddress.trim()).length > 254) {
      errors.emailAddress = "Email address must be 254 characters or fewer.";
    } else if (emailAddress.trim() && emailInput && !emailInput.checkValidity()) {
      errors.emailAddress = "Enter a valid email address.";
    }
    setContactErrors(errors);
    if (Object.keys(errors).length > 0) return;
    const contactInput = {
      primary_phone: primaryPhone.trim() || null,
      alternate_phone: alternatePhone.trim() || null,
      email_address: emailAddress.trim() || null,
    };
    const savedContact = contactQuery.data?.contact_details;
    const unchanged = (savedContact?.primary_phone ?? null) === contactInput.primary_phone &&
      (savedContact?.alternate_phone ?? null) === contactInput.alternate_phone &&
      (savedContact?.email_address ?? null) === contactInput.email_address;
    if (unchanged) {
      setFeedback({ kind: "success", message: "No change to save." });
      return;
    }
    try {
      await saveContact.mutateAsync({
        studentID: student.id,
        input: contactInput,
      });
      setFeedback({ kind: "success", message: "Student contact details saved." });
    } catch (error) {
      const emailError = studentContactEmailFieldError(error);
      if (emailError) {
        setContactErrors(current => ({ ...current, emailAddress: emailError }));
        notifyToast("error", emailError);
        setFeedback(null);
      } else {
        setFeedback({ kind: "error", message: error instanceof Error ? error.message : "Contact details could not be saved." });
      }
    }
  }

  async function confirmDeactivateLocation() {
    if (!canUpdate || !pendingDeactivate) return;
    try {
      await deactivateLocation.mutateAsync(pendingDeactivate.id);
      const deactivated = pendingDeactivate;
      setPendingDeactivate(null);
      if (deactivated.level === "state") {
        setStateID(0);
        resetChildren("state");
      } else if (deactivated.level === "district") {
        setDistrictID(0);
        resetChildren("district");
      } else if (deactivated.level === "subdistrict") {
        setSubdistrictID(0);
        resetChildren("subdistrict");
      } else if (deactivated.level === "locality" && selectedAddress?.location_id !== deactivated.id) {
        setLocalityID(0);
      }
      setFeedback({ kind: "success", message: deactivated.name + " was deactivated. Existing address records are retained." });
    } catch (error) {
      setFeedback({ kind: "error", message: error instanceof Error ? error.message : "Location could not be deactivated." });
    }
  }

  async function addLocation() {
    if (!canUpdate) return;
    setFieldError("");
    if (!newLocationName.trim()) {
      setNewLocationNameError("Enter the new location name.");
      return;
    }
    if (Array.from(newLocationName.trim()).length > 120) {
      setNewLocationNameError("Location name must be 120 characters or fewer.");
      return;
    }
    setNewLocationNameError("");
    const normalizedCountryCode = countryCode.trim().toUpperCase();
    if (nextLocationLevel === "state" && !/^[A-Z]{2}$/.test(normalizedCountryCode)) {
      setCountryCodeError("Enter a valid two-letter ISO country code, such as IN.");
      return;
    }
    setCountryCodeError("");
    try {
      const result = await createLocation.mutateAsync({
        parent_id: nextParentID ?? null,
        country_code: nextLocationLevel === "state" ? normalizedCountryCode : undefined,
        level: nextLocationLevel,
        name: newLocationName.trim(),
        locality_type: nextLocationLevel === "locality" ? newLocalityType : null,
      }) as { location?: { id: number } };
      const id = result.location?.id;
      if (!id) throw new Error("The new location was not returned by the server.");
      if (nextLocationLevel === "state") {
        setStateID(id);
        resetChildren("state");
      } else if (nextLocationLevel === "district") {
        setDistrictID(id);
        resetChildren("district");
      } else if (nextLocationLevel === "subdistrict") {
        setSubdistrictID(id);
        resetChildren("subdistrict");
      } else {
        setLocalityID(id);
      }
      setNewLocationName("");
      setShowLocationCreator(false);
      setFeedback({ kind: "success", message: nextLocationLabel + " added to this school's location list." });
    } catch (error) {
      setFeedback({ kind: "error", message: error instanceof Error ? error.message : "Location could not be added." });
    }
  }

  return (
    <Modal
      open
      title="Address & Communication"
      description={student.full_name + " · Current and permanent addresses are saved independently."}
      onClose={onClose}
      closeDisabled={busy}
    >
      {!showContactDetails && addressesQuery.isLoading && <p className="student-address-note">Loading saved address details…</p>}{!showContactDetails && addressesQuery.isError && <div className="student-feedback error" role="alert"><p>{addressesQuery.error.message}</p><button type="button" className="student-secondary" onClick={() => void addressesQuery.refetch()} disabled={addressesQuery.isFetching}>Retry loading addresses</button></div>}
      <div className="student-address-tabs" role="group" aria-label="Student profile section">
        <button type="button" className={!showContactDetails && addressType === "current" ? "active" : ""} aria-pressed={!showContactDetails && addressType === "current"} onClick={() => { setShowContactDetails(false); setAddressType("current"); setFeedback(null); }}>Current address</button>
        <button type="button" className={!showContactDetails && addressType === "permanent" ? "active" : ""} aria-pressed={!showContactDetails && addressType === "permanent"} onClick={() => { setShowContactDetails(false); setAddressType("permanent"); setFeedback(null); }}>Permanent address</button>
        <button type="button" className={showContactDetails ? "active" : ""} aria-pressed={showContactDetails} onClick={() => { setShowContactDetails(true); setFeedback(null); setContactErrors({}); }}>Contact details</button>
      </div>
      {showContactDetails ? (
        <form className="student-address-form" onSubmit={submitContact} noValidate>
          {contactQuery.isLoading && <p className="student-address-note">Loading contact details…</p>}
          {contactQuery.isError && <div className="student-feedback error" role="alert"><p>{contactQuery.error.message}</p><button type="button" className="student-secondary" onClick={() => void contactQuery.refetch()} disabled={contactQuery.isFetching}>Retry loading contact details</button></div>}
          <div className="student-address-grid">
            <label><FieldLabel label="Primary phone" hint="Optional. Include the area or country code when needed. Maximum 30 characters." /><input disabled={!canUpdate || contactQuery.isLoading || contactQuery.isError || busy} value={primaryPhone} aria-invalid={Boolean(contactErrors.primaryPhone)} aria-describedby={contactErrors.primaryPhone ? "student-primary-phone-error" : undefined} onChange={event => { setPrimaryPhone(event.target.value); setContactErrors(current => ({ ...current, primaryPhone: undefined })); }} placeholder="Primary contact number"/>{contactErrors.primaryPhone && <small id="student-primary-phone-error" className="app-field-error" role="alert">{contactErrors.primaryPhone}</small>}</label>
            <label><FieldLabel label="Alternate phone" hint="Optional secondary contact number. Maximum 30 characters." /><input disabled={!canUpdate || contactQuery.isLoading || contactQuery.isError || busy} value={alternatePhone} aria-invalid={Boolean(contactErrors.alternatePhone)} aria-describedby={contactErrors.alternatePhone ? "student-alternate-phone-error" : undefined} onChange={event => { setAlternatePhone(event.target.value); setContactErrors(current => ({ ...current, alternatePhone: undefined })); }} placeholder="Alternate contact number"/>{contactErrors.alternatePhone && <small id="student-alternate-phone-error" className="app-field-error" role="alert">{contactErrors.alternatePhone}</small>}</label>
            <label><FieldLabel label="Email address" hint="Optional. Enter a valid email address. Maximum 254 characters." /><input name="student_email_address" disabled={!canUpdate || contactQuery.isLoading || contactQuery.isError || busy} type="email" value={emailAddress} aria-invalid={Boolean(contactErrors.emailAddress)} aria-describedby={contactErrors.emailAddress ? "student-contact-email-error" : undefined} onChange={event => { setEmailAddress(event.target.value); setContactErrors(current => ({ ...current, emailAddress: undefined })); }} placeholder="student@example.com"/>{contactErrors.emailAddress && <small id="student-contact-email-error" className="app-field-error" role="alert">{contactErrors.emailAddress}</small>}</label>
          </div>
          {!canUpdate && <p className="student-address-note">View-only access. Student update permission is required to edit contact details.</p>}
          <div className="app-modal-actions">
            <button type="button" className="app-modal-cancel" onClick={onClose} disabled={busy}>Close</button>
            {canUpdate && <button className="primary" disabled={busy || contactQuery.isLoading || contactQuery.isError || contactUnchanged}>{saveContact.isPending ? "Saving…" : "Save contact details"}</button>}
          </div>
        </form>
      ) : (
      <form className="student-address-form" onSubmit={submit} noValidate>
        {addressType === "permanent" && (
          <label className="student-address-same">
            <input type="checkbox" checked={sameAsCurrent} disabled={!canUpdate || !currentAddress || addressesQuery.isLoading || addressesQuery.isError || busy} onChange={event => { setSameAsCurrent(event.target.checked); setFieldError(""); setAddressErrors({}); }} />
            <FieldLabel label="Permanent address is same as current address" hint="Optional. Turn this on only when the permanent address is exactly the same as the current address. Save the current address first." />
          </label>
        )}
        {sameAsCurrent && addressType === "permanent" ? (
          <p className="student-address-note">The permanent address will use the current address. No duplicate address details are stored.</p>
        ) : (
          <>
            <div className="student-address-grid">
              <label><FieldLabel label="House / street" hint="Optional. Enter house number, street or building. Maximum 200 characters." /><input disabled={!canUpdate || addressesQuery.isLoading || addressesQuery.isError || busy} value={line1} aria-invalid={Boolean(addressErrors.line1)} aria-describedby={addressErrors.line1 ? "student-address-line1-error" : undefined} onChange={event => { setLine1(event.target.value); setAddressErrors(current => ({...current,line1:undefined})); }} placeholder="House number, street or building"/>{addressErrors.line1 && <small id="student-address-line1-error" className="app-field-error" role="alert">{addressErrors.line1}</small>}</label>
              <label><FieldLabel label="Address line 2" hint="Optional. Apartment, floor or other additional address details. Maximum 200 characters." /><input disabled={!canUpdate || addressesQuery.isLoading || addressesQuery.isError || busy} value={line2} aria-invalid={Boolean(addressErrors.line2)} aria-describedby={addressErrors.line2 ? "student-address-line2-error" : undefined} onChange={event => { setLine2(event.target.value); setAddressErrors(current => ({...current,line2:undefined})); }} placeholder="Apartment, floor or additional details"/>{addressErrors.line2 && <small id="student-address-line2-error" className="app-field-error" role="alert">{addressErrors.line2}</small>}</label>
              <label><FieldLabel label="Area / mohalla" hint="Optional local area or mohalla name. Maximum 120 characters." /><input disabled={!canUpdate || addressesQuery.isLoading || addressesQuery.isError || busy} value={areaMohalla} aria-invalid={Boolean(addressErrors.areaMohalla)} aria-describedby={addressErrors.areaMohalla ? "student-address-area-error" : undefined} onChange={event => { setAreaMohalla(event.target.value); setAddressErrors(current => ({...current,areaMohalla:undefined})); }} placeholder="Local area or mohalla"/>{addressErrors.areaMohalla && <small id="student-address-area-error" className="app-field-error" role="alert">{addressErrors.areaMohalla}</small>}</label>
              <label><FieldLabel label="Landmark" hint="Optional nearby landmark. Maximum 120 characters." /><input disabled={!canUpdate || addressesQuery.isLoading || addressesQuery.isError || busy} value={landmark} aria-invalid={Boolean(addressErrors.landmark)} aria-describedby={addressErrors.landmark ? "student-address-landmark-error" : undefined} onChange={event => { setLandmark(event.target.value); setAddressErrors(current => ({...current,landmark:undefined})); }} placeholder="Nearby landmark"/>{addressErrors.landmark && <small id="student-address-landmark-error" className="app-field-error" role="alert">{addressErrors.landmark}</small>}</label>
              <label><FieldLabel label="PIN / postal code" hint="Optional postal PIN/code. Enter the code used for this address; maximum 20 characters." /><input disabled={!canUpdate || addressesQuery.isLoading || addressesQuery.isError || busy} value={postalCode} aria-invalid={Boolean(addressErrors.postalCode)} aria-describedby={addressErrors.postalCode ? "student-address-postal-error" : undefined} onChange={event => { setPostalCode(event.target.value); setAddressErrors(current => ({...current,postalCode:undefined})); }} placeholder="PIN or postal code"/>{addressErrors.postalCode && <small id="student-address-postal-error" className="app-field-error" role="alert">{addressErrors.postalCode}</small>}</label>
            </div>
            <section className="student-location-section" aria-label="Location hierarchy">
              <h3>Location</h3>
              <p>Choose the full location path. If the exact village or city is unknown, leave all four selectors blank and use the address text fields.</p>
              <div className="student-location-grid">
                <div className="student-location-field"><FieldLabel label="State / UT" hint="Optional. Choose a State or Union Territory. If you select any location level, complete the full State/UT → District → Sub-District/Tehsil → Village/City path." /><input disabled={!canUpdate || addressesQuery.isLoading || addressesQuery.isError || busy || statesQuery.isLoading || statesQuery.isError} value={stateSearch} maxLength={100} onChange={event => setStateSearch(event.target.value)} aria-label="Search States / UTs" placeholder="Search States / UTs"/>{statesQuery.isLoading && <small>Loading states…</small>}
                  <Select ariaLabel="State or Union Territory" value={String(stateID || "")} invalid={Boolean(locationPathError && !stateID)} describedBy={locationPathError && !stateID ? "student-location-path-error" : undefined} disabled={!canUpdate || addressesQuery.isLoading || addressesQuery.isError || busy || statesQuery.isLoading || statesQuery.isError} onChange={value => { setStateID(Number(value)); resetChildren("state"); }} placeholder="Select State / UT" options={stateOptions}/>{locationPathError && !stateID && <small id="student-location-path-error" className="app-field-error" role="alert">{locationPathError}</small>}</div>
                <div className="student-location-field"><FieldLabel label="District" hint="Optional. Choose a district within the selected state." /><input disabled={!canUpdate || addressesQuery.isLoading || addressesQuery.isError || busy || !stateID || districtsQuery.isLoading || districtsQuery.isError} value={districtSearch} maxLength={100} onChange={event => setDistrictSearch(event.target.value)} aria-label="Search districts" placeholder="Search districts"/>{districtsQuery.isLoading && <small>Loading districts…</small>}
                  <Select ariaLabel="District" value={String(districtID || "")} invalid={Boolean(locationPathError && stateID > 0 && !districtID)} describedBy={locationPathError && stateID > 0 && !districtID ? "student-location-path-error" : undefined} disabled={!canUpdate || addressesQuery.isLoading || addressesQuery.isError || busy || !stateID || districtsQuery.isLoading || districtsQuery.isError} onChange={value => { setDistrictID(Number(value)); resetChildren("district"); }} placeholder="Select district" options={districtOptions}/>{locationPathError && stateID > 0 && !districtID && <small id="student-location-path-error" className="app-field-error" role="alert">{locationPathError}</small>}{stateID > 0 && !districtsQuery.isLoading && !districtsQuery.isError && districts.length === 0 && <small className="student-location-reference-empty" role="status">No district reference data is available for this State / UT yet. Use “Add missing district” to add one for this school.</small>}</div>
                <div className="student-location-field"><FieldLabel label="Sub-District / Tehsil" hint="Optional. Choose the revenue sub-district (commonly called a tehsil) within the selected district. A Development Block is a separate administrative unit and is not substituted here." /><input disabled={!canUpdate || addressesQuery.isLoading || addressesQuery.isError || busy || !districtID || subdistrictsQuery.isLoading || subdistrictsQuery.isError} value={subdistrictSearch} maxLength={100} onChange={event => setSubdistrictSearch(event.target.value)} aria-label="Search sub-districts / tehsils" placeholder="Search sub-districts / tehsils"/>{subdistrictsQuery.isLoading && <small>Loading sub-districts / tehsils…</small>}
                  <Select ariaLabel="Sub-District or Tehsil" value={String(subdistrictID || "")} invalid={Boolean(locationPathError && districtID > 0 && !subdistrictID)} describedBy={locationPathError && districtID > 0 && !subdistrictID ? "student-location-path-error" : undefined} disabled={!canUpdate || addressesQuery.isLoading || addressesQuery.isError || busy || !districtID || subdistrictsQuery.isLoading || subdistrictsQuery.isError} onChange={value => { setSubdistrictID(Number(value)); resetChildren("subdistrict"); }} placeholder="Select sub-district / tehsil" options={subdistrictOptions}/>{locationPathError && districtID > 0 && !subdistrictID && <small id="student-location-path-error" className="app-field-error" role="alert">{locationPathError}</small>}{districtID > 0 && !subdistrictsQuery.isLoading && !subdistrictsQuery.isError && subdistricts.length === 0 && <small className="student-location-reference-empty" role="status">No sub-district / tehsil reference data is available yet. Use “Add missing sub-district / tehsil” to add one for this school.</small>}</div>
                <div className="student-location-field"><FieldLabel label="Village / City" hint="Optional. Choose the village or city locality within the selected sub-district / tehsil." /><input disabled={!canUpdate || addressesQuery.isLoading || addressesQuery.isError || busy || !subdistrictID || localitiesQuery.isLoading || localitiesQuery.isError} value={localitySearch} maxLength={100} onChange={event => setLocalitySearch(event.target.value)} aria-label="Search villages / cities" placeholder="Search villages / cities"/>{localitiesQuery.isLoading && <small>Loading villages / cities…</small>}
                  <Select ariaLabel="Village or City" value={String(localityID || "")} invalid={Boolean(locationPathError && subdistrictID > 0 && !localityID)} describedBy={locationPathError && subdistrictID > 0 && !localityID ? "student-location-path-error" : undefined} disabled={!canUpdate || addressesQuery.isLoading || addressesQuery.isError || busy || !subdistrictID || localitiesQuery.isLoading || localitiesQuery.isError} onChange={value => { setLocalityID(Number(value)); setFieldError(""); }} placeholder="Select village / city" options={localityOptions}/>{locationPathError && subdistrictID > 0 && !localityID && <small id="student-location-path-error" className="app-field-error" role="alert">{locationPathError}</small>}{subdistrictID > 0 && !localitiesQuery.isLoading && !localitiesQuery.isError && localities.length === 0 && <small className="student-location-reference-empty" role="status">No Village / City reference data is available yet. Use “Add missing village / city” to add one for this school.</small>}</div>
              </div>
              {selectedAddress?.location_name && <p className="student-address-note">Saved locality: {selectedAddress.location_name}{localityID > 0 && !localities.some(item => item.id === localityID) ? " (not in the active location list)" : ""}.</p>}
              {fieldError && !locationPathError && <small className="app-field-error" role="alert">{fieldError}</small>}
              {canUpdate && canAddLocation && <button type="button" className="student-link-button" onClick={() => { setShowLocationCreator(value => !value); setFieldError(""); setNewLocationNameError(""); }}>Add missing {nextLocationLabel.toLowerCase()}</button>}
              {canUpdate && hasAnyLocation && <button type="button" className="student-link-button" onClick={() => { setStateID(0); resetChildren("state"); }}>Clear location selection</button>}
              {canUpdate && selectedLocation?.school_id && <button type="button" className="student-link-button" onClick={() => setPendingDeactivate(selectedLocation)}>Deactivate selected school location</button>}
              {pendingDeactivate && <div className="student-location-confirm" role="alertdialog" aria-label="Confirm location deactivation">
                <p>Deactivate <strong>{pendingDeactivate.name}</strong>? It will disappear from new selections. Existing student addresses will keep their saved location.</p>
                <div><button type="button" className="app-modal-cancel" onClick={() => setPendingDeactivate(null)} disabled={busy}>Cancel</button><button type="button" className="secondary" onClick={() => void confirmDeactivateLocation()} disabled={busy}>{deactivateLocation.isPending ? "Deactivating…" : "Confirm deactivation"}</button></div>
              </div>}
              {(statesQuery.isError || districtsQuery.isError || subdistrictsQuery.isError || localitiesQuery.isError) && <div className="student-feedback error" role="alert"><p>Location options could not be loaded.</p><button type="button" className="student-secondary" onClick={() => { void statesQuery.refetch(); if (stateID) void districtsQuery.refetch(); if (districtID) void subdistrictsQuery.refetch(); if (subdistrictID) void localitiesQuery.refetch(); }}>Retry location loading</button></div>}
              {!statesQuery.isLoading && !statesQuery.isError && states.length === 0 && <p className="student-location-empty-state" role="status"><strong>No State / UT options are configured.</strong> Add the missing State / UT to this school’s location list, or load the approved reference catalogue.</p>}
              {showLocationCreator && canUpdate && canAddLocation && (
                <div className="student-location-create">
                  <strong>Add {nextLocationLabel.toLowerCase()} for this school</strong>
                  <label><FieldLabel label="Location name" required hint="Enter the official name of the missing state, district, sub-district/tehsil or village/city. Maximum 120 characters." /><input disabled={!canUpdate || addressesQuery.isLoading || addressesQuery.isError || busy} value={newLocationName} aria-invalid={Boolean(newLocationNameError)} aria-describedby={newLocationNameError ? "student-location-name-error" : undefined} onChange={event => { setNewLocationName(event.target.value); setNewLocationNameError(""); }} placeholder={"Enter " + nextLocationLabel.toLowerCase()}/>{newLocationNameError && <small id="student-location-name-error" className="app-field-error" role="alert">{newLocationNameError}</small>}</label>
                  {nextLocationLevel === "state" && <label><FieldLabel label="Country code" required hint="Use a two-letter uppercase country code. India is IN." /><input disabled={!canUpdate || addressesQuery.isLoading || addressesQuery.isError || busy} value={countryCode} maxLength={2} aria-invalid={Boolean(countryCodeError)} aria-describedby={countryCodeError ? "student-country-code-error" : undefined} onChange={event => { setCountryCode(event.target.value.toUpperCase()); setCountryCodeError(""); }} placeholder="IN"/>{countryCodeError && <small id="student-country-code-error" className="app-field-error" role="alert">{countryCodeError}</small>}</label>}
                  {nextLocationLevel === "locality" && <label><FieldLabel label="Locality type" required hint="Choose whether the locality is a village, city, town or other." /><Select ariaLabel="Locality type" value={newLocalityType} disabled={!canUpdate || addressesQuery.isLoading || addressesQuery.isError || busy} onChange={setNewLocalityType} options={[{value:"village",label:"Village"},{value:"city",label:"City"},{value:"town",label:"Town"},{value:"other",label:"Other"}]}/></label>}
                  <button type="button" className="secondary" disabled={createLocation.isPending} onClick={() => void addLocation()}>{createLocation.isPending ? "Adding…" : "Add location"}</button>
                </div>
              )}
            </section>
          </>
        )}
        {!canUpdate && <p className="student-address-note">View-only access. Student update permission is required to edit addresses or add locations.</p>}
        <div className="app-modal-actions">
          <button type="button" className="app-modal-cancel" onClick={onClose} disabled={busy}>Close</button>
          {canUpdate && <button className="primary" disabled={busy || addressesQuery.isLoading || addressesQuery.isError || addressUnchanged}>{saveAddress.isPending ? "Saving…" : "Save address"}</button>}
        </div>
      </form>
      )}
    </Modal>
  );
}
