import type { NextPage } from 'next'
import Head from 'next/head'
import Link from 'next/link'
import { useEffect, useMemo, useState } from 'react'

import { AppShell } from '../components/AppShell'
import { FormField } from '../components/FormField'
import { SectionCard } from '../components/SectionCard'
import { StatCard } from '../components/StatCard'
import { LoadingState, StateMessage } from '../components/StateMessage'
import { Badge, Button, Input, Select, Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '../components/ui'
import { employees as employeeApi, payroll, payslips } from '../lib/api'
import { formatMoney } from '../lib/format'

interface PayrollRecord {
  id: string
  employee_id: string
  employee_name?: string
  month: string
  gross_salary: number
  total_deductions: number
  net_salary: number
  status: string
}

interface Employee {
  id: string
  name: string
  designation: string
  department: string
}

type PayrollStatus = 'draft' | 'approved' | 'paid'

const statusOptions: PayrollStatus[] = ['draft', 'approved', 'paid']

const PayrollPage: NextPage = () => {
  const [payrollList, setPayrollList] = useState<PayrollRecord[]>([])
  const [employees, setEmployees] = useState<Employee[]>([])
  const [loading, setLoading] = useState(false)
  const [generating, setGenerating] = useState(false)
  const [exporting, setExporting] = useState(false)
  const [generatingPayslipId, setGeneratingPayslipId] = useState('')
  const [updatingStatusId, setUpdatingStatusId] = useState('')
  const [statusByPayrollId, setStatusByPayrollId] = useState<Record<string, PayrollStatus>>({})
  const [error, setError] = useState('')
  const [success, setSuccess] = useState('')
  const [selectedMonth, setSelectedMonth] = useState(new Date().toISOString().slice(0, 7))
  const [taxRatePercent, setTaxRatePercent] = useState('10')
  const [bonus, setBonus] = useState('0')
  const [festivalBonusPercent, setFestivalBonusPercent] = useState('0')
  const [allowance, setAllowance] = useState('0')
  const [statusFilter, setStatusFilter] = useState<'all' | PayrollStatus>('all')
  const [searchTerm, setSearchTerm] = useState('')

  useEffect(() => {
    fetchEmployees()
  }, [])

  useEffect(() => {
    if (selectedMonth) fetchPayroll()
  }, [selectedMonth])

  const fetchEmployees = async () => {
    try {
      const res = await employeeApi.list()
      setEmployees(res.data?.data || [])
    } catch {
      setEmployees([])
    }
  }

  const fetchPayroll = async () => {
    setLoading(true)
    setError('')
    try {
      const res = await payroll.getByMonth(selectedMonth)
      const rows = res.data?.data || []
      setPayrollList(rows)
      setStatusByPayrollId(
        rows.reduce((acc: Record<string, PayrollStatus>, row: PayrollRecord) => {
          const normalized = String(row.status || '').toLowerCase()
          const status: PayrollStatus = normalized === 'approved' || normalized === 'paid' ? normalized : 'draft'
          acc[row.id] = status
          return acc
        }, {}),
      )
    } catch (err: any) {
      setPayrollList([])
      if (err.response?.status !== 404) setError('Failed to fetch payroll records')
    } finally {
      setLoading(false)
    }
  }

  const handleGeneratePayroll = async () => {
    if (!selectedMonth) {
      setError('Please select a month')
      return
    }

    const taxRate = Number(taxRatePercent) / 100
    const bonusAmount = Number(bonus)
    const festivalBonusRate = Number(festivalBonusPercent)
    const allowanceAmount = Number(allowance)

    if (!Number.isFinite(taxRate) || taxRate < 0 || taxRate > 1) {
      setError('Tax rate must be between 0 and 100')
      return
    }
    if (!Number.isFinite(bonusAmount) || bonusAmount < 0) {
      setError('Special bonus must be a non-negative number')
      return
    }
    if (!Number.isFinite(festivalBonusRate) || festivalBonusRate < 0 || festivalBonusRate > 100) {
      setError('Festival bonus % must be between 0 and 100')
      return
    }
    if (!Number.isFinite(allowanceAmount) || allowanceAmount < 0) {
      setError('Allowance must be a non-negative number')
      return
    }

    setGenerating(true)
    setError('')
    setSuccess('')
    try {
      await payroll.generate({
        month: selectedMonth,
        tax_rate: taxRate,
        bonus: bonusAmount,
        festival_bonus_percent: festivalBonusRate,
        allowance: allowanceAmount,
      })
      setSuccess(`Payroll generation started for ${selectedMonth}`)
      setTimeout(() => fetchPayroll(), 1000)
    } catch (err: any) {
      setError(err.response?.data?.error || 'Failed to generate payroll')
    } finally {
      setGenerating(false)
    }
  }

  const handleGeneratePayslip = async (payrollId: string) => {
    setGeneratingPayslipId(payrollId)
    setError('')
    setSuccess('')
    try {
      await payslips.generate(payrollId)
      setSuccess('Payslip generated successfully. Download it from the Payslips page.')
    } catch (err: any) {
      setError(err.response?.data?.error || 'Failed to generate payslip')
    } finally {
      setGeneratingPayslipId('')
    }
  }

  const handleExportCSV = async () => {
    setExporting(true)
    setError('')
    try {
      const response = await payroll.exportCsv(selectedMonth)
      const blob = new Blob([response.data], { type: 'text/csv' })
      const url = window.URL.createObjectURL(blob)
      const link = document.createElement('a')
      link.href = url
      link.setAttribute('download', `payroll-${selectedMonth}.csv`)
      document.body.appendChild(link)
      link.click()
      link.parentNode?.removeChild(link)
      window.URL.revokeObjectURL(url)
    } catch (err: any) {
      setError(err.response?.data?.error || 'Failed to export payroll CSV')
    } finally {
      setExporting(false)
    }
  }

  const handleStatusChange = (payrollId: string, status: PayrollStatus) => {
    setStatusByPayrollId((prev) => ({ ...prev, [payrollId]: status }))
  }

  const handleUpdateStatus = async (payrollId: string) => {
    const status = statusByPayrollId[payrollId]
    if (!status) return
    setUpdatingStatusId(payrollId)
    setError('')
    setSuccess('')
    try {
      await payroll.updateStatus(payrollId, status)
      setSuccess('Payroll status updated successfully')
      await fetchPayroll()
    } catch (err: any) {
      setError(err.response?.data?.error || 'Failed to update payroll status')
    } finally {
      setUpdatingStatusId('')
    }
  }

  const employeeMap = useMemo(
    () =>
      employees.reduce<Record<string, Employee>>((acc, employee) => {
        acc[employee.id] = employee
        return acc
      }, {}),
    [employees],
  )

  const formatMonth = (value: string) => {
    const date = new Date(value)
    if (Number.isNaN(date.getTime())) return value
    return date.toLocaleDateString('en-US', { year: 'numeric', month: 'short' })
  }

  const normalizeStatus = (value: string): PayrollStatus => {
    const status = String(value || '').toLowerCase()
    if (status === 'approved' || status === 'paid') return status
    return 'draft'
  }

  const filteredPayroll = useMemo(() => {
    const search = searchTerm.trim().toLowerCase()
    return payrollList.filter((record) => {
      const employee = employeeMap[record.employee_id]
      const status = normalizeStatus(record.status)
      const matchedStatus = statusFilter === 'all' || status === statusFilter
      if (!matchedStatus) return false
      if (!search) return true

      const searchableText = [
        employee?.name || record.employee_name || '',
        employee?.designation || '',
        employee?.department || '',
        record.employee_id,
      ]
        .join(' ')
        .toLowerCase()

      return searchableText.includes(search)
    })
  }, [payrollList, employeeMap, statusFilter, searchTerm])

  const totals = useMemo(
    () => ({
      gross: filteredPayroll.reduce((sum, p) => sum + p.gross_salary, 0),
      deductions: filteredPayroll.reduce((sum, p) => sum + p.total_deductions, 0),
      net: filteredPayroll.reduce((sum, p) => sum + p.net_salary, 0),
    }),
    [filteredPayroll],
  )

  const statusCounts = useMemo(
    () => ({
      draft: payrollList.filter((p) => normalizeStatus(p.status) === 'draft').length,
      approved: payrollList.filter((p) => normalizeStatus(p.status) === 'approved').length,
      paid: payrollList.filter((p) => normalizeStatus(p.status) === 'paid').length,
    }),
    [payrollList],
  )

  const badgeVariantForStatus = (status: PayrollStatus) => {
    if (status === 'paid') return 'success'
    if (status === 'approved') return 'secondary'
    return 'warning'
  }

  return (
    <>
      <Head>
        <title>Payroll - Pay360</title>
      </Head>

      <AppShell>
        <div className="mb-6 rounded-3xl border border-slate-200 bg-gradient-to-r from-slate-900 via-slate-800 to-slate-900 p-6 text-white shadow-xl sm:p-8">
          <div className="flex flex-col gap-4 lg:flex-row lg:items-end lg:justify-between">
            <div>
              <p className="text-xs font-semibold uppercase tracking-[0.2em] text-slate-300">Finance Workspace</p>
              <h1 className="mt-2 text-3xl font-semibold tracking-tight">Payroll Command Center</h1>
              <p className="mt-2 max-w-2xl text-sm text-slate-300">
                Generate monthly payroll, manage approval flow, and issue payslips from one professional control panel.
              </p>
            </div>
            <div className="grid grid-cols-3 gap-2 text-center text-xs sm:text-sm">
              <div className="rounded-xl border border-white/15 bg-white/5 px-3 py-2">
                <div className="text-slate-300">Draft</div>
                <div className="text-lg font-semibold text-white">{statusCounts.draft}</div>
              </div>
              <div className="rounded-xl border border-white/15 bg-white/5 px-3 py-2">
                <div className="text-slate-300">Approved</div>
                <div className="text-lg font-semibold text-white">{statusCounts.approved}</div>
              </div>
              <div className="rounded-xl border border-white/15 bg-white/5 px-3 py-2">
                <div className="text-slate-300">Paid</div>
                <div className="text-lg font-semibold text-white">{statusCounts.paid}</div>
              </div>
            </div>
          </div>
        </div>

        {error ? (
          <div className="mb-5 rounded-2xl border border-red-200 bg-red-50 px-4 py-3 text-sm text-red-700">{error}</div>
        ) : null}
        {success ? (
          <div className="mb-5 rounded-2xl border border-emerald-200 bg-emerald-50 px-4 py-3 text-sm text-emerald-700">{success}</div>
        ) : null}

        <SectionCard
          title="Generate payroll"
          description="Set salary controls for this month, then generate or export records. Festival bonus is computed as a percentage of gross salary."
          className="mb-6"
        >
          <div className="mt-6 grid gap-4 lg:grid-cols-6">
            <FormField label="Payroll month">
              <Input type="month" value={selectedMonth} onChange={(e) => setSelectedMonth(e.target.value)} />
            </FormField>
            <FormField label="Tax rate (%)">
              <Input type="number" min="0" max="100" step="0.1" value={taxRatePercent} onChange={(e) => setTaxRatePercent(e.target.value)} />
            </FormField>
            <FormField label="Special bonus (BDT)">
              <Input type="number" min="0" step="0.01" value={bonus} onChange={(e) => setBonus(e.target.value)} />
            </FormField>
            <FormField label="Festival bonus (% of gross)">
              <Input
                type="number"
                min="0"
                max="100"
                step="0.1"
                value={festivalBonusPercent}
                onChange={(e) => setFestivalBonusPercent(e.target.value)}
              />
            </FormField>
            <FormField label="One-time allowance (BDT)">
              <Input type="number" min="0" step="0.01" value={allowance} onChange={(e) => setAllowance(e.target.value)} />
            </FormField>
            <div className="flex items-end gap-2">
              <Button className="w-full" onClick={handleGeneratePayroll} disabled={generating}>
                {generating ? 'Generating...' : 'Generate payroll'}
              </Button>
            </div>
          </div>
          <div className="mt-4 flex flex-wrap gap-2">
            <Button variant="outline" onClick={fetchPayroll} disabled={loading}>
              Refresh records
            </Button>
            <Button variant="outline" onClick={handleExportCSV} disabled={exporting}>
              {exporting ? 'Exporting...' : 'Export CSV'}
            </Button>
          </div>
        </SectionCard>

        <div className="mb-6 grid gap-4 md:grid-cols-3">
          <StatCard label="Gross Pay" value={formatMoney(totals.gross)} accent="from-blue-500 to-cyan-500" />
          <StatCard label="Deductions" value={formatMoney(totals.deductions)} accent="from-rose-500 to-orange-500" />
          <StatCard label="Net Pay" value={formatMoney(totals.net)} accent="from-emerald-500 to-teal-500" />
        </div>

        <SectionCard title="Payroll records" description={`Month: ${selectedMonth}. Use quick filters to locate and update payroll status.`}>
          <div className="my-4 grid gap-3 md:grid-cols-[1fr_200px]">
            <FormField label="Search employee">
              <Input
                placeholder="Name, designation, department, or ID"
                value={searchTerm}
                onChange={(e) => setSearchTerm(e.target.value)}
              />
            </FormField>
            <FormField label="Status filter">
              <Select value={statusFilter} onChange={(e) => setStatusFilter(e.target.value as 'all' | PayrollStatus)}>
                <option value="all">All statuses</option>
                <option value="draft">Draft</option>
                <option value="approved">Approved</option>
                <option value="paid">Paid</option>
              </Select>
            </FormField>
          </div>

          {loading ? (
            <LoadingState />
          ) : filteredPayroll.length === 0 ? (
            <StateMessage
              badge="No payroll"
              title={`No matching payroll for ${selectedMonth}`}
              description="Try changing the month or filters, or generate payroll for this period."
            />
          ) : (
            <div className="overflow-x-auto">
              <Table>
                <TableHeader>
                  <TableRow>
                    <TableHead>Employee</TableHead>
                    <TableHead>Period</TableHead>
                    <TableHead className="text-right">Gross</TableHead>
                    <TableHead className="text-right">Deductions</TableHead>
                    <TableHead className="text-right">Net Pay</TableHead>
                    <TableHead>Status workflow</TableHead>
                    <TableHead className="text-right">Payslip</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {filteredPayroll.map((record) => {
                    const employee = employeeMap[record.employee_id]
                    const currentStatus = normalizeStatus(record.status)
                    const selectedStatus = statusByPayrollId[record.id] || currentStatus
                    const changed = selectedStatus !== currentStatus

                    return (
                      <TableRow key={record.id}>
                        <TableCell>
                          {employee ? (
                            <div>
                              <div className="font-medium text-slate-900">{employee.name}</div>
                              <div className="text-xs text-slate-500">
                                {employee.designation} • {employee.department}
                              </div>
                              <Link href={`/employees/${record.employee_id}`} className="mt-1 inline-block text-xs text-blue-600 hover:underline">
                                View profile
                              </Link>
                            </div>
                          ) : (
                            <div>
                              <div className="font-medium text-slate-900">{record.employee_name || 'Unknown employee'}</div>
                              <div className="text-xs text-slate-500">{record.employee_id}</div>
                            </div>
                          )}
                        </TableCell>
                        <TableCell>{formatMonth(record.month)}</TableCell>
                        <TableCell className="text-right">{formatMoney(record.gross_salary)}</TableCell>
                        <TableCell className="text-right">{formatMoney(record.total_deductions)}</TableCell>
                        <TableCell className="text-right font-semibold text-emerald-700">{formatMoney(record.net_salary)}</TableCell>
                        <TableCell>
                          <div className="flex flex-col gap-2 sm:flex-row sm:items-center">
                            <Select value={selectedStatus} onChange={(e) => handleStatusChange(record.id, e.target.value as PayrollStatus)}>
                              {statusOptions.map((status) => (
                                <option key={status} value={status}>
                                  {status.charAt(0).toUpperCase() + status.slice(1)}
                                </option>
                              ))}
                            </Select>
                            <Button
                              variant={changed ? 'default' : 'outline'}
                              size="sm"
                              disabled={updatingStatusId === record.id || !changed}
                              onClick={() => handleUpdateStatus(record.id)}
                            >
                              {updatingStatusId === record.id ? 'Saving...' : 'Save'}
                            </Button>
                          </div>
                          <div className="mt-2">
                            <Badge variant={badgeVariantForStatus(currentStatus)}>Current: {currentStatus}</Badge>
                          </div>
                        </TableCell>
                        <TableCell className="text-right">
                          <Button
                            variant="outline"
                            size="sm"
                            onClick={() => handleGeneratePayslip(record.id)}
                            disabled={generatingPayslipId === record.id}
                          >
                            {generatingPayslipId === record.id ? 'Generating...' : 'Generate'}
                          </Button>
                        </TableCell>
                      </TableRow>
                    )
                  })}
                </TableBody>
              </Table>
            </div>
          )}
        </SectionCard>
      </AppShell>
    </>
  )
}

export default PayrollPage
