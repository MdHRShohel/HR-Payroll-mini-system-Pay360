import type { NextPage } from 'next'
import Head from 'next/head'
import { useEffect, useState } from 'react'
import { AppShell } from '../components/AppShell'
import { FormField } from '../components/FormField'
import { PageHeader } from '../components/PageHeader'
import { SectionCard } from '../components/SectionCard'
import { LoadingState, StateMessage } from '../components/StateMessage'
import { Badge, Button, Input, Select, Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '../components/ui'
import { attendance, employees } from '../lib/api'

interface Employee {
  id: string
  name: string
}

interface AttendanceRecord {
  id: string
  employee_id: string
  month: string
  working_days: number
  status: string
}

const AttendancePage: NextPage = () => {
  const [employeeList, setEmployeeList] = useState<Employee[]>([])
  const [attendanceList, setAttendanceList] = useState<AttendanceRecord[]>([])
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')
  const [selectedEmployee, setSelectedEmployee] = useState('')
  const [selectedMonth, setSelectedMonth] = useState(new Date().toISOString().split('T')[0].slice(0, 7))
  const [formData, setFormData] = useState({ working_days: '', status: 'present' })

  useEffect(() => {
    fetchEmployees()
  }, [])

  useEffect(() => {
    if (selectedEmployee && selectedMonth) {
      fetchAttendance()
    }
  }, [selectedEmployee, selectedMonth])

  const fetchEmployees = async () => {
    try {
      const res = await employees.list()
      const data = res.data?.data || []
      setEmployeeList(data)
      if (data[0]) setSelectedEmployee(data[0].id)
    } catch {
      setError('Failed to fetch employees')
    }
  }

  const fetchAttendance = async () => {
    if (!selectedEmployee) return
    setLoading(true)
    try {
      const res = await attendance.getByMonth(selectedEmployee, selectedMonth)
      const data = res.data?.data
      setAttendanceList(data ? [data] : [])
      if (data) {
        setFormData({ working_days: data.working_days.toString(), status: data.status })
      }
    } catch {
      setAttendanceList([])
      setFormData({ working_days: '', status: 'present' })
    } finally {
      setLoading(false)
    }
  }

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    const workingDays = Number(formData.working_days)
    if (!Number.isInteger(workingDays) || workingDays < 0 || workingDays > 31) {
      setError('Working days must be an integer between 0 and 31')
      return
    }

    const payload = {
      working_days: workingDays,
      status: formData.status,
    }

    try {
      if (attendanceList.length > 0) {
        await attendance.update(attendanceList[0].id, payload)
      } else {
        await attendance.create({ employee_id: selectedEmployee, month: selectedMonth, ...payload })
      }
      await fetchAttendance()
      setError('')
    } catch (err: any) {
      setError(err.response?.data?.error || 'Failed to save attendance')
    }
  }

  return (
    <>
      <Head>
        <title>Attendance - Pay360</title>
      </Head>

      <AppShell>
        <PageHeader
          eyebrow="Operations"
          title="Attendance"
          description="Track monthly attendance with a refined, easy-to-scan interface."
        />

        {error ? (
          <div className="mb-5 rounded-2xl border border-red-200 bg-red-50 px-4 py-3 text-sm text-red-700">{error}</div>
        ) : null}

        <div className="grid gap-6 xl:grid-cols-[0.9fr_1.1fr]">
          <SectionCard title="Attendance entry" description="Capture the monthly attendance record.">
            <div className="p-6">
              <form onSubmit={handleSubmit} className="space-y-5">
                <FormField label="Employee" htmlFor="attendance-employee">
                  <Select
                    id="attendance-employee"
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
                <FormField label="Month" htmlFor="attendance-month">
                  <Input id="attendance-month" type="month" value={selectedMonth} onChange={(e) => setSelectedMonth(e.target.value)} />
                </FormField>
                <FormField label="Working days" htmlFor="attendance-working-days">
                  <Input
                    id="attendance-working-days"
                    type="number"
                    value={formData.working_days}
                    onChange={(e) => setFormData({ ...formData, working_days: e.target.value })}
                    placeholder="e.g. 22"
                  />
                </FormField>
                <FormField label="Status" htmlFor="attendance-status">
                  <Select
                    id="attendance-status"
                    value={formData.status}
                    onChange={(e) => setFormData({ ...formData, status: e.target.value })}
                  >
                    <option value="present">Present</option>
                    <option value="absent">Absent</option>
                    <option value="leave">On Leave</option>
                  </Select>
                </FormField>
                <Button className="w-full" type="submit">
                  {attendanceList.length > 0 ? 'Update record' : 'Create record'}
                </Button>
              </form>
            </div>
          </SectionCard>

          <SectionCard title="Current record" description="Latest attendance snapshot for the selected employee.">
            {loading ? (
              <LoadingState />
            ) : attendanceList.length > 0 ? (
              <Table>
                <TableHeader>
                  <TableRow>
                    <TableHead>Month</TableHead>
                    <TableHead>Working days</TableHead>
                    <TableHead>Status</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {attendanceList.map((record) => (
                    <TableRow key={record.id}>
                      <TableCell>{record.month}</TableCell>
                      <TableCell>{record.working_days}</TableCell>
                      <TableCell>
                        <Badge variant="success">{record.status}</Badge>
                      </TableCell>
                    </TableRow>
                  ))}
                </TableBody>
              </Table>
            ) : (
              <StateMessage badge="No records" title="No attendance record found" description="Create an attendance entry to populate this panel." />
            )}
          </SectionCard>
        </div>
      </AppShell>
    </>
  )
}

export default AttendancePage
