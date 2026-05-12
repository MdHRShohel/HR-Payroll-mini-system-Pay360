import Head from 'next/head'
import Link from 'next/link'
import { useRouter } from 'next/router'
import { useEffect, useMemo, useState } from 'react'
import { AppShell } from '../../components/AppShell'
import { PageHeader } from '../../components/PageHeader'
import { SectionCard } from '../../components/SectionCard'
import { LoadingState, StateMessage } from '../../components/StateMessage'
import { Badge, Button, Input, Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '../../components/ui'
import { employees, payroll, payslips } from '../../lib/api'
import { formatMoney } from '../../lib/format'

interface Employee {
  id: string
  name: string
  designation: string
  department: string
  joining_date: string
  base_salary: number
  status: string
}

interface PayrollRecord {
  id: string
  employee_id: string
  month: string
  gross_salary: number
  total_deductions: number
  net_salary: number
  status: string
}

interface PayslipRecord {
  id: string
  payroll_id: string
  file_name: string
  file_size: number
  generated_at: string
}

export default function EmployeeDetailPage() {
  const router = useRouter()
  const employeeId = typeof router.query.id === 'string' ? router.query.id : ''

  const [employee, setEmployee] = useState<Employee | null>(null)
  const [payrollHistory, setPayrollHistory] = useState<PayrollRecord[]>([])
  const [payslipMap, setPayslipMap] = useState<Record<string, PayslipRecord>>({})
  const [selectedMonth, setSelectedMonth] = useState(new Date().toISOString().slice(0, 7))
  const [loading, setLoading] = useState(true)
  const [processing, setProcessing] = useState(false)
  const [message, setMessage] = useState('')
  const [error, setError] = useState('')

  useEffect(() => {
    if (!employeeId) return
    fetchData(employeeId)
  }, [employeeId])

  const fetchData = async (id: string) => {
    setLoading(true)
    setError('')
    try {
      const [employeeRes, payrollRes, payslipRes] = await Promise.all([
        employees.get(id),
        payroll.getByEmployee(id),
        payslips.list(200),
      ])

      const emp = employeeRes.data?.data || null
      const history: PayrollRecord[] = payrollRes.data?.data || []
      const slips: PayslipRecord[] = payslipRes.data?.data || []

      setEmployee(emp)
      setPayrollHistory(history)

      const nextPayslipMap: Record<string, PayslipRecord> = {}
      for (const slip of slips) {
        nextPayslipMap[slip.payroll_id] = slip
      }
      setPayslipMap(nextPayslipMap)
    } catch (err: any) {
      setError(err.response?.data?.error || 'Failed to load employee profile')
    } finally {
      setLoading(false)
    }
  }

  const selectedPayroll = useMemo(() => {
    return payrollHistory.find((record) => record.month.slice(0, 7) === selectedMonth) || null
  }, [payrollHistory, selectedMonth])

  const selectedPayslip = selectedPayroll ? payslipMap[selectedPayroll.id] : null

  const handleGeneratePayslip = async () => {
    if (!selectedPayroll) {
      setError('No payroll found for the selected month')
      return
    }
    setProcessing(true)
    setError('')
    setMessage('')
    try {
      await payslips.generate(selectedPayroll.id)
      await fetchData(employeeId)
      setMessage('Payslip generated successfully')
    } catch (err: any) {
      setError(err.response?.data?.error || 'Failed to generate payslip')
    } finally {
      setProcessing(false)
    }
  }

  const handleDownloadPayslip = async () => {
    if (!selectedPayslip) return
    setProcessing(true)
    setError('')
    try {
      const response = await payslips.download(selectedPayslip.id)
      const fileName = `payslip-${employee?.name?.toLowerCase().replace(/[^a-z0-9]+/g, '-') || 'employee'}-${selectedMonth}.pdf`
      const url = window.URL.createObjectURL(new Blob([response.data]))
      const link = document.createElement('a')
      link.href = url
      link.setAttribute('download', fileName)
      document.body.appendChild(link)
      link.click()
      link.parentNode?.removeChild(link)
      window.URL.revokeObjectURL(url)
    } catch (err: any) {
      setError(err.response?.data?.error || 'Failed to download payslip')
    } finally {
      setProcessing(false)
    }
  }

  return (
    <>
      <Head>
        <title>{employee ? `${employee.name} - Employee Profile` : 'Employee Profile'} - Pay360</title>
      </Head>

      <AppShell>
        <PageHeader
          eyebrow="Employee Profile"
          title={employee ? employee.name : 'Employee'}
          description="Detailed employee profile, payroll history, and month-wise payslip access."
          actions={
            <Button variant="outline" asChild>
              <Link href="/employees">Back to employees</Link>
            </Button>
          }
        />

        {error ? <div className="mb-5 rounded-2xl border border-red-200 bg-red-50 px-4 py-3 text-sm text-red-700">{error}</div> : null}
        {message ? (
          <div className="mb-5 rounded-2xl border border-emerald-200 bg-emerald-50 px-4 py-3 text-sm text-emerald-700">{message}</div>
        ) : null}

        {loading ? (
          <LoadingState />
        ) : !employee ? (
          <StateMessage badge="Missing" title="Employee not found" description="This employee profile does not exist." />
        ) : (
          <div className="grid gap-6">
            <SectionCard title="Employee details" description="Core profile and compensation information.">
              <div className="grid gap-4 p-6 md:grid-cols-2">
                <div>
                  <div className="text-xs text-slate-500">Designation</div>
                  <div className="text-sm font-medium text-slate-900">{employee.designation}</div>
                </div>
                <div>
                  <div className="text-xs text-slate-500">Department</div>
                  <div className="text-sm font-medium text-slate-900">{employee.department}</div>
                </div>
                <div>
                  <div className="text-xs text-slate-500">Joining Date</div>
                  <div className="text-sm font-medium text-slate-900">{employee.joining_date.slice(0, 10)}</div>
                </div>
                <div>
                  <div className="text-xs text-slate-500">Base Salary</div>
                  <div className="text-sm font-medium text-slate-900">{formatMoney(employee.base_salary)}</div>
                </div>
                <div>
                  <div className="text-xs text-slate-500">Status</div>
                  <Badge variant={employee.status === 'active' ? 'success' : 'secondary'}>{employee.status}</Badge>
                </div>
              </div>
            </SectionCard>

            <SectionCard title="Payslip by month" description="Select a month to generate or download this employee's payslip.">
              <div className="grid gap-4 p-6 md:grid-cols-[1fr_auto_auto] md:items-end">
                <Input type="month" value={selectedMonth} onChange={(e) => setSelectedMonth(e.target.value)} />
                <Button onClick={handleGeneratePayslip} disabled={processing || !selectedPayroll}>
                  {processing ? 'Processing...' : 'Generate Payslip'}
                </Button>
                <Button variant="outline" onClick={handleDownloadPayslip} disabled={processing || !selectedPayslip}>
                  Download Payslip
                </Button>
              </div>
              {!selectedPayroll ? (
                <div className="px-6 pb-6 text-sm text-slate-500">No payroll record exists for {selectedMonth}.</div>
              ) : null}
            </SectionCard>

            <SectionCard title="Payroll history" description="Monthly salary records for this employee.">
              {payrollHistory.length === 0 ? (
                <StateMessage badge="No payroll" title="No payroll history yet" description="Generate payroll to see monthly records here." />
              ) : (
                <Table>
                  <TableHeader>
                    <TableRow>
                      <TableHead>Month</TableHead>
                      <TableHead className="text-right">Gross</TableHead>
                      <TableHead className="text-right">Deductions</TableHead>
                      <TableHead className="text-right">Net</TableHead>
                      <TableHead>Status</TableHead>
                      <TableHead>Payslip</TableHead>
                    </TableRow>
                  </TableHeader>
                  <TableBody>
                    {payrollHistory.map((record) => (
                      <TableRow key={record.id}>
                        <TableCell>{record.month.slice(0, 7)}</TableCell>
                        <TableCell className="text-right">{formatMoney(record.gross_salary)}</TableCell>
                        <TableCell className="text-right">{formatMoney(record.total_deductions)}</TableCell>
                        <TableCell className="text-right">{formatMoney(record.net_salary)}</TableCell>
                        <TableCell>
                          <Badge variant={record.status === 'paid' ? 'success' : record.status === 'approved' ? 'secondary' : 'warning'}>
                            {record.status}
                          </Badge>
                        </TableCell>
                        <TableCell>{payslipMap[record.id] ? 'Available' : 'Not generated'}</TableCell>
                      </TableRow>
                    ))}
                  </TableBody>
                </Table>
              )}
            </SectionCard>
          </div>
        )}
      </AppShell>
    </>
  )
}
