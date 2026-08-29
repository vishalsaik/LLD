package main

type Manager struct{ BaseHandler }

func (m *Manager) Approve(amount float64) string {
	if amount <= 1000 {
		return "Approved by Manager"
	}
	return m.Next(amount)
}

type Director struct{ BaseHandler }

func (d *Director) Approve(amount float64) string {
	if amount <= 5000 {
		return "Approved by Director"
	}
	return d.Next(amount)
}

type VP struct{ BaseHandler }

func (v *VP) Approve(amount float64) string {
	if amount <= 20000 {
		return "Approved by VP"
	}
	return v.Next(amount)
}
