const BASE_URL = import.meta.env.VITE_API_BASE_URL || 'http://localhost:8080'

async function request(path, options = {}) {
  const res = await fetch(`${BASE_URL}${path}`, {
    headers: { 'Content-Type': 'application/json', ...options.headers },
    ...options,
  })
  if (!res.ok) {
    const text = await res.text()
    throw new Error(`${res.status} ${res.statusText}: ${text}`)
  }
  if (res.status === 204) return null
  return res.json()
}

export const listBooks = () => request('/admin/books')
export const createBook = (data) => request('/admin/books', { method: 'POST', body: JSON.stringify(data) })
export const updateBook = (id, data) => request(`/admin/books/${id}`, { method: 'PATCH', body: JSON.stringify(data) })
export const deleteBook = (id) => request(`/admin/books/${id}`, { method: 'DELETE' })

export const listReservations = (status) =>
  request('/admin/reservations' + (status ? `?status=${status}` : ''))
export const approveReservation = (id) => request(`/admin/reservations/${id}/approve`, { method: 'POST' })
export const rejectReservation = (id) => request(`/admin/reservations/${id}/reject`, { method: 'POST' })
