const BASE_URL = import.meta.env.VITE_API_BASE_URL || 'http://localhost:8080'
const EMPLOYEE_TOKEN = import.meta.env.VITE_EMPLOYEE_TOKEN || ''

function employeeHeaders() {
  return {
    'Content-Type': 'application/json',
    'X-EMPLOYEE-TOKEN': EMPLOYEE_TOKEN,
  }
}

async function request(path, options = {}) {
  const res = await fetch(`${BASE_URL}${path}`, {
    headers: { ...employeeHeaders(), ...options.headers },
    ...options,
  })
  if (!res.ok) {
    const text = await res.text()
    throw new Error(`${res.status} ${res.statusText}: ${text}`)
  }
  if (res.status === 204) return null
  return res.json()
}

export const listBooks = () => request('/employee/books')
export const createReservation = (bookId) =>
  request('/employee/reservations', {
    method: 'POST',
    body: JSON.stringify({ bookId }),
  })
export const listLoans = () => request('/employee/loans')
