import { useEffect, useState } from 'react'
import Head from 'next/head'
import { AppShell } from '../components/AppShell'
import { PageHeader } from '../components/PageHeader'
import { SectionCard } from '../components/SectionCard'
import { LoadingState, StateMessage } from '../components/StateMessage'
import { Button, Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '../components/ui'
import { employees as employeeApi, payroll as payrollApi, payslips as payslipApi } from '@/lib/api'

interface Payslip {
  id: string
  payroll_id: string
  file_name: string
  file_size: number
  generated_at: string
  created_at: string
}

interface Employee {
  id: string
  name: string
  designation: string
  department: string
}

interface PayrollRecord {
  id: string
  employee_id: string
  month: string
}

export default function PayslipsPage() {
  const [payslips, setPayslips] = useState<Payslip[]>([])
  const [employeeMap, setEmployeeMap] = useState<Record<string, Employee>>({})
  const [payrollMap, setPayrollMap] = useState<Record<string, PayrollRecord>>({})
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    fetchPayslips()
  }, [])

  const fetchPayslips = async () => {
    try {
      const [payslipRes, employeeRes] = await Promise.all([payslipApi.list(20), employeeApi.list()])
      const payslipRows: Payslip[] = payslipRes.data?.data || []
      const employeeRows: Employee[] = employeeRes.data?.data || []

      setPayslips(payslipRows)
      setEmployeeMap(
        employeeRows.reduce<Record<string, Employee>>((acc, employee) => {
          acc[employee.id] = employee
          return acc
        }, {}),
      )

      const payrollIds = Array.from(new Set(payslipRows.map((row) => row.payroll_id)))
      const payrollResponses = await Promise.allSettled(payrollIds.map((id) => payrollApi.get(id)))

      const nextPayrollMap: Record<string, PayrollRecord> = {}
      payrollResponses.forEach((result, index) => {
        if (result.status === 'fulfilled' && result.value?.data?.data?.payroll) {
          nextPayrollMap[payrollIds[index]] = result.value.data.data.payroll
        }
      })

      setPayrollMap(nextPayrollMap)
    } catch (error) {
      console.error('Failed to fetch payslips:', error)
    } finally {
      setLoading(false)
    }
  }

  const downloadPayslip = async (payslipId: string, fileName: string) => {
    try {
      const response = await payslipApi.download(payslipId)
      const url = window.URL.createObjectURL(new Blob([response.data]))
      const link = document.createElement('a')
      link.href = url
      link.setAttribute('download', fileName)
      document.body.appendChild(link)
      link.click()
      link.parentNode?.removeChild(link)
    } catch (error) {
      console.error('Failed to download payslip:', error)
      alert('Failed to download payslip')
    }
  }

  const formatDate = (dateString: string) => new Date(dateString).toLocaleDateString()
  const formatMonth = (value: string) => {
    const date = new Date(value)
    if (Number.isNaN(date.getTime())) return value
    return date.toLocaleDateString('en-US', { year: 'numeric', month: 'short' })
  }
  const formatFileSize = (bytes: number) => {
    if (bytes === 0) return '0 Bytes'
    const k = 1024
    const sizes = ['Bytes', 'KB', 'MB']
    const i = Math.floor(Math.log(bytes) / Math.log(k))
    return `${Math.round((bytes / Math.pow(k, i)) * 100) / 100} ${sizes[i]}`
  }
  const toSafeFileName = (value: string) => value.toLowerCase().replace(/[^a-z0-9]+/g, '-').replace(/(^-|-$)/g, '')

  return (
    <>
      <Head>
        <title>Payslips - Pay360</title>
      </Head>

      <AppShell>
        <PageHeader
          eyebrow="Finance"
          title="Payslips"
          description="Download elegantly formatted payslips generated from payroll records."
        />

        <SectionCard title="Downloaded payslips" description="PDF exports generated from payroll records.">
          {loading ? (
            <LoadingState label="Loading payslips..." />
          ) : payslips.length === 0 ? (
            <StateMessage
              badge="No payslips"
              title="No payslips yet"
              description="Generate payroll to produce downloadable PDFs."
            />
          ) : (
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>Employee</TableHead>
                  <TableHead>Period</TableHead>
                  <TableHead>File</TableHead>
                  <TableHead>Size</TableHead>
                  <TableHead>Generated</TableHead>
                  <TableHead className="text-center">Actions</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {payslips.map((payslip) => (
                  <TableRow key={payslip.id}>
                    <TableCell>
                      {(() => {
                        const payroll = payrollMap[payslip.payroll_id]
                        if (!payroll) {
                          return <span className="text-slate-500">Loading employee…</span>
                        }
                        const employee = employeeMap[payroll.employee_id]
                        if (!employee) {
                          return (
                            <div>
                              <div className="font-medium text-slate-900">Unknown employee</div>
                              <div className="text-xs text-slate-500">{payroll.employee_id}</div>
                            </div>
                          )
                        }
                        return (
                          <div>
                            <div className="font-medium text-slate-900">{employee.name}</div>
                            <div className="text-xs text-slate-500">
                              {employee.designation} • {employee.department}
                            </div>
                          </div>
                        )
                      })()}
                    </TableCell>
                    <TableCell>
                      {payrollMap[payslip.payroll_id] ? formatMonth(payrollMap[payslip.payroll_id].month) : '—'}
                    </TableCell>
                    <TableCell className="max-w-[260px] truncate" title={payslip.file_name}>
                      {payslip.file_name}
                    </TableCell>
                    <TableCell>{formatFileSize(payslip.file_size)}</TableCell>
                    <TableCell>{formatDate(payslip.generated_at)}</TableCell>
                    <TableCell className="text-center">
                      <Button
                        variant="outline"
                        size="sm"
                        onClick={() => {
                          const payroll = payrollMap[payslip.payroll_id]
                          const employee = payroll ? employeeMap[payroll.employee_id] : undefined
                          const fallbackName = payslip.file_name
                          const readableName =
                            employee && payroll
                              ? `payslip-${toSafeFileName(employee.name)}-${payroll.month.slice(0, 7)}.pdf`
                              : fallbackName
                          downloadPayslip(payslip.id, readableName)
                        }}
                      >
                        Download PDF
                      </Button>
                    </TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          )}
        </SectionCard>
      </AppShell>
    </>
  )
}
