package cli_test

import (
	"testing"

	"github.com/craftbyte-dev/casingworks/cli"
)

const orderBook = examples + "/room4-orders.csv"

func TestOrdersByCustomer(t *testing.T) {
	r := run("orders", picks, orderBook, "--upgrade", "--by", "customer")
	code(t, r, cli.Findings)
	contains(t, r, "customer     ordered  sent     upgraded  short    filled",
		"Wholesale    5850 kg  4609 kg  0 kg      1241 kg  78.8%",
		"9234 kg picked against 11200 kg ordered: 9023 kg sent, 80.6% of the orders.",
		"43 kg went out as a lower grade than it was picked.",
		"210 kg was past keeping 1 day before it could be sent.",
		"Check: Wholesale went short of 1241 kg, 21.2% of what it ordered.")
}

func TestOrdersByDay(t *testing.T) {
	r := run("orders", picks, orderBook, "--short", "25%")
	code(t, r, cli.OK)
	contains(t, r, "2025-04-21  0 kg     1060 kg  176 kg   0 kg      884 kg  0 kg",
		"2025-04-19  1042 kg  1060 kg  1060 kg  0 kg      0 kg    123 kg")
	lacks(t, r, "Check:", "lower grade")
	// Kept three days, less is thrown out and more is sent. What is thrown out on a day
	// the book does not name still has a row.
	r = run("orders", picks, orderBook, "--keep", "3d", "--short", "25%")
	code(t, r, cli.OK)
	contains(t, r, "9202 kg sent, 82.2% of the orders.", "23 kg was past keeping 3 days",
		"2025-04-23  0 kg     0 kg     0 kg     0 kg      0 kg    23 kg")
	// The book stops at its last day, and what was picked that day is kept over.
	r = run("orders", picks, writeTemp(t, "o.csv", "date,customer,grade,kg\n2025-05-06,A,flat,10\n"))
	code(t, r, cli.OK)
	contains(t, r, "9061 kg was past keeping 1 day", "162 kg is still kept over after the last day.")
}

func TestOrdersJSON(t *testing.T) {
	var doc struct {
		Days []struct {
			Day    string  `json:"day"`
			Wasted float64 `json:"wasted_kg"`
		} `json:"days"`
		Customers []struct {
			Customer string  `json:"customer"`
			Short    float64 `json:"short_kg"`
		} `json:"customers"`
		Picked, Sent, Wasted float64
		Findings             []string `json:"findings"`
	}
	r := run("orders", "--json", "--upgrade", picks, orderBook)
	code(t, r, cli.Findings)
	decode(t, r, &doc)
	if len(doc.Days) != 15 || doc.Days[2].Wasted != 123 || len(doc.Customers) != 3 || doc.Customers[0].Customer != "Wholesale" ||
		doc.Customers[2].Short != 289 || len(doc.Findings) != 3 {
		t.Errorf("%+v", doc)
	}
}

func TestOrdersRefusals(t *testing.T) {
	refused(t, run("orders", picks), "give a pick sheet and an order book")
	refused(t, run("orders", picks, orderBook, "--by", "picker"), "--by")
	refused(t, run("orders", picks, orderBook, "--keep", "40d"), "--keep")
	refused(t, run("orders", picks, orderBook, "--keep", "3"), "--keep")
	refused(t, run("orders", picks, orderBook, "--short", "x"), "--short")
	refused(t, run("orders", picks, orderBook, "--grades", "flat,flat"), "twice")
	bad := writeTemp(t, "orders.csv", "date,customer,grade\n")
	r := run("orders", picks, bad)
	code(t, r, cli.Failed)
	code(t, run("orders", orderBook, orderBook), cli.Failed)
	code(t, run("orders", picks, "missing.csv"), cli.Failed)
}
