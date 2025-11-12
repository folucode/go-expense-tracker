package expense

import (
	"encoding/json"
	"os"
	"testing"
	"time"
)

// TestAddExpense tests the AddExpense function
func TestAddExpense(t *testing.T) {
	t.Run("Add first expense", func(t *testing.T) {
		expenses := []Expense{}
		AddExpense(&expenses, "Groceries", "Weekly shopping", 150.50)

		if len(expenses) != 1 {
			t.Fatalf("Expected 1 expense, got %d", len(expenses))
		}

		exp := expenses[0]
		if exp.ID != 1 {
			t.Errorf("Expected ID to be 1, got %d", exp.ID)
		}
		if exp.Title != "Groceries" {
			t.Errorf("Expected title 'Groceries', got '%s'", exp.Title)
		}
		if exp.Description != "Weekly shopping" {
			t.Errorf("Expected description 'Weekly shopping', got '%s'", exp.Description)
		}
		if exp.Amount != 150.50 {
			t.Errorf("Expected amount 150.50, got %.2f", exp.Amount)
		}
		if exp.Year != time.Now().Year() {
			t.Errorf("Expected year %d, got %d", time.Now().Year(), exp.Year)
		}
		if exp.Month == "" {
			t.Error("Expected month to be set")
		}
	})

	t.Run("Add multiple expenses with auto-incrementing IDs", func(t *testing.T) {
		expenses := []Expense{}
		AddExpense(&expenses, "Coffee", "Morning coffee", 5.00)
		AddExpense(&expenses, "Lunch", "Restaurant lunch", 25.00)
		AddExpense(&expenses, "Gas", "Car fuel", 60.00)

		if len(expenses) != 3 {
			t.Fatalf("Expected 3 expenses, got %d", len(expenses))
		}

		for i, exp := range expenses {
			if exp.ID != i+1 {
				t.Errorf("Expected ID %d, got %d", i+1, exp.ID)
			}
		}
	})

	t.Run("Add expense to existing list maintains ID sequence", func(t *testing.T) {
		expenses := []Expense{
			{ID: 1, Title: "Test1", Description: "Desc1", Amount: 10.0, Month: "January", Year: 2024},
			{ID: 2, Title: "Test2", Description: "Desc2", Amount: 20.0, Month: "January", Year: 2024},
		}

		AddExpense(&expenses, "Test3", "Desc3", 30.0)

		if len(expenses) != 3 {
			t.Fatalf("Expected 3 expenses, got %d", len(expenses))
		}
		if expenses[2].ID != 3 {
			t.Errorf("Expected new expense ID to be 3, got %d", expenses[2].ID)
		}
	})
}

// TestUpdateExpense tests the UpdateExpense function
func TestUpdateExpense(t *testing.T) {
	t.Run("Update title", func(t *testing.T) {
		expense := Expense{
			ID: 1, Title: "Original", Description: "Test", Amount: 100.0,
			Month: "January", Year: 2024,
		}

		UpdateExpense(&expense, []string{"title:Updated Title"})

		if expense.Title != "Updated Title" {
			t.Errorf("Expected title 'Updated Title', got '%s'", expense.Title)
		}
	})

	t.Run("Update description", func(t *testing.T) {
		expense := Expense{
			ID: 1, Title: "Test", Description: "Original", Amount: 100.0,
			Month: "January", Year: 2024,
		}

		UpdateExpense(&expense, []string{"description:New description"})

		if expense.Description != "New description" {
			t.Errorf("Expected description 'New description', got '%s'", expense.Description)
		}
	})

	t.Run("Update amount", func(t *testing.T) {
		expense := Expense{
			ID: 1, Title: "Test", Description: "Test", Amount: 100.0,
			Month: "January", Year: 2024,
		}

		UpdateExpense(&expense, []string{"amount:250.75"})

		if expense.Amount != 250.75 {
			t.Errorf("Expected amount 250.75, got %.2f", expense.Amount)
		}
	})

	t.Run("Update month", func(t *testing.T) {
		expense := Expense{
			ID: 1, Title: "Test", Description: "Test", Amount: 100.0,
			Month: "January", Year: 2024,
		}

		UpdateExpense(&expense, []string{"month:December"})

		if expense.Month != "December" {
			t.Errorf("Expected month 'December', got '%s'", expense.Month)
		}
	})

	t.Run("Update year", func(t *testing.T) {
		expense := Expense{
			ID: 1, Title: "Test", Description: "Test", Amount: 100.0,
			Month: "January", Year: 2024,
		}

		UpdateExpense(&expense, []string{"year:2025"})

		if expense.Year != 2025 {
			t.Errorf("Expected year 2025, got %d", expense.Year)
		}
	})

	t.Run("Update multiple fields", func(t *testing.T) {
		expense := Expense{
			ID: 1, Title: "Original", Description: "Original", Amount: 100.0,
			Month: "January", Year: 2024,
		}

		UpdateExpense(&expense, []string{
			"title:New Title",
			"description:New Description",
			"amount:500.00",
			"month:March",
			"year:2025",
		})

		if expense.Title != "New Title" {
			t.Errorf("Expected title 'New Title', got '%s'", expense.Title)
		}
		if expense.Description != "New Description" {
			t.Errorf("Expected description 'New Description', got '%s'", expense.Description)
		}
		if expense.Amount != 500.00 {
			t.Errorf("Expected amount 500.00, got %.2f", expense.Amount)
		}
		if expense.Month != "March" {
			t.Errorf("Expected month 'March', got '%s'", expense.Month)
		}
		if expense.Year != 2025 {
			t.Errorf("Expected year 2025, got %d", expense.Year)
		}
	})

	t.Run("Handle invalid amount format", func(t *testing.T) {
		expense := Expense{
			ID: 1, Title: "Test", Description: "Test", Amount: 100.0,
			Month: "January", Year: 2024,
		}

		UpdateExpense(&expense, []string{"amount:invalid"})

		// Amount should remain unchanged
		if expense.Amount != 100.0 {
			t.Errorf("Expected amount to remain 100.0, got %.2f", expense.Amount)
		}
	})

	t.Run("Handle invalid year format", func(t *testing.T) {
		expense := Expense{
			ID: 1, Title: "Test", Description: "Test", Amount: 100.0,
			Month: "January", Year: 2024,
		}

		UpdateExpense(&expense, []string{"year:invalid"})

		// Year should remain unchanged
		if expense.Year != 2024 {
			t.Errorf("Expected year to remain 2024, got %d", expense.Year)
		}
	})

	t.Run("Handle invalid update format", func(t *testing.T) {
		expense := Expense{
			ID: 1, Title: "Original", Description: "Test", Amount: 100.0,
			Month: "January", Year: 2024,
		}

		UpdateExpense(&expense, []string{"invalidformat"})

		// Title should remain unchanged
		if expense.Title != "Original" {
			t.Errorf("Expected title to remain 'Original', got '%s'", expense.Title)
		}
	})

	t.Run("Handle unknown field", func(t *testing.T) {
		expense := Expense{
			ID: 1, Title: "Original", Description: "Test", Amount: 100.0,
			Month: "January", Year: 2024,
		}

		UpdateExpense(&expense, []string{"unknownfield:value"})

		// Nothing should change
		if expense.Title != "Original" {
			t.Errorf("Expected title to remain 'Original', got '%s'", expense.Title)
		}
	})
}

// TestFindExpenseIndex tests the FindExpenseIndex function
func TestFindExpenseIndex(t *testing.T) {
	t.Run("Find existing expense", func(t *testing.T) {
		expenses := []Expense{
			{ID: 1, Title: "Test1", Description: "Desc1", Amount: 10.0, Month: "January", Year: 2024},
			{ID: 2, Title: "Test2", Description: "Desc2", Amount: 20.0, Month: "January", Year: 2024},
			{ID: 3, Title: "Test3", Description: "Desc3", Amount: 30.0, Month: "January", Year: 2024},
		}

		index, found := FindExpenseIndex(2, &expenses)

		if !found {
			t.Error("Expected to find expense with ID 2")
		}
		if index != 1 {
			t.Errorf("Expected index 1, got %d", index)
		}
		if expenses[index].ID != 2 {
			t.Errorf("Expected expense at index to have ID 2, got %d", expenses[index].ID)
		}
	})

	t.Run("Find first expense", func(t *testing.T) {
		expenses := []Expense{
			{ID: 1, Title: "Test1", Description: "Desc1", Amount: 10.0, Month: "January", Year: 2024},
			{ID: 2, Title: "Test2", Description: "Desc2", Amount: 20.0, Month: "January", Year: 2024},
		}

		index, found := FindExpenseIndex(1, &expenses)

		if !found {
			t.Error("Expected to find expense with ID 1")
		}
		if index != 0 {
			t.Errorf("Expected index 0, got %d", index)
		}
	})

	t.Run("Find last expense", func(t *testing.T) {
		expenses := []Expense{
			{ID: 1, Title: "Test1", Description: "Desc1", Amount: 10.0, Month: "January", Year: 2024},
			{ID: 2, Title: "Test2", Description: "Desc2", Amount: 20.0, Month: "January", Year: 2024},
			{ID: 3, Title: "Test3", Description: "Desc3", Amount: 30.0, Month: "January", Year: 2024},
		}

		index, found := FindExpenseIndex(3, &expenses)

		if !found {
			t.Error("Expected to find expense with ID 3")
		}
		if index != 2 {
			t.Errorf("Expected index 2, got %d", index)
		}
	})

	t.Run("Find non-existing expense", func(t *testing.T) {
		expenses := []Expense{
			{ID: 1, Title: "Test1", Description: "Desc1", Amount: 10.0, Month: "January", Year: 2024},
			{ID: 2, Title: "Test2", Description: "Desc2", Amount: 20.0, Month: "January", Year: 2024},
		}

		index, found := FindExpenseIndex(99, &expenses)

		if found {
			t.Error("Expected not to find expense with ID 99")
		}
		if index != -1 {
			t.Errorf("Expected index -1 for not found, got %d", index)
		}
	})

	t.Run("Find in empty list", func(t *testing.T) {
		expenses := []Expense{}

		index, found := FindExpenseIndex(1, &expenses)

		if found {
			t.Error("Expected not to find expense in empty list")
		}
		if index != -1 {
			t.Errorf("Expected index -1 for not found, got %d", index)
		}
	})
}

// TestDeleteExpense tests the DeleteExpense function
func TestDeleteExpense(t *testing.T) {
	t.Run("Delete middle expense", func(t *testing.T) {
		expenses := []Expense{
			{ID: 1, Title: "Test1", Description: "Desc1", Amount: 10.0, Month: "January", Year: 2024},
			{ID: 2, Title: "Test2", Description: "Desc2", Amount: 20.0, Month: "January", Year: 2024},
			{ID: 3, Title: "Test3", Description: "Desc3", Amount: 30.0, Month: "January", Year: 2024},
		}

		DeleteExpense(&expenses, expenses[1])

		if len(expenses) != 2 {
			t.Fatalf("Expected 2 expenses after deletion, got %d", len(expenses))
		}
		if expenses[0].ID != 1 {
			t.Errorf("Expected first expense to have ID 1, got %d", expenses[0].ID)
		}
		if expenses[1].ID != 3 {
			t.Errorf("Expected second expense to have ID 3, got %d", expenses[1].ID)
		}
	})

	t.Run("Delete first expense", func(t *testing.T) {
		expenses := []Expense{
			{ID: 1, Title: "Test1", Description: "Desc1", Amount: 10.0, Month: "January", Year: 2024},
			{ID: 2, Title: "Test2", Description: "Desc2", Amount: 20.0, Month: "January", Year: 2024},
		}

		DeleteExpense(&expenses, expenses[0])

		if len(expenses) != 1 {
			t.Fatalf("Expected 1 expense after deletion, got %d", len(expenses))
		}
		if expenses[0].ID != 2 {
			t.Errorf("Expected remaining expense to have ID 2, got %d", expenses[0].ID)
		}
	})

	t.Run("Delete last expense", func(t *testing.T) {
		expenses := []Expense{
			{ID: 1, Title: "Test1", Description: "Desc1", Amount: 10.0, Month: "January", Year: 2024},
			{ID: 2, Title: "Test2", Description: "Desc2", Amount: 20.0, Month: "January", Year: 2024},
		}

		DeleteExpense(&expenses, expenses[1])

		if len(expenses) != 1 {
			t.Fatalf("Expected 1 expense after deletion, got %d", len(expenses))
		}
		if expenses[0].ID != 1 {
			t.Errorf("Expected remaining expense to have ID 1, got %d", expenses[0].ID)
		}
	})

	t.Run("Delete only expense", func(t *testing.T) {
		expenses := []Expense{
			{ID: 1, Title: "Test1", Description: "Desc1", Amount: 10.0, Month: "January", Year: 2024},
		}

		DeleteExpense(&expenses, expenses[0])

		if len(expenses) != 0 {
			t.Fatalf("Expected 0 expenses after deletion, got %d", len(expenses))
		}
	})

	t.Run("Delete non-existing expense", func(t *testing.T) {
		expenses := []Expense{
			{ID: 1, Title: "Test1", Description: "Desc1", Amount: 10.0, Month: "January", Year: 2024},
			{ID: 2, Title: "Test2", Description: "Desc2", Amount: 20.0, Month: "January", Year: 2024},
		}

		nonExisting := Expense{ID: 99, Title: "NonExisting", Description: "Desc", Amount: 50.0, Month: "January", Year: 2024}
		DeleteExpense(&expenses, nonExisting)

		if len(expenses) != 2 {
			t.Fatalf("Expected 2 expenses (no deletion), got %d", len(expenses))
		}
	})
}

// TestSummarizeExpenses tests the SummarizeExpenses function
func TestSummarizeExpenses(t *testing.T) {
	t.Run("Calculate total of all expenses", func(t *testing.T) {
		expenses := []Expense{
			{ID: 1, Title: "Test1", Description: "Desc1", Amount: 10.50, Month: "January", Year: 2024},
			{ID: 2, Title: "Test2", Description: "Desc2", Amount: 20.75, Month: "February", Year: 2024},
			{ID: 3, Title: "Test3", Description: "Desc3", Amount: 30.25, Month: "March", Year: 2024},
		}

		// We can't easily test the printed output, but we can verify the function doesn't panic
		// A more robust test would capture stdout
		SummarizeExpenses(&expenses, "")
	})

	t.Run("Calculate total for specific month", func(t *testing.T) {
		expenses := []Expense{
			{ID: 1, Title: "Test1", Description: "Desc1", Amount: 10.50, Month: "January", Year: 2024},
			{ID: 2, Title: "Test2", Description: "Desc2", Amount: 20.75, Month: "January", Year: 2024},
			{ID: 3, Title: "Test3", Description: "Desc3", Amount: 30.25, Month: "February", Year: 2024},
		}

		// Function should calculate 10.50 + 20.75 = 31.25 for January
		SummarizeExpenses(&expenses, "January")
	})

	t.Run("Calculate total for case-insensitive month", func(t *testing.T) {
		expenses := []Expense{
			{ID: 1, Title: "Test1", Description: "Desc1", Amount: 10.50, Month: "January", Year: 2024},
			{ID: 2, Title: "Test2", Description: "Desc2", Amount: 20.75, Month: "January", Year: 2024},
		}

		// Function should handle case-insensitive month matching
		SummarizeExpenses(&expenses, "january")
	})

	t.Run("Calculate total for month with no expenses", func(t *testing.T) {
		expenses := []Expense{
			{ID: 1, Title: "Test1", Description: "Desc1", Amount: 10.50, Month: "January", Year: 2024},
		}

		// Should show 0.00 for December
		SummarizeExpenses(&expenses, "December")
	})

	t.Run("Calculate total for empty expense list", func(t *testing.T) {
		expenses := []Expense{}

		// Should show 0.00
		SummarizeExpenses(&expenses, "")
	})
}

// TestSaveAndLoadExpenses tests the SaveExpenses and LoadExpenses functions
func TestSaveAndLoadExpenses(t *testing.T) {
	// Use a temporary test database file
	originalDB := db
	db = "test_expenses.json"
	defer func() {
		db = originalDB
		os.Remove("test_expenses.json")
	}()

	t.Run("Save and load expenses", func(t *testing.T) {
		expenses := []Expense{
			{ID: 1, Title: "Test1", Description: "Desc1", Amount: 10.50, Month: "January", Year: 2024},
			{ID: 2, Title: "Test2", Description: "Desc2", Amount: 20.75, Month: "February", Year: 2024},
			{ID: 3, Title: "Test3", Description: "Desc3", Amount: 30.25, Month: "March", Year: 2024},
		}

		SaveExpenses(expenses)

		// Verify file exists
		if _, err := os.Stat(db); os.IsNotExist(err) {
			t.Fatal("Expected expenses file to be created")
		}

		// Load expenses back
		loadedExpenses := LoadExpenses()

		if len(loadedExpenses) != len(expenses) {
			t.Fatalf("Expected %d expenses, got %d", len(expenses), len(loadedExpenses))
		}

		for i, exp := range loadedExpenses {
			if exp.ID != expenses[i].ID {
				t.Errorf("Expected ID %d, got %d", expenses[i].ID, exp.ID)
			}
			if exp.Title != expenses[i].Title {
				t.Errorf("Expected title '%s', got '%s'", expenses[i].Title, exp.Title)
			}
			if exp.Description != expenses[i].Description {
				t.Errorf("Expected description '%s', got '%s'", expenses[i].Description, exp.Description)
			}
			if exp.Amount != expenses[i].Amount {
				t.Errorf("Expected amount %.2f, got %.2f", expenses[i].Amount, exp.Amount)
			}
			if exp.Month != expenses[i].Month {
				t.Errorf("Expected month '%s', got '%s'", expenses[i].Month, exp.Month)
			}
			if exp.Year != expenses[i].Year {
				t.Errorf("Expected year %d, got %d", expenses[i].Year, exp.Year)
			}
		}
	})

	t.Run("Load from non-existent file", func(t *testing.T) {
		os.Remove(db)

		loadedExpenses := LoadExpenses()

		if len(loadedExpenses) != 0 {
			t.Errorf("Expected empty slice for non-existent file, got %d expenses", len(loadedExpenses))
		}
	})

	t.Run("Save empty expenses", func(t *testing.T) {
		expenses := []Expense{}

		SaveExpenses(expenses)

		// Load expenses back
		loadedExpenses := LoadExpenses()

		if len(loadedExpenses) != 0 {
			t.Errorf("Expected 0 expenses, got %d", len(loadedExpenses))
		}
	})

	t.Run("Verify JSON format", func(t *testing.T) {
		expenses := []Expense{
			{ID: 1, Title: "Test1", Description: "Desc1", Amount: 10.50, Month: "January", Year: 2024},
		}

		SaveExpenses(expenses)

		// Read the file and verify it's valid JSON
		data, err := os.ReadFile(db)
		if err != nil {
			t.Fatalf("Failed to read expenses file: %v", err)
		}

		var parsed []Expense
		if err := json.Unmarshal(data, &parsed); err != nil {
			t.Fatalf("Failed to parse JSON: %v", err)
		}

		if len(parsed) != 1 {
			t.Errorf("Expected 1 expense in parsed JSON, got %d", len(parsed))
		}
	})
}
