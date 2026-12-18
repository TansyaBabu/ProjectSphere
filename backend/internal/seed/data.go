package seed

import (
	"github.com/aurex/projectsphere/backend/internal/auth"
	"github.com/aurex/projectsphere/backend/internal/dto"
)

const (
	pm = auth.RoleProjectManager
	tm = auth.RoleTeamMember
)

var organizations = []org{
	{
		tenant: dto.TenantRequest{Name: "Meridian Infrastructure", ContactName: "Anita Deshmukh", ContactEmail: "office@meridian.test",
			ContactPhone: "+91 20 5550 1200", Address: "14 Canal Road, Pune 411001", Website: "https://meridian.test"},
		people: []person{
			{"Anita Deshmukh", "anita@meridian.test", auth.RoleOrgAdmin, "Operations director"},
			{"Rohan Kulkarni", "rohan@meridian.test", pm, "Senior project manager"},
			{"Priya Nair", "priya@meridian.test", pm, "Digital programme lead"},
			{"Karthik Iyer", "karthik@meridian.test", tm, "Structural engineer"},
			{"Sneha Patil", "sneha@meridian.test", tm, "Site planner"},
			{"Imran Shaikh", "imran@meridian.test", tm, "GIS analyst"},
			{"Divya Menon", "divya@meridian.test", tm, "Software engineer"},
		},
		projects: []project{
			{"Riverside Metro Station", "METRO", "Design and site preparation for the new riverside station, including the flood barrier and passenger access.",
				"active", "critical", "Rohan Kulkarni", -45, 60, []string{"Karthik Iyer", "Sneha Patil", "Imran Shaikh"}, []task{
					{"Survey the east embankment", "Full topographic survey from the bridge to the pump house.", "done", "high", "Imran Shaikh", -20, []string{"Survey data is complete. Point cloud is on the shared drive."}},
					{"Finalise platform load calculations", "Include the revised crowd loading from the transit authority.", "in_review", "critical", "Karthik Iyer", 3, []string{"Calculations use the revised crowd loading. Ready for your review.", "Thanks. Please add the seismic case before we submit."}},
					{"Submit flood barrier drawings", "The drawings go to the water board for approval.", "in_progress", "critical", "Karthik Iyer", -4, []string{"Waiting for the updated water levels before I can finish sheet 4."}},
					{"Agree site access with the port office", "Trucks need access from 06:00 on weekdays.", "blocked", "high", "Sneha Patil", -2, []string{"The port office wants a signed traffic plan first."}},
					{"Plan the night-shift schedule", "", "todo", "medium", "Sneha Patil", 12, nil},
					{"Map underground utilities", "Gas, water and fibre within 40 m of the station box.", "in_progress", "high", "Imran Shaikh", 6, nil},
					{"Order temporary lighting", "", "todo", "low", "", 20, nil},
				}},
			{"Field Inspection App", "FIELD", "Mobile checklist that replaces paper inspection forms on all sites.",
				"active", "high", "Priya Nair", -30, 30, []string{"Divya Menon", "Imran Shaikh"}, []task{
					{"Interview site supervisors", "Five interviews across three sites.", "done", "medium", "Divya Menon", -18, nil},
					{"Build offline form storage", "Inspections must survive a day without a connection.", "in_progress", "high", "Divya Menon", 5, []string{"Forms now save locally. Sync conflicts are next."}},
					{"Add photo capture to checklists", "", "todo", "medium", "Divya Menon", 11, nil},
					{"Tag inspections with site boundaries", "", "done", "medium", "Imran Shaikh", -6, nil},
					{"Write the supervisor quick guide", "One page, with screenshots.", "todo", "low", "", 25, nil},
				}},
			{"Depot Roof Repair", "ROOF", "Repair of storm damage at the northern depot.", "completed", "medium", "Rohan Kulkarni", -90, -15,
				[]string{"Sneha Patil"}, []task{
					{"Replace damaged panels", "", "done", "high", "Sneha Patil", -40, nil},
					{"Final safety inspection", "", "done", "high", "Sneha Patil", -16, nil},
				}},
			{"Solar Canopy Study", "SOLAR", "Feasibility of solar canopies over the staff car parks.", "planning", "low", "Priya Nair", 10, 100,
				[]string{"Karthik Iyer"}, []task{
					{"Collect three supplier quotes", "", "todo", "medium", "Karthik Iyer", 18, nil},
				}},
		},
	},
	{
		tenant: dto.TenantRequest{Name: "Lakeview Health Systems", ContactName: "Daniel Okafor", ContactEmail: "admin@lakeview.test",
			ContactPhone: "+1 312 555 0148", Address: "220 Harbor Street, Chicago, IL", Website: "https://lakeview.test"},
		people: []person{
			{"Daniel Okafor", "daniel@lakeview.test", auth.RoleOrgAdmin, "Chief of staff"},
			{"Maria Santos", "maria@lakeview.test", pm, "Programme manager"},
			{"Tom Becker", "tom@lakeview.test", tm, "Systems analyst"},
			{"Grace Lin", "grace@lakeview.test", tm, "Clinical trainer"},
		},
		projects: []project{
			{"Patient Portal Upgrade", "PORTAL", "Move appointment booking and test results to the new portal.", "active", "high", "Maria Santos", -20, 70,
				[]string{"Tom Becker", "Grace Lin"}, []task{
					{"Document the current booking flow", "", "done", "medium", "Tom Becker", -10, nil},
					{"Review access rules for test results", "", "in_progress", "critical", "Tom Becker", -1, []string{"Two clinics use different rules. I am comparing them now."}},
					{"Prepare training for front desk staff", "", "todo", "medium", "Grace Lin", 14, nil},
				}},
		},
	},
	{
		tenant: dto.TenantRequest{Name: "Kestrel Logistics", ContactName: "Hannah Weber", ContactEmail: "contact@kestrel.test",
			ContactPhone: "+49 40 555 0190", Address: "Speicherweg 8, Hamburg"},
		people:   []person{{"Hannah Weber", "hannah@kestrel.test", auth.RoleOrgAdmin, "Managing director"}},
		inactive: true,
	},
}
