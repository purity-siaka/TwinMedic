"use client";

import {
  Activity, ArrowRight, CalendarDays, Check,
  FileText, LayoutDashboard, LogOut, Menu, MoreHorizontal, Pencil, Plus, Search,
  ShieldCheck, Stethoscope, Trash2, UserRound, Users, WalletCards, X,
} from "lucide-react";
import { type FormEvent, type ReactNode, useCallback, useEffect, useMemo, useState } from "react";

type User = { id: number; name: string; email: string; role: string };
type Patient = {
  id: number; medicalRecordNo: string; firstName: string; lastName: string;
  dateOfBirth?: string | null; gender?: string; phone?: string; email?: string; address?: string;
};
type Staff = User;
type Appointment = {
  id: number; patientId: number; patient?: Patient; clinicianId?: number | null;
  clinician?: Staff | null; startsAt: string; durationMinutes: number; reason: string; status: string;
};
type Invoice = {
  id: number; patientId: number; patient?: Patient; description: string;
  amountCents: number; status: string; dueDate: string;
};
type Dashboard = {
  patients: number; staff: number; todayAppointments: number; pendingInvoices: number;
  outstandingCents: number; upcomingAppointments: Appointment[];
};
type Section = "Overview" | "Patients" | "Appointments" | "Billing" | "Staff";
type Modal = "patient" | "appointment" | "invoice" | "staff" | null;
type RecordValue = Patient | Appointment | Invoice;
const BILLING_CURRENCY = process.env.NEXT_PUBLIC_CURRENCY ?? "USD";

const navigation: { name: Section; icon: typeof LayoutDashboard; group: string }[] = [
  { name: "Overview", icon: LayoutDashboard, group: "Workspace" },
  { name: "Patients", icon: Users, group: "Workspace" },
  { name: "Appointments", icon: CalendarDays, group: "Workspace" },
  { name: "Billing", icon: WalletCards, group: "Workspace" },
  { name: "Staff", icon: Stethoscope, group: "Administration" },
];

async function api<T>(path: string, init?: RequestInit): Promise<T> {
  const response = await fetch(path, {
    ...init,
    credentials: "same-origin",
    headers: { "Content-Type": "application/json", ...init?.headers },
  });
  if (!response.ok) {
    const body = await response.json().catch(() => null) as { error?: string } | null;
    throw new Error(body?.error || `Request failed (${response.status})`);
  }
  if (response.status === 204) return undefined as T;
  return response.json() as Promise<T>;
}

function dateOnlyLabel(value?: string | null) {
  if (!value) return "—";
  const [year, month, day] = value.slice(0, 10).split("-").map(Number);
  if (!year || !month || !day) return "—";
  return new Date(year, month - 1, day).toLocaleDateString(undefined, { month: "short", day: "numeric", year: "numeric" });
}

function fullName(person?: Patient | Staff | null) {
  if (!person) return "Unassigned";
  return "firstName" in person ? `${person.firstName} ${person.lastName}` : person.name;
}

function dateLabel(value?: string | null) {
  if (!value) return "—";
  const date = new Date(value);
  return Number.isNaN(date.getTime()) ? "—" : date.toLocaleDateString(undefined, { month: "short", day: "numeric", year: "numeric" });
}

function timeLabel(value: string) {
  return new Date(value).toLocaleTimeString(undefined, { hour: "numeric", minute: "2-digit" });
}

function money(cents: number) {
  return new Intl.NumberFormat(undefined, { style: "currency", currency: BILLING_CURRENCY, maximumFractionDigits: 2 }).format(cents / 100);
}

function initials(name: string) {
  return name.split(/\s+/).slice(0, 2).map((part) => part[0] ?? "").join("").toUpperCase();
}

function PatientName({ patient }: { patient?: Patient | Staff }) {
  const name = fullName(patient);
  return <div className="patient-cell"><span className="avatar">{initials(name)}</span><strong>{name}</strong></div>;
}

function Status({ value }: { value: string }) {
  return <span className={`status-pill status-${value}`}><span>●</span>{value.replace("_", " ")}</span>;
}

export default function Home() {
  const [user, setUser] = useState<User | null>(null);
  const [ready, setReady] = useState(false);
  const [section, setSection] = useState<Section>("Overview");
  const [dashboard, setDashboard] = useState<Dashboard | null>(null);
  const [patients, setPatients] = useState<Patient[]>([]);
  const [appointments, setAppointments] = useState<Appointment[]>([]);
  const [invoices, setInvoices] = useState<Invoice[]>([]);
  const [staff, setStaff] = useState<Staff[]>([]);
  const [query, setQuery] = useState("");
  const [modal, setModal] = useState<Modal>(null);
  const [editing, setEditing] = useState<RecordValue | null>(null);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const [mobileOpen, setMobileOpen] = useState(false);

  const loadSection = useCallback(async (active: Section) => {
    if (active === "Overview") {
      const data = await api<Dashboard>("/api/dashboard");
      setDashboard(data);
    } else if (active === "Patients") {
      setPatients(await api<Patient[]>("/api/patients"));
    } else if (active === "Appointments") {
      setAppointments(await api<Appointment[]>("/api/appointments"));
      setPatients(await api<Patient[]>("/api/patients"));
      setStaff(await api<Staff[]>("/api/staff"));
    } else if (active === "Billing") {
      setInvoices(await api<Invoice[]>("/api/invoices"));
      setPatients(await api<Patient[]>("/api/patients"));
    } else {
      setStaff(await api<Staff[]>("/api/staff"));
    }
  }, []);

  useEffect(() => {
    api<User>("/api/auth/me")
      .then(setUser)
      .catch(() => setUser(null))
      .finally(() => setReady(true));
  }, []);

  useEffect(() => {
    if (!user) return;
    loadSection(section).catch((err: Error) => setError(err.message));
  }, [loadSection, section, user]);

  const filteredPatients = useMemo(() => {
    const term = query.trim().toLowerCase();
    return patients.filter((item) => !term || `${fullName(item)} ${item.medicalRecordNo} ${item.phone ?? ""} ${item.email ?? ""}`.toLowerCase().includes(term));
  }, [patients, query]);
  const filteredAppointments = useMemo(() => {
    const term = query.trim().toLowerCase();
    return appointments.filter((item) => !term || `${fullName(item.patient)} ${item.reason} ${item.status}`.toLowerCase().includes(term));
  }, [appointments, query]);
  const filteredInvoices = useMemo(() => {
    const term = query.trim().toLowerCase();
    return invoices.filter((item) => !term || `${fullName(item.patient)} ${item.description} ${item.status}`.toLowerCase().includes(term));
  }, [invoices, query]);

  async function signIn(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setBusy(true); setError("");
    const form = new FormData(event.currentTarget);
    try {
      const person = await api<User>("/api/auth/login", { method: "POST", body: JSON.stringify({ email: form.get("email"), password: form.get("password") }) });
      setUser(person);
    } catch (err) {
      setError((err as Error).message);
    } finally { setBusy(false); }
  }

  async function signOut() {
    try { await api("/api/auth/logout", { method: "POST" }); }
    catch (err) { setError((err as Error).message); return; }
    setUser(null); setDashboard(null);
  }

  function openModal(kind: Modal, record?: RecordValue) {
    setError(""); setEditing(record ?? null); setModal(kind);
  }

  async function newAppointment() {
    setError("");
    try {
      const [patientList, staffList] = await Promise.all([
        api<Patient[]>("/api/patients"),
        api<Staff[]>("/api/staff"),
      ]);
      setPatients(patientList);
      setStaff(staffList);
      openModal("appointment");
    } catch (err) {
      setError((err as Error).message);
    }
  }

  async function submitRecord(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!modal) return;
    setBusy(true); setError("");
    const form = new FormData(event.currentTarget);
    let path = "";
    let body: Record<string, unknown> = {};
    if (modal === "patient") {
      path = "/api/patients";
      body = {
        firstName: form.get("firstName"), lastName: form.get("lastName"),
        dateOfBirth: form.get("dateOfBirth") ? `${form.get("dateOfBirth")}T00:00:00.000Z` : null,
        gender: form.get("gender"), phone: form.get("phone"), email: form.get("email"), address: form.get("address"),
      };
    } else if (modal === "appointment") {
      path = "/api/appointments";
      body = {
        patientId: Number(form.get("patientId")), clinicianId: form.get("clinicianId") ? Number(form.get("clinicianId")) : null,
        startsAt: new Date(String(form.get("startsAt"))).toISOString(), durationMinutes: Number(form.get("durationMinutes")),
        reason: form.get("reason"), status: form.get("status"),
      };
    } else if (modal === "invoice") {
      path = "/api/invoices";
      body = {
        patientId: Number(form.get("patientId")), description: form.get("description"),
        amountCents: Math.round(Number(form.get("amount")) * 100), status: form.get("status"),
        dueDate: form.get("dueDate") ? `${form.get("dueDate")}T00:00:00.000Z` : new Date().toISOString(),
      };
    } else {
      path = "/api/staff";
      body = { name: form.get("name"), email: form.get("email"), role: form.get("role"), password: form.get("password") };
    }
    try {
      const id = editing && "id" in editing ? editing.id : undefined;
      await api(path + (id ? `/${id}` : ""), { method: id ? "PUT" : "POST", body: JSON.stringify(body) });
      setModal(null); setEditing(null); await loadSection(section);
    } catch (err) {
      setError((err as Error).message);
    } finally { setBusy(false); }
  }

  async function removePatient(patient: Patient) {
    if (!window.confirm(`Remove ${fullName(patient)} from the patient list?`)) return;
    try { await api(`/api/patients/${patient.id}`, { method: "DELETE" }); await loadSection("Patients"); }
    catch (err) { setError((err as Error).message); }
  }

  async function removeStaff(member: Staff) {
    if (!window.confirm(`Remove ${fullName(member)} from the staff list?`)) return;
    try { await api(`/api/staff/${member.id}`, { method: "DELETE" }); await loadSection("Staff"); }
    catch (err) { setError((err as Error).message); }
  }

  async function updateAppointmentStatus(item: Appointment, status: string) {
    try {
      await api(`/api/appointments/${item.id}`, { method: "PUT", body: JSON.stringify({
        patientId: item.patientId, clinicianId: item.clinicianId ?? null, startsAt: item.startsAt,
        durationMinutes: item.durationMinutes, reason: item.reason, status,
      }) });
      await loadSection("Appointments");
    } catch (err) { setError((err as Error).message); }
  }

  async function updateInvoiceStatus(item: Invoice, status: string) {
    try {
      await api(`/api/invoices/${item.id}`, { method: "PUT", body: JSON.stringify({
        patientId: item.patientId, description: item.description, amountCents: item.amountCents,
        status, dueDate: item.dueDate,
      }) });
      await loadSection("Billing");
    } catch (err) { setError((err as Error).message); }
  }

  if (!ready) return <div className="loading-screen">Loading Twin Gates Medical Services…</div>;
  if (!user) {
    return (
      <div className="login-screen">
        <aside className="login-aside">
          <div className="brand"><div className="brand-mark"><Activity size={21} /></div><div><div className="brand-title">Twin Gates</div><div className="brand-subtitle">Medical Services</div></div></div>
          <div className="login-copy"><h1>Better care starts with a well-run clinic.</h1><p>Your secure home for patient coordination, appointment scheduling and everyday clinic operations.</p></div>
          <div className="login-footnote">Twin Gates Medical Services · Staff portal</div>
        </aside>
        <main className="login-panel">
          <form className="login-form" onSubmit={signIn}>
            <div className="stat-icon" style={{ marginBottom: 21 }}><ShieldCheck size={18} /></div>
            <h2>Welcome back</h2><p>Sign in with your staff account to continue.</p>
            {error && <div className="form-error" style={{ marginBottom: 15 }}>{error}</div>}
            <div className="form-field"><label htmlFor="login-email">Work email</label><input id="login-email" name="email" type="email" autoComplete="username" required placeholder="you@twingates.com" /></div>
            <div className="form-field"><label htmlFor="login-password">Password</label><input id="login-password" name="password" type="password" autoComplete="current-password" required placeholder="Enter your password" /></div>
            <button className="btn-primary" type="submit" disabled={busy}>{busy ? "Signing in…" : "Sign in"}<ArrowRight size={15} /></button>
          </form>
        </main>
      </div>
    );
  }

  const roleCanManageStaff = user.role === "admin";
  const roleCanManageBilling = ["admin", "receptionist", "finance"].includes(user.role);
  const newAction: Modal = section === "Patients" ? "patient" : section === "Appointments" ? "appointment" : section === "Billing" ? "invoice" : section === "Staff" ? "staff" : "patient";
  const sectionDescription: Record<Section, string> = {
    Overview: "A clear picture of your clinic today.", Patients: "Securely manage patient demographics and contact records.",
    Appointments: "Keep your team's schedule organized and up to date.", Billing: "Create invoices and keep track of payments due.",
    Staff: "Manage your team and their workspace access.",
  };
  const today = new Date().toLocaleDateString(undefined, { weekday: "long", month: "long", day: "numeric" });

  return (
    <div className="app-shell">
      <aside className={`sidebar ${mobileOpen ? "open" : ""}`}>
        <div className="brand"><div className="brand-mark"><Activity size={21} /></div><div><div className="brand-title">Twin Gates</div><div className="brand-subtitle">Medical Services</div></div></div>
        <div className="nav-label">Workspace</div>
        {navigation.filter((item) => item.name !== "Staff" || roleCanManageStaff).map((item) => {
          const Icon = item.icon;
          if (item.name === "Staff") return <div key={item.name}><div className="nav-label" style={{ paddingTop: 21 }}>Administration</div><button className={`nav-button ${section === item.name ? "active" : ""}`} onClick={() => { setSection(item.name); setQuery(""); setMobileOpen(false); }}><Icon size={16} />{item.name}</button></div>;
          return <button key={item.name} className={`nav-button ${section === item.name ? "active" : ""}`} onClick={() => { setSection(item.name); setQuery(""); setMobileOpen(false); }}><Icon size={16} />{item.name}</button>;
        })}
        <div className="sidebar-bottom">
          <div className="clinic-card"><strong><span className="clinic-dot" />Clinic is open</strong><p>Operations are running smoothly.</p></div>
          <div className="profile-row"><span className="avatar">{initials(user.name)}</span><div className="profile-info"><strong>{user.name}</strong><span>{user.role}</span></div><button className="icon-button" title="Sign out" onClick={signOut}><LogOut size={15} /></button></div>
        </div>
      </aside>
      <main className="main-area">
        <header className="topbar">
          <div style={{ display: "flex", alignItems: "center", gap: 10 }}><button className="icon-button mobile-menu" onClick={() => setMobileOpen(!mobileOpen)} title="Open menu"><Menu size={18} /></button><div className="breadcrumb">Twin Gates <span style={{ padding: "0 6px", color: "#b1bab4" }}>/</span><strong>{section}</strong></div></div>
          <div className="topbar-right"><span className="today-label">{today}</span><button className="icon-button" title="Sign out" onClick={signOut}><LogOut size={15} /></button></div>
        </header>
        <div className="main-content">
          <div className="page-heading"><div><h1>{section === "Overview" ? "Good morning" : section}</h1><p>{sectionDescription[section]}</p></div>{section !== "Overview" && <button className="btn-primary" disabled={section === "Billing" && !roleCanManageBilling || section === "Staff" && !roleCanManageStaff} onClick={() => openModal(newAction)}><Plus size={15} />{section === "Patients" ? "Add patient" : section === "Appointments" ? "New appointment" : section === "Billing" ? "Create invoice" : "Add staff"}</button>}</div>
          {error && <div className="form-error" style={{ marginBottom: 15, display: "flex", alignItems: "center", justifyContent: "space-between" }}>{error}<button className="icon-button" onClick={() => setError("")} aria-label="Dismiss error"><X size={14} /></button></div>}

          {section === "Overview" && dashboard && <Overview dashboard={dashboard} onNavigate={setSection} onNewAppointment={newAppointment} onNewPatient={() => openModal("patient")} />}
          {section === "Patients" && <PatientsTable patients={filteredPatients} query={query} setQuery={setQuery} onEdit={(p) => openModal("patient", p)} onDelete={removePatient} canDelete={["admin", "receptionist"].includes(user.role)} />}
          {section === "Appointments" && <AppointmentsTable appointments={filteredAppointments} patients={patients} staff={staff} query={query} setQuery={setQuery} onEdit={(a) => openModal("appointment", a)} onStatus={updateAppointmentStatus} />}
          {section === "Billing" && <InvoicesTable invoices={filteredInvoices} query={query} setQuery={setQuery} canEdit={roleCanManageBilling} onEdit={(i) => openModal("invoice", i)} onStatus={updateInvoiceStatus} />}
          {section === "Staff" && <StaffTable staff={staff} onDelete={removeStaff} canDelete={user.role === "admin"} currentUserId={user.id} />}
        </div>
      </main>
      {modal && <RecordModal modal={modal} editing={editing} patients={patients} staff={staff} error={error} busy={busy} onClose={() => { setModal(null); setEditing(null); setError(""); }} onSubmit={submitRecord} />}
    </div>
  );
}

function Overview({ dashboard, onNavigate, onNewAppointment, onNewPatient }: {
  dashboard: Dashboard; onNavigate: (section: Section) => void; onNewAppointment: () => void; onNewPatient: () => void;
}) {
  const stats = [
    { label: "Total patients", value: dashboard.patients.toLocaleString(), note: "Patient records", icon: Users },
    { label: "Today's appointments", value: dashboard.todayAppointments.toLocaleString(), note: "Scheduled for today", icon: CalendarDays },
    { label: "Active team members", value: dashboard.staff.toLocaleString(), note: "Staff accounts", icon: Stethoscope },
    { label: "Outstanding balance", value: money(dashboard.outstandingCents), note: `${dashboard.pendingInvoices} invoices pending`, icon: WalletCards },
  ];
  return <>
    <div className="stats-grid">{stats.map(({ label, value, note, icon: Icon }) => <div className="stat-card" key={label}><div className="stat-top"><span>{label}</span><span className="stat-icon"><Icon size={16} /></span></div><strong className="stat-value">{value}</strong><div className="stat-note">{note}</div></div>)}</div>
    <div className="dashboard-grid">
      <section className="panel"><div className="panel-heading"><h2>Today&apos;s schedule</h2><button className="text-link" onClick={() => onNavigate("Appointments")}>View schedule <ArrowRight size={12} style={{ verticalAlign: "middle", marginLeft: 3 }} /></button></div>
        {dashboard.upcomingAppointments.length === 0 ? <div className="empty-state">No appointments scheduled for today.</div> : <div className="appointment-list">{dashboard.upcomingAppointments.map((item) => <div className="appointment-item" key={item.id}><div className="appointment-time">{timeLabel(item.startsAt)}</div><div className="appointment-person"><strong>{fullName(item.patient)}</strong><span>{item.reason || "General consultation"} · {fullName(item.clinician)}</span></div><Status value={item.status} /></div>)}</div>}
      </section>
      <section className="panel"><div className="panel-heading"><h2>Quick actions</h2><MoreHorizontal size={17} color="#8c9991" /></div><div className="quick-actions">
        <button className="quick-action" onClick={onNewPatient}><span className="quick-icon"><UserRound size={17} /></span><span><strong>Register a patient</strong><span>Add a new patient record</span></span><ArrowRight size={14} color="#98a39c" style={{ marginLeft: "auto" }} /></button>
        <button className="quick-action" onClick={onNewAppointment}><span className="quick-icon"><CalendarDays size={17} /></span><span><strong>Schedule an appointment</strong><span>Book time with your care team</span></span><ArrowRight size={14} color="#98a39c" style={{ marginLeft: "auto" }} /></button>
        <button className="quick-action" onClick={() => onNavigate("Billing")}><span className="quick-icon"><FileText size={17} /></span><span><strong>Review billing</strong><span>Check invoices and payments</span></span><ArrowRight size={14} color="#98a39c" style={{ marginLeft: "auto" }} /></button>
      </div></section>
    </div>
  </>;
}

function TableToolbar({ query, setQuery, placeholder }: { query: string; setQuery: (value: string) => void; placeholder: string }) {
  return <div className="table-toolbar"><label className="search-box"><Search size={15} /><input value={query} onChange={(event) => setQuery(event.target.value)} placeholder={placeholder} /></label><span className="subtle">Records update in real time</span></div>;
}

function PatientsTable({ patients, query, setQuery, onEdit, onDelete, canDelete }: {
  patients: Patient[]; query: string; setQuery: (value: string) => void; onEdit: (p: Patient) => void; onDelete: (p: Patient) => void; canDelete: boolean;
}) {
  return <div className="table-panel"><TableToolbar query={query} setQuery={setQuery} placeholder="Search patients..." /><div className="table-scroll"><table><thead><tr><th>Patient</th><th>Record ID</th><th>Phone</th><th>Email</th><th>Date of birth</th><th>Actions</th></tr></thead><tbody>
    {patients.map((p) => <tr key={p.id}><td><PatientName patient={p} /></td><td>{p.medicalRecordNo}</td><td>{p.phone || "—"}</td><td>{p.email || "—"}</td><td>{dateOnlyLabel(p.dateOfBirth)}</td><td><div className="table-actions"><button className="icon-button" onClick={() => onEdit(p)} title="Edit patient"><Pencil size={14} /></button>{canDelete && <button className="icon-button" onClick={() => onDelete(p)} title="Remove patient"><Trash2 size={14} /></button>}</div></td></tr>)}
    {patients.length === 0 && <tr><td colSpan={6}><div className="empty-state">No patients found. Add your first patient to get started.</div></td></tr>}
  </tbody></table></div></div>;
}

function AppointmentsTable({ appointments, patients, staff, query, setQuery, onEdit, onStatus }: {
  appointments: Appointment[]; patients: Patient[]; staff: Staff[]; query: string; setQuery: (value: string) => void;
  onEdit: (a: Appointment) => void; onStatus: (a: Appointment, status: string) => void;
}) {
  return <div className="table-panel"><TableToolbar query={query} setQuery={setQuery} placeholder="Search appointments..." /><div className="table-scroll"><table><thead><tr><th>Patient</th><th>Date & time</th><th>Care team</th><th>Reason</th><th>Status</th><th>Actions</th></tr></thead><tbody>
    {appointments.map((a) => <tr key={a.id}><td><PatientName patient={a.patient} /></td><td><strong>{dateLabel(a.startsAt)}</strong><div className="subtle" style={{ marginTop: 4 }}>{timeLabel(a.startsAt)} · {a.durationMinutes} min</div></td><td>{fullName(a.clinician)}</td><td>{a.reason || "General consultation"}</td><td><select className="inline-select" value={a.status} onChange={(event) => onStatus(a, event.target.value)} aria-label="Appointment status"><option value="scheduled">Scheduled</option><option value="checked_in">Checked in</option><option value="completed">Completed</option><option value="cancelled">Cancelled</option></select></td><td><button className="icon-button" onClick={() => onEdit(a)} title="Edit appointment"><Pencil size={14} /></button></td></tr>)}
    {appointments.length === 0 && <tr><td colSpan={6}><div className="empty-state">{patients.length === 0 || staff.length === 0 ? "Add a patient and staff member before scheduling." : "No appointments found."}</div></td></tr>}
  </tbody></table></div></div>;
}

function InvoicesTable({ invoices, query, setQuery, canEdit, onEdit, onStatus }: {
  invoices: Invoice[]; query: string; setQuery: (value: string) => void; canEdit: boolean; onEdit: (i: Invoice) => void; onStatus: (i: Invoice, status: string) => void;
}) {
  return <div className="table-panel"><TableToolbar query={query} setQuery={setQuery} placeholder="Search invoices..." /><div className="table-scroll"><table><thead><tr><th>Patient</th><th>Description</th><th>Amount</th><th>Due date</th><th>Status</th><th>Actions</th></tr></thead><tbody>
    {invoices.map((i) => <tr key={i.id}><td><PatientName patient={i.patient} /></td><td>{i.description}</td><td><strong>{money(i.amountCents)}</strong></td><td>{dateOnlyLabel(i.dueDate)}</td><td>{canEdit ? <select className="inline-select" value={i.status} onChange={(event) => onStatus(i, event.target.value)} aria-label="Invoice status"><option value="pending">Pending</option><option value="paid">Paid</option><option value="overdue">Overdue</option></select> : <Status value={i.status} />}</td><td>{canEdit && <button className="icon-button" onClick={() => onEdit(i)} title="Edit invoice"><Pencil size={14} /></button>}</td></tr>)}
    {invoices.length === 0 && <tr><td colSpan={6}><div className="empty-state">No invoices found.</div></td></tr>}
  </tbody></table></div></div>;
}

function StaffTable({ staff, onDelete, canDelete, currentUserId }: { staff: Staff[]; onDelete: (member: Staff) => void; canDelete: boolean; currentUserId: number }) {
  return <div className="table-panel"><div className="table-scroll"><table><thead><tr><th>Team member</th><th>Email</th><th>Role</th><th>Access</th><th></th></tr></thead><tbody>
    {staff.map((member) => <tr key={member.id}><td><PatientName patient={member} /></td><td>{member.email}</td><td style={{ textTransform: "capitalize" }}>{member.role}</td><td><Status value="completed" /></td><td>{canDelete && member.id !== currentUserId && <button className="icon-button" onClick={() => onDelete(member)} title="Remove staff member"><Trash2 size={14} /></button>}</td></tr>)}
    {staff.length === 0 && <tr><td colSpan={5}><div className="empty-state">No team members yet.</div></td></tr>}
  </tbody></table></div><div style={{ padding: "12px 17px", borderTop: "1px solid var(--line)", color: "#89958e", fontSize: 11 }}>Only administrators can add staff accounts. Passwords must be at least 12 characters.</div></div>;
}

function localDateTime(value?: string) {
  if (!value) return "";
  const date = new Date(value);
  const offset = date.getTimezoneOffset();
  return new Date(date.getTime() - offset * 60000).toISOString().slice(0, 16);
}

function RecordModal({ modal, editing, patients, staff, error, busy, onClose, onSubmit }: {
  modal: Exclude<Modal, null>; editing: RecordValue | null; patients: Patient[]; staff: Staff[];
  error: string; busy: boolean; onClose: () => void; onSubmit: (event: FormEvent<HTMLFormElement>) => void;
}) {
  const isPatient = modal === "patient";
  const isAppointment = modal === "appointment";
  const isInvoice = modal === "invoice";
  const title = isPatient ? "patient" : isAppointment ? "appointment" : isInvoice ? "invoice" : "staff member";
  const patient = isPatient && editing && "firstName" in editing ? editing : null;
  const appointment = isAppointment && editing && "startsAt" in editing ? editing : null;
  const invoice = isInvoice && editing && "amountCents" in editing ? editing : null;
  const teamOptions = staff.filter((member) => ["doctor", "nurse"].includes(member.role));
  return <div className="overlay" onMouseDown={(event) => { if (event.target === event.currentTarget) onClose(); }}><section className="modal" role="dialog" aria-modal="true" aria-labelledby="modal-title">
    <div className="modal-heading"><div><h2 id="modal-title">{editing ? "Update" : "Add"} {title}</h2><p>Enter the details below to {editing ? "save your changes" : "create a new record"}.</p></div><button className="icon-button" onClick={onClose} aria-label="Close dialog"><X size={17} /></button></div>
    <form onSubmit={onSubmit}><div className="form-grid">
      {isPatient && <>
        <Field label="First name" name="firstName" required defaultValue={patient?.firstName} />
        <Field label="Last name" name="lastName" required defaultValue={patient?.lastName} />
        <Field label="Date of birth" name="dateOfBirth" type="date" defaultValue={patient?.dateOfBirth?.slice(0, 10)} />
        <SelectField label="Gender" name="gender" defaultValue={patient?.gender}><option value="">Not specified</option><option value="female">Female</option><option value="male">Male</option><option value="other">Other</option><option value="prefer_not_to_say">Prefer not to say</option></SelectField>
        <Field label="Phone number" name="phone" type="tel" defaultValue={patient?.phone} />
        <Field label="Email address" name="email" type="email" defaultValue={patient?.email} />
        <Field label="Address" name="address" defaultValue={patient?.address} className="full" />
      </>}
      {isAppointment && <>
        <SelectField label="Patient" name="patientId" required defaultValue={appointment?.patientId}><option value="">Select a patient</option>{patients.map((p) => <option key={p.id} value={p.id}>{fullName(p)} · {p.medicalRecordNo}</option>)}</SelectField>
        <SelectField label="Care team member" name="clinicianId" defaultValue={appointment?.clinicianId ?? ""}><option value="">Unassigned</option>{teamOptions.map((person) => <option key={person.id} value={person.id}>{person.name}</option>)}</SelectField>
        <Field label="Date & time" name="startsAt" type="datetime-local" required defaultValue={localDateTime(appointment?.startsAt)} />
        <Field label="Duration (minutes)" name="durationMinutes" type="number" min="10" max="240" required defaultValue={appointment?.durationMinutes ?? 30} />
        <Field label="Reason for visit" name="reason" defaultValue={appointment?.reason} className="full" />
        <SelectField label="Status" name="status" defaultValue={appointment?.status ?? "scheduled"}><option value="scheduled">Scheduled</option><option value="checked_in">Checked in</option><option value="completed">Completed</option><option value="cancelled">Cancelled</option></SelectField>
      </>}
      {isInvoice && <>
        <SelectField label="Patient" name="patientId" required defaultValue={invoice?.patientId}><option value="">Select a patient</option>{patients.map((p) => <option key={p.id} value={p.id}>{fullName(p)} · {p.medicalRecordNo}</option>)}</SelectField>
        <Field label={`Amount (${BILLING_CURRENCY})`} name="amount" type="number" min="0.01" step="0.01" required defaultValue={invoice ? (invoice.amountCents / 100).toFixed(2) : ""} />
        <Field label="Description" name="description" required defaultValue={invoice?.description} className="full" />
        <Field label="Due date" name="dueDate" type="date" defaultValue={invoice?.dueDate?.slice(0, 10)} />
        <SelectField label="Status" name="status" defaultValue={invoice?.status ?? "pending"}><option value="pending">Pending</option><option value="paid">Paid</option><option value="overdue">Overdue</option></SelectField>
      </>}
      {modal === "staff" && <>
        <Field label="Full name" name="name" required />
        <Field label="Work email" name="email" type="email" required />
        <SelectField label="Role" name="role" required defaultValue="receptionist"><option value="doctor">Doctor</option><option value="nurse">Nurse</option><option value="receptionist">Receptionist</option><option value="finance">Finance</option><option value="admin">Administrator</option></SelectField>
        <Field label="Temporary password" name="password" type="password" required minLength={12} maxLength={72} className="full" />
        <p className="subtle full" style={{ margin: 0 }}>Use 12–72 characters. Share the temporary password securely with the team member.</p>
      </>}
    </div>
      {error && <div className="form-error" style={{ marginTop: 14 }}>{error}</div>}
      <div className="modal-actions"><button className="btn-secondary" type="button" onClick={onClose}>Cancel</button><button className="btn-primary" type="submit" disabled={busy}>{busy ? "Saving…" : editing ? "Save changes" : `Add ${title}`}<Check size={14} /></button></div>
    </form>
  </section></div>;
}

function Field({ label, name, type = "text", required, defaultValue, className = "", min, max, step, minLength, maxLength }: {
  label: string; name: string; type?: string; required?: boolean; defaultValue?: string | number; className?: string;
  min?: string; max?: string; step?: string; minLength?: number; maxLength?: number;
}) {
  return <div className={`form-field ${className}`}><label htmlFor={`field-${name}`}>{label}{required && " *"}</label><input id={`field-${name}`} name={name} type={type} required={required} defaultValue={defaultValue} min={min} max={max} step={step} minLength={minLength} maxLength={maxLength} /></div>;
}

function SelectField({ label, name, required, defaultValue, children }: {
  label: string; name: string; required?: boolean; defaultValue?: string | number; children: ReactNode;
}) {
  return <div className="form-field"><label htmlFor={`field-${name}`}>{label}{required && " *"}</label><select id={`field-${name}`} name={name} required={required} defaultValue={defaultValue}>{children}</select></div>;
}
