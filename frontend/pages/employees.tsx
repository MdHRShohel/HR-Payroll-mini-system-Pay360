import type { NextPage } from 'next'
import Head from 'next/head'
import Link from 'next/link'
import { useEffect, useMemo, useState } from 'react'
import { AppShell } from '../components/AppShell'
import { FormField } from '../components/FormField'
import { PageHeader } from '../components/PageHeader'
import { SectionCard } from '../components/SectionCard'
import { StatCard } from '../components/StatCard'
import { LoadingState, StateMessage } from '../components/StateMessage'
import { Badge, Button, Dialog, Input, Select, Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '../components/ui'
import { employees as employeeApi } from '../lib/api'
import { formatMoney } from '../lib/format'

interface Employee {
  id: string
  name: string
  designation: string
  department: string
  joining_date: string
  base_salary: number
  status: string
}

const EmployeesPage: NextPage = () => {
  const [employeeList, setEmployeeList] = useState<Employee[]>([])
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')
  const [isModalOpen, setIsModalOpen] = useState(false)
  const [editingId, setEditingId] = useState<string | null>(null)
  const [formData, setFormData] = useState({
    name: '',
    designation: '',
    department: '',
    joining_date: '',
    base_salary: '',
    status: 'active',
  })

  useEffect(() => {
    fetchEmployees()
  }, [])

  const fetchEmployees = async () => {
    setLoading(true)
    setError('')
    try {
      const res = await employeeApi.list()
      setEmployeeList(res.data?.data || [])
    } catch (err: any) {
      setError(err.response?.data?.error || 'Failed to fetch employees')
    } finally {
      setLoading(false)
    }
  }

  const handleOpenModal = (emp?: Employee) => {
    if (emp) {
      const normalizedJoiningDate = emp.joining_date.includes('T')
        ? emp.joining_date.split('T')[0]
        : emp.joining_date

      setEditingId(emp.id)
      setFormData({
        name: emp.name,
        designation: emp.designation,
        department: emp.department,
        joining_date: normalizedJoiningDate,
        base_salary: emp.base_salary.toString(),
        status: emp.status,
      })
    } else {
      setEditingId(null)
      setFormData({
        name: '',
        designation: '',
        department: '',
        joining_date: '',
        base_salary: '',
        status: 'active',
      })
    }
    setIsModalOpen(true)
  }

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    const baseSalary = Number(formData.base_salary)
    if (!Number.isFinite(baseSalary) || baseSalary <= 0) {
      setError('Base salary must be a valid number greater than 0')
      return
    }

    const payload = {
      ...formData,
      base_salary: baseSalary,
    }

    try {
      if (editingId) {
        await employeeApi.update(editingId, payload)
      } else {
        await employeeApi.create(payload)
      }
      await fetchEmployees()
      setIsModalOpen(false)
    } catch (err: any) {
      setError(err.response?.data?.error || 'Failed to save employee')
    }
  }

  const handleDelete = async (id: string) => {
    if (!confirm('Are you sure?')) return
    try {
      await employeeApi.delete(id)
      await fetchEmployees()
    } catch (err: any) {
      setError(err.response?.data?.error || 'Failed to delete employee')
    }
  }

  const stats = useMemo(() => {
    const active = employeeList.filter((item) => item.status === 'active').length
    const avgSalary = employeeList.length
      ? Math.round(employeeList.reduce((sum, item) => sum + item.base_salary, 0) / employeeList.length)
      : 0
    return { active, avgSalary }
  }, [employeeList])

  return (
    <>
      <Head>
        <title>Employees - Pay360</title>
      </Head>

      <AppShell>
        <PageHeader
          eyebrow="Workspace"
          title="Employees"
          description="Premium employee management with a clean and scalable workflow."
          actions={<Button onClick={() => handleOpenModal()}>Add employee</Button>}
        />

        {error ? (
          <div className="mb-5 rounded-2xl border border-red-200 bg-red-50 px-4 py-3 text-sm text-red-700">{error}</div>
        ) : null}

        <div className="mb-6 grid gap-4 md:grid-cols-2">
          <StatCard label="Active Employees" value={String(stats.active)} accent="from-emerald-500 to-teal-500" />
          <StatCard label="Average Salary" value={formatMoney(stats.avgSalary)} accent="from-blue-500 to-cyan-500" />
        </div>

        <SectionCard title="Employee directory" description="Manage the team in one reusable table surface.">
          {loading ? (
            <LoadingState />
          ) : employeeList.length === 0 ? (
            <StateMessage badge="No employees" title="No employee records yet" description="Create the first employee to populate this table." />
          ) : (
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>Name</TableHead>
                  <TableHead>Designation</TableHead>
                  <TableHead>Department</TableHead>
                  <TableHead>Base Salary</TableHead>
                  <TableHead>Status</TableHead>
                  <TableHead className="text-right">Actions</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {employeeList.map((emp) => (
                  <TableRow key={emp.id}>
                    <TableCell>
                      <Link href={`/employees/${emp.id}`} className="font-medium text-blue-600 hover:underline">
                        {emp.name}
                      </Link>
                    </TableCell>
                    <TableCell>{emp.designation}</TableCell>
                    <TableCell>{emp.department}</TableCell>
                    <TableCell>{formatMoney(emp.base_salary)}</TableCell>
                    <TableCell>
                      <Badge variant={emp.status === 'active' ? 'success' : 'secondary'}>{emp.status}</Badge>
                    </TableCell>
                    <TableCell className="text-right">
                      <div className="flex justify-end gap-2">
                        <Button variant="outline" size="sm" onClick={() => handleOpenModal(emp)}>
                          Edit
                        </Button>
                        <Button variant="destructive" size="sm" onClick={() => handleDelete(emp.id)}>
                          Delete
                        </Button>
                      </div>
                    </TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          )}
        </SectionCard>

        <Dialog
          open={isModalOpen}
          title={editingId ? 'Edit employee' : 'Add employee'}
          description="Use the shared form components for a consistent experience."
          onClose={() => setIsModalOpen(false)}
        >
          <form onSubmit={handleSubmit} className="grid gap-4 md:grid-cols-2">
            <FormField label="Name" htmlFor="employee-name">
              <Input
                id="employee-name"
                value={formData.name}
                onChange={(e) => setFormData({ ...formData, name: e.target.value })}
                required
              />
            </FormField>
            <FormField label="Designation" htmlFor="employee-designation">
              <Input
                id="employee-designation"
                value={formData.designation}
                onChange={(e) => setFormData({ ...formData, designation: e.target.value })}
                required
              />
            </FormField>
            <FormField label="Department" htmlFor="employee-department">
              <Input
                id="employee-department"
                value={formData.department}
                onChange={(e) => setFormData({ ...formData, department: e.target.value })}
                required
              />
            </FormField>
            <FormField label="Joining date" htmlFor="employee-joining-date">
              <Input
                id="employee-joining-date"
                type="date"
                value={formData.joining_date}
                onChange={(e) => setFormData({ ...formData, joining_date: e.target.value })}
                required
              />
            </FormField>
            <FormField label="Base salary" htmlFor="employee-base-salary">
              <Input
                id="employee-base-salary"
                type="number"
                value={formData.base_salary}
                onChange={(e) => setFormData({ ...formData, base_salary: e.target.value })}
                required
              />
            </FormField>
            <FormField label="Status" htmlFor="employee-status">
              <Select
                id="employee-status"
                value={formData.status}
                onChange={(e) => setFormData({ ...formData, status: e.target.value })}
              >
                <option value="active">Active</option>
                <option value="inactive">Inactive</option>
                <option value="resigned">Resigned</option>
              </Select>
            </FormField>
            <div className="md:col-span-2 flex justify-end gap-3 pt-2">
              <Button variant="outline" type="button" onClick={() => setIsModalOpen(false)}>
                Cancel
              </Button>
              <Button type="submit">{editingId ? 'Update' : 'Create'}</Button>
            </div>
          </form>
        </Dialog>
      </AppShell>
    </>
  )
}

export default EmployeesPage
