// Package showcase registers the showcase data sources and seeds the showcase
// report templates: small, self-contained samples of what the designer can do.
package showcase

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"

	"github.com/kodingadventure/makereport"
	"github.com/kodingadventure/makereport/datasource"
)

// --- Flat array data sources ---

func users() makereport.DataSource {
	return datasource.New(func(_ context.Context, params map[string]interface{}) ([]map[string]interface{}, error) {
		data := []map[string]interface{}{
			{"id": 1, "name": "John Doe", "email": "john@example.com", "status": "active", "phone": "+1 555-0001"},
			{"id": 2, "name": "Jane Smith", "email": "jane@example.com", "status": "active", "phone": "+1 555-0002"},
			{"id": 3, "name": "Bob Johnson", "email": "bob@example.com", "status": "inactive", "phone": "+1 555-0003"},
			{"id": 4, "name": "Alice Williams", "email": "alice@example.com", "status": "active", "phone": "+1 555-0004"},
			{"id": 5, "name": "Charlie Brown", "email": "charlie@example.com", "status": "active", "phone": "+1 555-0005"},
		}
		if l, ok := params["limit"].(float64); ok {
			if limit := int(l); limit > 0 && limit < len(data) {
				data = data[:limit]
			}
		}
		return data, nil
	})
}

func orders() makereport.DataSource {
	return datasource.New(func(_ context.Context, _ map[string]interface{}) ([]map[string]interface{}, error) {
		return []map[string]interface{}{
			{"id": "ORD-001", "customer": "John Doe", "amount": 1500.50, "qty": 3, "status": "completed", "date": "2024-01-15"},
			{"id": "ORD-002", "customer": "Jane Smith", "amount": 2300.75, "qty": 5, "status": "pending", "date": "2024-01-16"},
			{
				"id": "ORD-003", "customer": "Bob Johnson", "amount": 890.00,
				"qty": 1, "status": "completed", "date": "2024-01-17",
			},
		}, nil
	})
}

func invoiceLines() makereport.DataSource {
	return datasource.New(func(_ context.Context, _ map[string]interface{}) ([]map[string]interface{}, error) {
		const rowsPerPage = 12
		const totalRows = 36
		lines := make([]map[string]interface{}, 0, totalRows)
		for i := 1; i <= totalRows; i++ {
			lines = append(lines, map[string]interface{}{
				"line":      i,
				"item":      fmt.Sprintf("Item %02d", i),
				"qty":       i%5 + 1,
				"amount":    float64(i) * 12.5,
				"pageBreak": i%rowsPerPage == 0 && i != totalRows,
			})
		}
		return lines, nil
	})
}

// --- Nested object data sources ---

var sampleCompanyProfile = map[string]interface{}{
	"companyName": "PT Maju Jaya",
	"tagline":     "Solusi Teknologi Terpercaya",
	"address": map[string]interface{}{
		"street":     "Jl. Sudirman No. 123",
		"city":       "Jakarta Selatan",
		"province":   "DKI Jakarta",
		"postalCode": "12190",
		"country":    "Indonesia",
	},
	"contact": map[string]interface{}{
		"phone":   "+62 21 555-0100",
		"email":   "info@majujaya.example",
		"website": "www.majujaya.example",
	},
	"departments": []map[string]interface{}{
		{
			"name":      "Engineering",
			"head":      "Alice Williams",
			"headcount": 25,
			"members": []map[string]interface{}{
				{"name": "Alice Williams", "role": "VP Engineering", "email": "alice@majujaya.example"},
				{"name": "Diana Prince", "role": "Senior Backend", "email": "diana@majujaya.example"},
				{"name": "Eve Torres", "role": "Frontend Lead", "email": "eve@majujaya.example"},
			},
		},
		{
			"name":      "Marketing",
			"head":      "Bob Johnson",
			"headcount": 12,
			"members": []map[string]interface{}{
				{"name": "Bob Johnson", "role": "Marketing Director", "email": "bob@majujaya.example"},
				{"name": "Fiona Apple", "role": "Content Lead", "email": "fiona@majujaya.example"},
			},
		},
		{
			"name":      "Finance",
			"head":      "Charlie Brown",
			"headcount": 8,
			"members": []map[string]interface{}{
				{"name": "Charlie Brown", "role": "CFO", "email": "charlie@majujaya.example"},
				{"name": "Grace Lee", "role": "Accountant", "email": "grace@majujaya.example"},
			},
		},
	},
}

func companyProfile() makereport.DataSource {
	return datasource.New(func(_ context.Context, _ map[string]interface{}) (map[string]interface{}, error) {
		return sampleCompanyProfile, nil
	})
}

var sampleEmployees = []map[string]interface{}{
	{
		"id":     1,
		"name":   "John Doe",
		"email":  "john@example.com",
		"phone":  "+1 555-0001",
		"role":   "Senior Engineer",
		"hired":  "2021-03-15",
		"active": true,
		"address": map[string]interface{}{
			"street": "123 Main St",
			"city":   "San Francisco",
			"state":  "CA",
			"zip":    "94105",
		},
		"skills": []string{"Go", "React", "PostgreSQL", "Docker"},
		"experience": []map[string]interface{}{
			{
				"title": "Backend Developer",
				"years": "2018-2021",
				"company": map[string]interface{}{
					"name":     "Acme Corp",
					"industry": "E-commerce",
				},
			},
			{
				"title": "Junior Developer",
				"years": "2016-2018",
				"company": map[string]interface{}{
					"name":     "StartupX",
					"industry": "SaaS",
				},
			},
		},
	},
	{
		"id":     2,
		"name":   "Jane Smith",
		"email":  "jane@example.com",
		"phone":  "+1 555-0002",
		"role":   "Product Manager",
		"hired":  "2022-07-01",
		"active": true,
		"address": map[string]interface{}{
			"street": "456 Oak Ave",
			"city":   "New York",
			"state":  "NY",
			"zip":    "10001",
		},
		"skills": []string{"Agile", "Jira", "SQL"},
		"experience": []map[string]interface{}{
			{
				"title": "Associate PM",
				"years": "2020-2022",
				"company": map[string]interface{}{
					"name":     "Globex Inc",
					"industry": "FinTech",
				},
			},
		},
	},
}

func employees() makereport.DataSource {
	return datasource.New(func(_ context.Context, _ map[string]interface{}) ([]map[string]interface{}, error) {
		return sampleEmployees, nil
	})
}

var sampleInvoice = map[string]interface{}{
	"invoiceNo": "INV-2024-0042",
	"date":      "2024-01-20",
	"dueDate":   "2024-02-20",
	"status":    "unpaid",
	"company": map[string]interface{}{
		"name":    "PT Maju Jaya",
		"address": "Jl. Sudirman No. 123, Jakarta Selatan",
		"phone":   "+62 21 555-0100",
		"email":   "info@majujaya.example",
	},
	"customer": map[string]interface{}{
		"name":    "PT Berkah Sentosa",
		"address": "Jl. Gatot Subroto No. 45, Jakarta Pusat",
		"email":   "finance@berkah.example",
	},
	"items": []map[string]interface{}{
		{
			"description": "Web Application Development",
			"qty":         1,
			"unitPrice":   15000000,
			"amount":      15000000,
			"category": map[string]interface{}{
				"name": "Service",
				"code": "SVC",
			},
			"tags": []string{"development", "web"},
		},
		{
			"description": "UI/UX Design",
			"qty":         1,
			"unitPrice":   5000000,
			"amount":      5000000,
			"category": map[string]interface{}{
				"name": "Service",
				"code": "SVC",
			},
			"tags": []string{"design"},
		},
		{
			"description": "Server Hosting (12 months)",
			"qty":         12,
			"unitPrice":   500000,
			"amount":      6000000,
			"category": map[string]interface{}{
				"name": "Infrastructure",
				"code": "INF",
			},
			"tags": []string{"hosting", "recurring"},
		},
		{
			"description": "Technical Support",
			"qty":         24,
			"unitPrice":   750000,
			"amount":      18000000,
			"category": map[string]interface{}{
				"name": "Service",
				"code": "SVC",
			},
			"tags": []string{"support", "recurring"},
		},
	},
	"subtotal": 44000000,
	"taxRate":  0.11,
	"tax":      4840000,
	"total":    48840000,
	"notes":    "Please transfer to BCA account number 1234567890 a/n PT Maju Jaya.",
}

func invoice() makereport.DataSource {
	return datasource.New(func(_ context.Context, _ map[string]interface{}) (map[string]interface{}, error) {
		return sampleInvoice, nil
	})
}

// --- Embedded JSON data source ---

//go:embed products.json
var productsJSON []byte

// products serves the embedded catalogue; each product carries a nested
// "reviews" array of objects.
func products() makereport.DataSource {
	return datasource.New(func(_ context.Context, _ map[string]interface{}) ([]map[string]interface{}, error) {
		var rows []map[string]interface{}
		if err := json.Unmarshal(productsJSON, &rows); err != nil {
			return nil, fmt.Errorf("decode embedded products: %w", err)
		}
		return rows, nil
	})
}
