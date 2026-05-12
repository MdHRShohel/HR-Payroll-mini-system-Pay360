import type { NextPage } from "next";
import Head from "next/head";
import { useEffect, useState } from "react";
import { AppShell } from "../components/AppShell";
import { FormField } from "../components/FormField";
import { PageHeader } from "../components/PageHeader";
import { SectionCard } from "../components/SectionCard";
import { LoadingState, StateMessage } from "../components/StateMessage";
import {
  Badge,
  Button,
  Input,
  Select,
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "../components/ui";
import { employees, leaves } from "../lib/api";

interface Employee {
  id: string;
  name: string;
}

interface LeaveRecord {
  id: string;
  employee_id: string;
  month: string;
  paid_leaves: number;
  unpaid_leaves: number;
  leave_type: string;
}

const LeavesPage: NextPage = () => {
  const [employeeList, setEmployeeList] = useState<Employee[]>([]);
  const [leaveList, setLeaveList] = useState<LeaveRecord[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");
  const [selectedEmployee, setSelectedEmployee] = useState("");
  const [selectedMonth, setSelectedMonth] = useState(
    new Date().toISOString().split("T")[0].slice(0, 7),
  );
  const [formData, setFormData] = useState({
    paid_leaves: "",
    unpaid_leaves: "",
    leave_type: "vacation",
  });

  useEffect(() => {
    fetchEmployees();
  }, []);

  useEffect(() => {
    if (selectedEmployee && selectedMonth) {
      fetchLeaves();
    }
  }, [selectedEmployee, selectedMonth]);

  const fetchEmployees = async () => {
    try {
      const res = await employees.list();
      const data = res.data?.data || [];
      setEmployeeList(data);
      if (data[0]) setSelectedEmployee(data[0].id);
    } catch {
      setError("Failed to fetch employees");
    }
  };

  const fetchLeaves = async () => {
    if (!selectedEmployee) return;
    setLoading(true);
    try {
      const res = await leaves.getByMonth(selectedEmployee, selectedMonth);
      const data = res.data?.data;
      setLeaveList(data ? [data] : []);
      if (data) {
        setFormData({
          paid_leaves: data.paid_leaves.toString(),
          unpaid_leaves: data.unpaid_leaves.toString(),
          leave_type: data.leave_type,
        });
      }
    } catch {
      setLeaveList([]);
      setFormData({
        paid_leaves: "",
        unpaid_leaves: "",
        leave_type: "vacation",
      });
    } finally {
      setLoading(false);
    }
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();

    if (!selectedEmployee || !selectedMonth) {
      setError("Select an employee and month before saving leave records");
      return;
    }

    const paidLeaves =
      formData.paid_leaves === "" ? 0 : Number(formData.paid_leaves);
    const unpaidLeaves =
      formData.unpaid_leaves === "" ? 0 : Number(formData.unpaid_leaves);

    if (!Number.isInteger(paidLeaves) || paidLeaves < 0) {
      setError("Paid leaves must be a non-negative integer");
      return;
    }
    if (!Number.isInteger(unpaidLeaves) || unpaidLeaves < 0) {
      setError("Unpaid leaves must be a non-negative integer");
      return;
    }

    const payload = {
      employee_id: selectedEmployee,
      month: selectedMonth,
      paid_leaves: paidLeaves,
      unpaid_leaves: unpaidLeaves,
      leave_type: formData.leave_type,
    };

    try {
      if (leaveList.length > 0) {
        await leaves.update(leaveList[0].id, payload);
      } else {
        await leaves.create(payload);
      }
      await fetchLeaves();
      setError("");
    } catch (err: any) {
      setError(err.response?.data?.error || "Failed to save leave record");
    }
  };

  return (
    <>
      <Head>
        <title>Leaves - Pay360</title>
      </Head>

      <AppShell>
        <PageHeader
          eyebrow="Operations"
          title="Leaves"
          description="Keep leave tracking clean, readable, and fast for HR teams."
        />

        {error ? (
          <div className="mb-5 rounded-2xl border border-red-200 bg-red-50 px-4 py-3 text-sm text-red-700">
            {error}
          </div>
        ) : null}

        <div className="grid gap-6 xl:grid-cols-[0.9fr_1.1fr]">
          <SectionCard
            title="Leave entry"
            description="Capture the monthly leave summary."
          >
            <div className="p-6">
              <form onSubmit={handleSubmit} className="space-y-5">
                <FormField label="Employee" htmlFor="leave-employee">
                  <Select
                    id="leave-employee"
                    value={selectedEmployee}
                    onChange={(e) => setSelectedEmployee(e.target.value)}
                  >
                    <option value="">Select employee</option>
                    {employeeList.map((emp) => (
                      <option key={emp.id} value={emp.id}>
                        {emp.name}
                      </option>
                    ))}
                  </Select>
                </FormField>
                <FormField label="Month" htmlFor="leave-month">
                  <Input
                    id="leave-month"
                    type="month"
                    value={selectedMonth}
                    onChange={(e) => setSelectedMonth(e.target.value)}
                  />
                </FormField>
                <FormField label="Paid leaves" htmlFor="leave-paid">
                  <Input
                    id="leave-paid"
                    type="number"
                    value={formData.paid_leaves}
                    onChange={(e) =>
                      setFormData({ ...formData, paid_leaves: e.target.value })
                    }
                  />
                </FormField>
                <FormField label="Unpaid leaves" htmlFor="leave-unpaid">
                  <Input
                    id="leave-unpaid"
                    type="number"
                    value={formData.unpaid_leaves}
                    onChange={(e) =>
                      setFormData({
                        ...formData,
                        unpaid_leaves: e.target.value,
                      })
                    }
                  />
                </FormField>
                <FormField label="Leave type" htmlFor="leave-type">
                  <Select
                    id="leave-type"
                    value={formData.leave_type}
                    onChange={(e) =>
                      setFormData({ ...formData, leave_type: e.target.value })
                    }
                  >
                    <option value="vacation">Vacation</option>
                    <option value="sick">Sick Leave</option>
                    <option value="personal">Personal</option>
                  </Select>
                </FormField>
                <Button className="w-full" type="submit">
                  {leaveList.length > 0 ? "Update record" : "Create record"}
                </Button>
              </form>
            </div>
          </SectionCard>

          <SectionCard
            title="Current record"
            description="Latest leave record for the selected employee."
          >
            {loading ? (
              <LoadingState />
            ) : leaveList.length > 0 ? (
              <Table>
                <TableHeader>
                  <TableRow>
                    <TableHead>Month</TableHead>
                    <TableHead>Paid</TableHead>
                    <TableHead>Unpaid</TableHead>
                    <TableHead>Type</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {leaveList.map((record) => (
                    <TableRow key={record.id}>
                      <TableCell>{record.month}</TableCell>
                      <TableCell>{record.paid_leaves}</TableCell>
                      <TableCell>{record.unpaid_leaves}</TableCell>
                      <TableCell>
                        <Badge variant="warning">{record.leave_type}</Badge>
                      </TableCell>
                    </TableRow>
                  ))}
                </TableBody>
              </Table>
            ) : (
              <StateMessage
                badge="No records"
                title="No leave record found"
                description="Create a leave record to populate this panel."
              />
            )}
          </SectionCard>
        </div>
      </AppShell>
    </>
  );
};

export default LeavesPage;
